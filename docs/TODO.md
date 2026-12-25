# Deferred work

Decisions that were made provisionally, written down so that whoever picks
one up — person or agent — does not have to re-derive why it looks the way it
does.

Each entry says where the provisional code is, what it does now, what the
general version has to do, and how to tell when it is right. They are ordered
roughly by what blocks what.

In the tree, the same items are marked inline:

```
grep -rn 'TODO(' --include='*.go' --include='*.sql' .
```

The tag names the area and matches a heading here: `TODO(media)`,
`TODO(storage)`, `TODO(server)`, `TODO(identity)`.

---

## TODO(storage): no database driver exists

**Where** `internal/storage/` has only `local/`. Every `Repository`,
`Reactions` and `Matches` interface in the module packages is unimplemented.

**Now** Nothing persists. The domain types and `migrations/0001_core.sql`
agree on paper and are exercised only by in-memory fakes in the tests.

**Wanted** `internal/storage/postgres`, one file per module, implementing the
interfaces as declared. It is the first external dependency did will take:
`jackc/pgx/v5` is the recommendation, `lib/pq` the alternative. Nothing else
in the tree should need a dependency.

Two things the drivers have to get right, because nothing above them can:

- Translate PostgreSQL errors into the `core` sentinels. Every constraint in
  the schema is named for this — `matches_pair_key` is `core.ErrConflict`,
  `reactions_self_check` is `core.ErrInvalid` — so the mapping is a table
  keyed by constraint name, not a guess at a message.
- `matching.Record` writes a reaction and may create a match. Both writes
  belong in one transaction, which means the `Reactions` and `Matches` handed
  to it must come from the same `pgx.Tx`. Design the driver so that a
  transaction yields a set of repositories, rather than each repository
  holding its own pool.

**Done when** The in-memory fakes in `internal/matching/matching_test.go` can
be swapped for the real drivers against a live database and the same tests
pass unchanged.

---

## TODO(media): the local driver is not a deployment target

**Where** `internal/storage/local/local.go`.

**Now** Objects are files under a directory. `URL` returns an unsigned,
non-expiring link and ignores its `ttl` argument, so anyone who knows a key
can read the object. `Upload` returns `media.ErrUnsupported`. `Handler` serves
the objects from inside the did process, which is the one thing the package
comment promises a real driver will not do.

**Wanted** `internal/storage/s3`, satisfying `media.Store` with no SDK:

- Pre-signed URLs are pure computation — SigV4 is an HMAC chain over a
  canonical request, so `crypto/hmac`, `crypto/sha256` and `net/url` cover
  `Upload` and `URL` with no network call at all.
- `Put` and `Delete` are then a plain `http.Client` request against a URL
  signed the same way, so there is one signing path rather than two.
- Query-string encoding is not `url.QueryEscape`: AWS wants `%20` for a
  space, and the credential's slashes escaped as `%2F` inside the canonical
  query string. Write the escaping by hand.
- Support both virtual-hosted (`bucket.s3.region.amazonaws.com`) and
  path-style addressing, because MinIO and friends need the latter.
- Credentials from `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` /
  `AWS_SESSION_TOKEN`, since there is no SDK to read a profile.

**Done when** The published AWS pre-signing vector reproduces exactly —
`GET examplebucket/test.txt`, 20130524T000000Z, us-east-1, 86400s, key
`AKIAIOSFODNN7EXAMPLE`, giving signature
`aeeed9bbccd4d02ee5c0109b86d86835f995330da4c265957d157751f604d404`. Verify
against the vector rather than against the implementation's own output.

Keep the local driver. An instance with nothing configured still has to run.

---

## TODO(media): the Store interface may be a field short

**Where** `internal/media/store.go`.

**Now** `Upload` returns only a URL, which assumes the client sends a `PUT`
with no additional signed material.

**Wanted** Check this against a second driver before calling it settled. A
POST policy, or any scheme that signs the content type or a size limit, needs
to return headers or form fields alongside the URL. If so, `Upload` returns a
small struct and the local driver's `ErrUnsupported` stays as it is.

The interface earns its shape from two implementations, not one.

---

## TODO(media): Put accepts an unbounded stream

**Where** `internal/storage/local/local.go`, `Put`.

**Now** `io.Copy` with no limit. There is no HTTP handler feeding it yet, so
nothing untrusted reaches it.

**Wanted** A ceiling, enforced where the bytes enter the process —
`http.MaxBytesReader` in the upload handler, and a defensive `io.LimitReader`
in the driver. Decide the number once, in `media`, next to `MaxPhotos`.

---

## TODO(server): configuration is hardcoded

**Where** `cmd/did/main.go`, the three lines that build the store, and
`mediaRoot`.

**Now** Photographs go in `./media` relative to the working directory, and
the public base URL is derived from the listen address. Which driver gets
used is a compile-time fact. The database is not wired at all.

**Wanted** One place that reads configuration and returns the assembled
dependencies — a DSN per external thing is enough, and matches how the
`media.Store` boundary already works:

```
DID_ADDR          :8080
DID_DATABASE_URL  postgres://…
DID_MEDIA         file://./media  |  s3://bucket/prefix?region=…
DID_BASE_URL      the public origin, when it is not the listen address
```

Flags override the environment. Keep `did serve` working with none of them
set, because one command standing up a working service is the claim the
README makes.

**Done when** Switching from the local driver to S3 is a change to one
environment variable and nothing else.

---

## TODO(server): only /healthz is mounted

**Where** `internal/server/server.go`.

**Now** A health check and, if the media driver serves its own objects, the
object route.

**Wanted** The module routes, as each module gets a service layer. The rule
to hold to: handlers turn a request into one call on a module and an error
into a status through `server.Status`. No domain logic above `internal/<module>`.

---

## TODO(identity): the minimum age is not enforced anywhere

**Where** `internal/profile/profile.go`, and by its absence
`migrations/0001_core.sql`.

**Now** Nothing rejects a birthdate under eighteen. The schema cannot: a
`CHECK` against `current_date` is not immutable and PostgreSQL refuses it.

**Wanted** The check in the profile service, on write, with the age floor a
named constant in `profile` so that an operator in a jurisdiction with a
different floor changes one value. `Seeking.MinAge` already has an 18 floor in
the schema, which is the inconsistency to resolve.

---

## TODO(identity): Erase leaves photographs behind

**Where** `internal/identity/user.go`, `Erase`.

**Now** It clears the account's own personal fields. Rows in other tables go
with the cascade, but the *objects* a user's photographs point at are not in
the database and nothing deletes them.

**Wanted** Erasure that also removes the objects, plus the key convention that
makes that cheap. Nothing mints keys yet — `media` only validates them — so
the convention is still free to choose, and `photos/<user id>/<digest>.<ext>`
is the one to pick: erasure becomes a prefix delete, and a content-addressed
name means re-uploading the same image lands on the same object instead of a
second copy.

Until then, an erased account leaves its images in storage, which is a privacy
claim the README is currently not keeping.
