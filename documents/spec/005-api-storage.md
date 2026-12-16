---
status: done
pr: [19]
depends: [002, 003, 004]
supersedes: []
superseded_by: []
---

# SPEC-005: API Storage

Builds on [SPEC-002](002-api.md) (data model, configuration), [SPEC-003](003-api-router.md) (the `Store` interface implemented here) and [SPEC-004](004-go-ci.md) (the workflow extended here). The tool choices are in the [Technical Direction](../technical-direction.md), section "Database access".

## Why

The router exists, but nothing serves it: there is no `Store` implementation, and `cmd/api/main.go` still returns Hello World. This step makes the API run against PostgreSQL, so the booth endpoints can be used for real and the answer endpoint has a database to build on.

## Scope / Non-goals

In scope:

- `sqlc` config, four queries and the generated code.
- `internal/store`: the `api.Store` implementation.
- A migration runner (goose, embedded files) called at startup.
- Rewriting `cmd/api/main.go` to wire config, migrations, store and router.
- `code/docker-compose.yml` with a PostgreSQL service, the development database.
- Integration tests of the store against a real PostgreSQL.
- Extending `ci-go.yml` to run them and to check the generated code.

Non-goals (do not do these here):

- `GetBooth`, the answer endpoint, the rate limiter, the answer check, using `STAFF_OVERRIDE_CODE`. A later spec covers them.
- The API Dockerfile, an `api` compose service, the production compose file (SPEC-006).
- Graceful shutdown, retrying the database connection, a health route, a migration lock, request logging.
- Changing migration `00001_create_booths.sql` or the API contract.

## Design

### Packages

- `internal/store` holds the hand-written `Store` type (constructor taking a `*pgxpool.Pool`), the query file `queries/booths.sql` and the generated package `db/`. It imports `internal/api` for `Booth`, `BoothInput` and `ErrNotFound`, since the interface is owned by the consumer. `internal/api` never imports it.
- `internal/migrations` keeps its embed and gains `Up(ctx, *sql.DB) error`, built on `goose.NewProvider(goose.DialectPostgres, db, Files)`. It is the only place that imports goose.
- `code/api/sqlc.yaml`: engine `postgresql`, schema `internal/migrations` (sqlc reads goose files and ignores the Down section), queries `internal/store/queries`, output `internal/store/db`, `sql_package: pgx/v5`. One override: `booths.token_hash` becomes Go `string`, because sqlc types generated columns as nullable (verified with sqlc 1.31.1).
- Pinned: `github.com/jackc/pgx/v5 v5.13.0`, `github.com/pressly/goose/v3 v3.30.2`, `sqlc v1.31.1`.

### Queries

- `ListBooths :many` ordered by `id`. The ETag depends on that order.
- `CreateBooth :one`, `UpdateBooth :one` (sets `updated_at = now()`, since the table has no trigger), `DeleteBooth :execrows`.
- All four use `SELECT *` or `RETURNING *`, so sqlc returns its `Booth` model everywhere and the wrapper needs one mapping function to `api.Booth`. Explicit column lists would produce one row type per query.
- `UpdateBooth` returning `pgx.ErrNoRows`, and `DeleteBooth` affecting zero rows, become `api.ErrNotFound`. Other errors are wrapped with the operation name and returned unchanged otherwise.

### Startup

`main.go`, in order: `config.Load(os.Getenv)`, open a `database/sql` handle through `pgx/v5/stdlib` and run `migrations.Up`, close it, open the `pgxpool`, build the store and `api.NewRouter(store, cfg.AdminSecret)`, serve on `cfg.Addr`. Any error is logged and the process exits non-zero, so an unreachable database fails fast (the compose restart policy in SPEC-006 retries). Goose runs each migration in a transaction.

- The Hello World route and `main_test.go` are deleted; `/` now answers with the router's JSON 404.
- Server timeouts become named constants: read header 5 s (existing), read 10 s, write 10 s, idle 60 s.

### Tests

- Integration tests read `TEST_DATABASE_URL`. When it is empty the test is skipped, unless the `CI` environment variable is set, in which case it fails. This keeps a misconfigured workflow from passing with every store test skipped.
- Each test creates a throwaway schema, applies `migrations.Up` with `search_path` set to it, and drops it afterwards. Tests never truncate tables, so pointing the variable at the development database is safe.
- Development flow: `docker compose -f code/docker-compose.yml up -d --wait postgres`, then `TEST_DATABASE_URL=postgres://postgres:postgres@localhost:5432/arctf?sslmode=disable` with `cd code/api && just test`. Document these two lines in `AGENTS.md`.

