---
status: approved
pr: []
depends: [002, 005, 007]
supersedes: []
superseded_by: []
---

# SPEC-008: API Integration Test

Builds on [SPEC-002](002-api.md) (contract), [SPEC-005](005-api-storage.md) (PostgreSQL store, isolated test schemas) and [SPEC-007](007-api-answers.md) (answer endpoint, rate limit, staff override). No contract or decision changes; this spec only adds a test and the refactor it needs.

## Why

Every piece is tested on its own. The handlers run against `fakeStore`, and the store runs against PostgreSQL but without HTTP. What no test does is run the real router on the real store, the way the app and the coach client use it: an admin creates a booth, a participant lists booths, answers, gets the flag. The seams in between are untested:

- whether real rows come back through the handlers correctly (token hash, empty slices, ID order, `ErrNotFound` mapping);
- whether a participant response built from real data leaks a token, answer or flag;
- whether the ETag changes after an admin edit;
- the wiring in `cmd/api/main.go`. `NewRouter(store, adminSecret, overrideCode, limiter)` takes two adjacent strings, so swapping `cfg.AdminSecret` and `cfg.StaffOverrideCode` compiles and passes every current test.

## Scope / Non-goals

In scope:

- Extract handler construction from `run()` in `cmd/api/main.go` so the test and `main` share one code path.
- Move the isolated-schema helper from `internal/store/store_test.go` into a shared `internal/testdb` package.
- One journey test in `cmd/api`, driving the API over HTTP through `httptest.NewServer`.

Non-goals:

- Re-testing what the unit tests own: per-field validation, Levenshtein boundaries, normalisation tables, limiter sliding windows.
- Black-box tests against Docker Compose or the built image. CI already builds the image and validates both compose files; "the container starts" stays a runbook check.
- Testing the listener, timeouts or `ListenAndServe`.
- Load or concurrency testing.

## Design

### Handler construction

`cmd/api/main.go` gets one function that does what `run()` does today between loading the config and serving:

```go
// newHandler runs migrations, opens the booth pool and builds the router.
// The returned func closes the pool.
func newHandler(ctx context.Context, cfg config.Config) (http.Handler, func(), error)
```

- Steps (unchanged): `sql.Open` → `migrations.Up` → close → `pgxpool.New` → `api.NewRouter(store.New(pool), cfg.AdminSecret, cfg.StaffOverrideCode, api.NewWindowLimiter(answerLimit, answerWindow, time.Now))`.
- `run()` becomes `config.Load(os.Getenv)` → `newHandler` → `defer closePool()` → `http.Server{…}.ListenAndServe()`.
- The error wrapping and messages stay as they are.
- Not chosen: `run(ctx, getenv, listener)`. `run` blocks in `Serve` and has no shutdown path, so the test would need a goroutine and `Shutdown` for no extra coverage.

### Shared test database helper

Package `internal/testdb`, a normal `.go` file. Test helpers in `_test.go` files cannot be imported across packages.

```go
// URL creates an empty schema, registers its cleanup on t and returns
// TEST_DATABASE_URL with search_path set to it. It skips when the variable
// is unset and fails when it is unset in CI.
func URL(t testing.TB) (url, schema string)
```

- Moved unchanged from `store_test.go`: `testDatabaseURL`, `schemaName`, `withSearchPath`, the `CREATE SCHEMA` and the `DROP SCHEMA … CASCADE` cleanup.
- `store_test.go` keeps its own `testPool`, built on `testdb.URL`. Migrations, the idempotence check and `TestMigrationIsolation` stay in the store package because they test the store.
- The package imports `testing` and `testify/require`, so it is internal and only test code may import it. Nothing in `cmd/api` or `internal/api` uses it outside `_test.go` files.

### Test setup

File `cmd/api/integration_test.go`, `package main`. Named for what it is, not for `main.go`: the file tests the assembled API, not `main()`.

- `config.Load` with a map-backed `getenv`: `DATABASE_URL` from `testdb.URL`, a 32-byte `ADMIN_SECRET`, a `STAFF_OVERRIDE_CODE`. Going through `config.Load` and `newHandler` means migrations at startup, config parsing and the argument order are all exercised.
- `httptest.NewServer(handler)`. Requests go through `server.Client()`, so the response bodies, headers and status codes are the real ones.
- Rate limit: the real limiter with `time.Now`. Each journey step uses a fresh random UUID as `X-Device-ID`, so the 3-per-minute limit only triggers in the step that tests it. No clock injection, no sleeping.
- Small helpers in the test file: `do(t, method, path, headers, body) *http.Response` and `decode[T](t, resp) T`. No assertion framework beyond `testify`.

### Journey

One test function, `TestIntegrationJourney` (the prefix lets `go test ./cmd/api -run Integration` select it), with ordered `t.Run` steps that share state (booth IDs, tokens, ETag). A step that fails stops the steps after it (`require` on the values they depend on).

