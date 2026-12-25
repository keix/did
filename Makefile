VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: all build test vet fmt run clean db db-stop migrate

all: fmt vet test build

build:
	go build -ldflags "$(LDFLAGS)" -o did ./cmd/did

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .

run: build
	./did serve -debug

# A dev cluster under the working tree. PGDATA and friends come from the
# devShell; outside Nix, set them yourself.
db:
	@test -d "$(PGDATA)" || initdb --no-locale --encoding=UTF8 -U postgres
	@pg_ctl status >/dev/null 2>&1 || pg_ctl start -o "-k $(PGHOST) -h ''" -l "$(PGHOST)/postgres.log"
	@psql -U postgres -lqt | cut -d'|' -f1 | grep -qw did || createdb -U postgres did

db-stop:
	@pg_ctl stop

migrate: db
	@for f in migrations/*.sql; do echo "$$f"; psql -U postgres -d did -v ON_ERROR_STOP=1 -q -f "$$f"; done

clean:
	rm -f did
