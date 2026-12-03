# mimigrate

The migration between [Umami](https://github.com/umami-software/umami),
[Plausible](https://github.com/plausible/analytics) and
[Sumimi](https://github.com/sumimi-dev/sumimi) — written in Go.

* **One static file, no dependencies.** The standard library only: no modules
  to download, no runtime to install, no toolchain on the target.
* **The exchange format is Parquet.** One system's shape becomes a file, and
  the other system reads it. **Nothing of one system is written into the
  other's database** — the file is the boundary, and the customer keeps it.
* **It asks for the tools it needs.** `psql` for the database (the one that
  comes with it, inside the container) and DuckDB for the reshaping. The tool
  carries neither.

## The command

```bash
# Umami's PostgreSQL becomes Sumimi's shape.
mimigrate umami --compose ~/umami-local --out /tmp/umami-parquet

# A database that is reachable directly.
mimigrate umami --pg-url postgres://umami:umami@localhost:5432/umami \
    --out /tmp/umami-parquet
```

Two files come out, and the difference between them is the ids:

| | the ids |
|---|---|
| **the shape** | Umami's own: `event_id` and `visit_id` are random v4 uuids, `session_id` is a random uuid |
| **the rewrite** | Sumimi's own: `event_id` and `visit_id` are v8 uuids (the instance's half + a dense counter), `session_id` is eight bytes |

**The rewrite is the smaller one** — 30.7 B/row against 76.3 B/row for the
shape (measured on 7.3 million rows) — because a random uuid does not
compress and a counter does. And its ids are the ones Sumimi would have
minted itself, so the imported rows and the rows the instance writes are
told apart the same way.

## What it does

1. **The database is read** — one CSV per table, through `psql`. The CSV is
   only a pipe: PostgreSQL cannot write Parquet, and the CSV is deleted once
   the Parquet is there.
2. **The CSV becomes a Parquet** — one file per table, in Umami's own shape.
   **The columns are written out, not sniffed**: a sniffer reads a sample and
   guesses, and on Umami's `session` table it misses the quoted `language`
   column and then tries to read `en-US"` as a timestamp.
3. **Umami's Parquet becomes Sumimi's shape** — the rows are joined with the
   sessions (Umami keeps the visitor's browser and country once per session,
   Sumimi keeps them on every event row), the columns are mapped, the
   geography is carried over as it is, and the two id variants are written.

## The SQL is the tool

The mapping from one system's shape to the other's is a set of statements,
and statements are read by people — the operator who has to change a column,
and the one who has to see what the migration did. The SQL lives in
[`internal/scripts`](internal/scripts), and the columns Umami's tables have
live in [`internal/umami/umami.go`](internal/umami/umami.go).

## What is not here yet

* **Plausible** — the other half of the exchange. Plausible's own shape has
  to be written down the way Umami's is.
* **The other direction** — Sumimi's Parquet becoming Umami's (or
  Plausible's) shape.

## Building it

```bash
go build ./cmd/mimigrate
go test ./...
```

The release workflow builds the six platforms — macOS, Linux and Windows,
each in arm64 and x64 — and attaches them to the release.

## Licence

Apache-2.0, the same as Sumimi.