1. **Admin creates booths.** `POST /admin/booths` twice → `201`. `payload` matches `arctf://b/<token>`; the token is pulled out of it for later steps. Booth 1 accepts `"Kerberos"`, booth 2 accepts `"nmap"`.
2. **Participant lists booths.** `GET /booths` → `200`, two booths in ID order, `tokenHash == hex(sha256(token))`, presentation and question as created. The raw body contains neither token nor flag nor accepted answer (substring check on the bytes, not only the decoded struct).
3. **Cached list.** The same request with `If-None-Match: <ETag>` → `304` with an empty body.
4. **Admin edits.** `PUT /admin/booths/{id1}` with an extra accepted answer → `200`, same `payload` (the token is unchanged). `GET /booths` with the old ETag → `200` and a new ETag.
5. **Answers.** Each sub-step uses its own device ID:
   - wrong answer → `200 {"correct":false}`, no `flag` key in the body;
   - exact answer → `200`, `flag` equals booth 1's flag;
   - `"  kérberos "` (case, whitespace, diacritic) → flag;
   - one typo (`"kerberoz"`) → flag;
   - the added accepted answer from step 4 → flag;
   - staff override code on booth 2 → booth 2's flag (proves `STAFF_OVERRIDE_CODE` reached the router, not the admin secret);
   - booth 2's token on booth 1 → `404 not_found`;
   - the admin secret as the answer → `{"correct":false}` (the other half of the swap check).
6. **Rate limit.** One device: 3 attempts pass, the 4th → `429 rate_limited` with an integer `Retry-After` ≥ 1.
7. **Admin deletes.** `DELETE /admin/booths/{id2}` → `204`. Answering booth 2 with its token → `404`. `GET /booths` → one booth. `GET /admin/booths` → one booth, matching step 4's response.
8. **Access control.** `GET /admin/booths` without `Authorization`, and with the override code as Bearer → `401 unauthorized` with `WWW-Authenticate: Bearer`. `GET /booths` without `X-Device-ID` → `400 invalid_request`.

Admin validation failures and malformed bodies are not in the journey; `admin_test.go` and `answers_handler_test.go` own them.

### File layout

- `cmd/api/main.go` stays well under 300 lines.
- `cmd/api/integration_test.go` holds the setup, helpers and journey. If it grows past 300 lines, move step 8 to `cmd/api/integration_access_test.go` as `TestIntegrationAccess`.
- `internal/testdb/testdb.go` is about 60 lines.
- The exported `URL` has a doc comment (revive). Test files are exempt from `dupl`, `goconst`, `gocognit` and `nestif`, so a long sequential journey does not need to be broken up for lint.

## Risks

1. The journey shares state between steps, so one failure cascades. Mitigation: `require` stops dependent steps; step names say where it broke.
2. The `newHandler` extraction changes startup behaviour (order of migrations and pool, or error messages). Mitigation: steps moved verbatim; the dev stack still starts (Verification 3).
3. The real limiter with `time.Now` makes the test flaky if steps share a device ID by mistake. Mitigation: one fresh UUID per sub-step, generated by a helper.
4. Moving the schema helper breaks the store tests or their skip-outside-CI behaviour. Mitigation: `store_test.go` runs green before and after with `TEST_DATABASE_URL` set, and skips without it.
5. The test is skipped locally when `TEST_DATABASE_URL` is unset, so it can look green without running. Mitigation: it fails in CI when unset (same rule as SPEC-005); run it with the variable set before reporting done.

## Plan

One commit per step. Run `just api fmt`, `just api lint` and `just api test` with `TEST_DATABASE_URL` set before each commit.

1. `refactor(api): share isolated test schema helper`: `internal/testdb`, `store_test.go` uses it.
2. `refactor(api): extract handler construction from main`: `newHandler`, `run()` calls it.
3. `test(api): add integration journey test`: `cmd/api/integration_test.go`.
4. `spec(008): mark as done`.

## Verification

1. `just api fmt`, `just api lint` (from `code/api`) and `just api test` with `TEST_DATABASE_URL=postgres://postgres:postgres@localhost:5432/arctf?sslmode=disable` all pass; `go test -v ./cmd/api -run Integration` shows every journey step ran, none skipped.
2. Swap `cfg.AdminSecret` and `cfg.StaffOverrideCode` in `newHandler` locally: the journey fails in steps 5 and 8. Revert.
3. `docker compose -f code/docker-compose.dev.yml up` still starts the API and `GET /booths` with a device ID returns `200`.
4. The CI `test` job runs the new test against its PostgreSQL service without workflow changes.

## Assumptions

- The CI `test` job already sets `TEST_DATABASE_URL` and runs `go test ./...`, so `cmd/api` is picked up without workflow changes.
- `testify` is already a module dependency; no new dependencies.
- `server.Client()` follows no redirects that matter here; no route redirects (SPEC-003 guards `/admin`).
