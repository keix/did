# CLAUDE.md

did is an AI-native backend for matching services, in Go. `did serve` is meant
to be the whole server side of a dating service. See `README.md` for what it
is, `docs/DESIGN.md` for why the domain models look the way they do, and
`docs/TODO.md` for what is deliberately provisional.

## Commands

```
make            gofmt, go vet, go test, build
go test ./...   tests; they need no network and no database
nix develop     Go, gopls, a throwaway PostgreSQL
nix build       the package
make db migrate a dev cluster and the schema
```

Run `gofmt -l .`, `go vet ./...` and `go test ./...` before calling anything
done. All three are clean right now; keep them that way.

## Rules that are not negotiable without a conversation

**No dependencies.** `go.mod` has no `require` and there is no `go.sum`.
Everything is standard library. The first external dependency will be a
PostgreSQL driver (`jackc/pgx/v5`), and it should be the only one for a long
time. Do not reach for a router, an ORM, a UUID package, a migration tool or
an AI SDK — each of those has a note in `docs/TODO.md` explaining what to
write instead.

**Modules depend on `core` and nothing else.** Where one module needs
something from another, it takes an identifier, never a struct. Where it needs
behaviour, it declares the narrowest interface it can and the server layer
supplies it — `messaging.Membership` is the pattern. An import between two
`internal/<module>` packages is a design error, not a shortcut.

**AI is optional.** Nothing below `intelligence` may require an AI provider.
`Profile.Accepts` is the whole of what did decides on its own, and it is
ordinary Go. An AI orders and explains candidates inside the hard limits,
never outside them.

**Narrative is canonical.** `Profile.Narrative` is the record of a person;
`Facets` are a summary of it. Adding an enumerated field that the matching
logic depends on is moving in the wrong direction.

**Invariants belong in the schema.** If a rule can be a `CHECK` or a `UNIQUE`,
it is one, and it is named so a driver can map the violation onto a `core`
error. Two rules cannot be expressed that way and are called out in
`docs/DESIGN.md`; everything else should be.

**Rows are closed, not deleted.** An unmatch closes the match, a withdrawn
message keeps its row and loses its body, an erased account keeps its id. The
other person's history is not ours to rewrite.

**A match is derived.** `matching.Record` is the only path that creates one.
Do not add another.

## Conventions

- Migrations are append-only. Add `000N_*.sql`; never edit one that may have
  been applied.
- Identifiers are `core.ID`, UUIDv7, generated in Go. They sort by creation,
  so a pagination cursor is an id and no table needs a sequence column.
- Repository interfaces live in the module that owns the type, implementations
  under `internal/storage/`. Lookups that find nothing return
  `core.ErrNotFound`.
- Tests use in-memory fakes (see `internal/matching/matching_test.go`) and
  must not need a live database or the network.
- Comments say why, not what, and are written as prose. Match the surrounding
  voice rather than adding `// returns the user` above `GetUser`.
- Deferred decisions get a `TODO(<area>):` tag pointing at `docs/TODO.md`,
  where the area matches a heading there. If you leave something provisional,
  record it the same way.
- LGPL-2.1. Files carry no licence header; do not start adding them.

## Working here

Commit only when asked. The schema is PostgreSQL-specific on purpose — jsonb,
arrays, partial indexes — so portability is not a reason to change it.

When something in `docs/TODO.md` gets done, delete the entry and its inline
tag in the same change.
