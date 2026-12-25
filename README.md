<p align="center"><img src="static/images/did.png" alt="did" width="320"></p>

# did

*Dating Intelligence Daemon.*

An AI-native backend for matching services, written in Go.

```
$ did serve
```

That one command is the whole server side of a dating service: accounts,
profiles, photographs, discovery, mutual matching, messaging. Point it at an
LLM and search becomes semantic, recommendation takes the place of the swipe
pile, and a profile is written in conversation instead of filled into a form.
Point it at nothing and all of it still works, filtered the old way.

did is a runtime, not a product. It ships no client, no business model and no
opinion about who should pay for what. Anyone can stand up a matching service
of their own on top of it, which is the point: matching apps have been closed
platforms for fifteen years, and there is no technical reason left for that.

## Why

| conventional | did |
|---|---|
| search by filtering attributes | search by meaning |
| a pile of swipes | candidates recommended and explained |
| a profile form | a profile written in conversation |
| ranked by popularity | ranked by what both sides are looking for |
| a closed platform | open source, self-hosted |
| one fixed business model | whatever the operator designs |

## Modules

| Module | |
|---|---|
| `identity` | accounts, credentials, account state |
| `profile` | what a person shows and what they are looking for |
| `media` | photographs, as references into object storage |
| `discovery` | finding candidates |
| `matching` | reactions, and the mutual likes derived from them |
| `messaging` | conversations inside a match |
| `intelligence` | semantic search, recommendation, compatibility |
| `moderation` | reports, blocks, abuse |
| `notification` | events out to devices |

`intelligence` is the only one that needs an AI provider, and nothing below it
depends on it being there.

## Principles

**API first.** Every capability is in the API before it is in any client.

**AI native.** Narrative is the canonical record of a person. Structured
fields are a summary of it, not a replacement for it.

**AI optional.** Removing the provider degrades quality, never function.

**Headless.** did renders nothing and serves no bytes.

**Self-hosted.** PostgreSQL, object storage, one binary.

**Provider agnostic.** No model, vendor or API is baked in.

**Privacy by design.** Coarse locations, scoped URLs, erasure that leaves the
other person's history intact.

## Building

With Nix:

```
nix build              # ./result/bin/did
nix run . -- serve
nix develop            # Go, gopls, a throwaway PostgreSQL
```

Without:

```
make                   # fmt, vet, test, build
make db migrate        # a dev cluster and the schema
./did serve -debug
```

Go 1.26 and PostgreSQL 16 or later. There are no Go dependencies: the standard
library is the whole tree, and it is meant to stay that way for as long as it
can.

## Status

Early, and honest about it. The domain models — `User`, `Profile`, `Photo`,
`Reaction`, `Match`, `Message` — and their schema are in place and tested, and
`did serve` stands up a server that answers `/healthz` and serves photographs
from a local directory. Nothing is persisted yet: no database driver
implements the repository interfaces. The module layer above them and the AI
layer beside them are being built.

[`docs/DESIGN.md`](docs/DESIGN.md) is the reasoning behind the models.
[`docs/TODO.md`](docs/TODO.md) is what was deliberately left provisional and
what the general version of each piece has to do; the same items are tagged in
the tree.

```
grep -rn 'TODO(' --include='*.go' --include='*.sql' .
```

## License

LGPL-2.1. Build a service on did, keep your service yours; improvements to did
itself come back.