### Development database

`code/docker-compose.yml` (now empty) gets one service, `postgres`: image `postgres:18-alpine`, user `postgres`, password `postgres`, database `arctf` (matching `code/api/.env.example`), published on `127.0.0.1:5432` only, a `pg_isready` healthcheck, and a named volume mounted at `/var/lib/postgresql`. In PostgreSQL 18 images the data directory moved below that path; a volume at the old `/var/lib/postgresql/data` would not persist anything.

### CI

`ci-go.yml` stops calling the reusable workflow, which cannot take service containers, and uses the composite actions of `dotactions/go` (same pin as SPEC-004) in two jobs, both with `timeout-minutes: 10`, `persist-credentials: false` on checkout and only `contents: read`:

- `lint`: checkout, `setup`, `lint`, then `sqlc-dev/setup-sqlc` (`sqlc-version: 1.31.1`) and `sqlc diff` in `code/api`, so generated code that is out of date fails the build.
- `test`: a `postgres:18-alpine` service with a `pg_isready` health check, `TEST_DATABASE_URL` pointing at it, then `setup` and `test`.

The pull-request coverage comment of SPEC-004 is dropped. The test action still writes the coverage profile, but nothing posts or gates on it.

Pins: `actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1`, `sqlc-dev/setup-sqlc@bac53b7fb28c039a6c7f5736fd1e89744021bdd6 # v5.0.0`, `dotactions/go/{setup,lint,test}@1a6ae9ba565a8bd6282357d036122ca023631198 # v0.1.1`.

## Risks

1. Edited SQL without regenerating, so the generated code and the queries disagree.
2. A test deletes real data.
3. Store tests are skipped in CI without anyone noticing.
4. The list order changes, so the ETag changes with unchanged data.
5. `updated_at` never changes on update.
6. A failed or half-applied migration at startup.
7. Wiring mistakes in `main.go`, which has no automated test.

## Plan

One commit per step. Run `just fmt`, `just lint` and `just test` from `code/api` before each commit; with `TEST_DATABASE_URL` set for steps 2 and 3. Generated files are produced by `sqlc generate`, never edited.

1. `build(api): add sqlc config and booth queries`: `code/api/sqlc.yaml`, `internal/store/queries/booths.sql`, generated `internal/store/db/`, `go.mod` and `go.sum` for pgx.
2. `feat(api): add postgres store and migration runner`: `internal/store/store.go`, `internal/migrations/` runner, the test helper and `store_test.go`, `code/docker-compose.yml`, the two test-flow lines in `AGENTS.md`. Add goose to `go.mod`.
3. `feat(api): serve booths from postgres`: `cmd/api/main.go`; delete `cmd/api/main_test.go`.
4. `ci(go): run store tests against postgres and check sqlc output`: rewrite `.github/workflows/ci-go.yml`. Run `actionlint` and `zizmor`.

## Verification

| Risk | Check |
| --- | --- |
| 1 | `sqlc diff` in the `lint` job; locally `cd code/api && sqlc diff` prints nothing |
| 2 | A store test pins the throwaway-schema behaviour: after the test the schema is gone and a table in `public` is untouched |
| 3 | The `CI` guard: with `CI=true` and an empty `TEST_DATABASE_URL` the helper fails (checked once by hand); the `test` job log lists the store tests as run, not skipped |
| 4 | Create three booths, delete the middle one, create another: `ListBooths` returns ascending ids |
| 5 | After `UpdateBooth`, `updated_at` is later than `created_at` (read with a direct query in the test) |
| 6 | `migrations.Up` on an empty schema creates `booths`; a second call changes nothing |
| Store | Create returns the database-computed `token_hash` (hex SHA-256 of the token) and the stored `accepted_answers`; update changes all four fields; update and delete of an unknown id return `api.ErrNotFound`; a blank flag, empty `accepted_answers` and a duplicate token each return an error |
| 7 | For the human: start the development database, run `go run ./cmd/api` with `ADMIN_SECRET` set, create a booth through `POST /admin/booths`, read it back with `GET /booths` and an `X-Device-ID`, restart the API and read it again. Then stop PostgreSQL and start the API: it exits non-zero within seconds with the connection error |
| CI | The `lint` and `test` jobs are green on the PR (for the human); `actionlint` and `zizmor` report nothing |

## Assumptions

- One API instance per deployment (Technical Direction, "Rate limit"), so migrations need no advisory lock.
- The development database password is `postgres`, safe because the port is bound to loopback.
- Dependency versions were the latest on the module proxy on 2026-12-03.
