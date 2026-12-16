---
status: done
pr: [13]
depends: [002]
supersedes: []
superseded_by: []
---

# SPEC-003: API Router

Builds on [SPEC-002](002-api.md), the contract this router serves. The stack rules (plain `net/http`, middleware as `func(http.Handler) http.Handler`) come from the [Technical Direction](../technical-direction.md) and `AGENTS.md`.

## Why

The API has contract types and helpers (`internal/api`) but no routes. This step adds the HTTP layer for the booth read and admin endpoints so it can be reviewed and tested without a database. Storage (sqlc, pgx, goose) and the answer endpoint follow in their own specs.

## Scope / Non-goals

In scope:

- `NewRouter`: a `http.Handler` built on `http.ServeMux`.
- A `Store` interface owned by the `api` package, used by the handlers.
- `GET /booths` with `ETag` / `If-None-Match`.
- `GET/POST /admin/booths`, `PUT/DELETE /admin/booths/{id}`.
- Middleware: panic recovery, device ID check, admin auth.
- A JSON catch-all 404.

Non-goals (do not do these here):

- `POST /booths/{id}/answers`, the rate limiter, the answer check. A later spec covers all three together.
- A `Store` implementation, sqlc, pgx, goose, migrations.
- Changes to `cmd/api/main.go`. It keeps the Hello World mux until the storage spec wires `config.Load`, the store and `NewRouter`.
- Request logging, CORS, server timeouts, graceful shutdown.
- A router framework (Gin, chi, Echo). Rejected: the only gain is a JSON 405, and it would replace `DecodeJSON` and `Validate` semantics this API already has.

## Design

### Router

```go
func NewRouter(store Store, adminSecret string) http.Handler
```

- Participant routes are wrapped in the device ID middleware individually. Admin routes are not, so they need no `X-Device-ID`.
- Admin routes are registered on a separate inner mux with full paths (`GET /admin/booths`). That mux is mounted on `/admin/` behind the admin auth middleware, and only when `adminSecret != ""`. Without auth nothing under `/admin/` resolves, so routes cannot be probed. With no secret, `/admin/...` falls through to the catch-all 404 (SPEC-002 4.2 "not mounted").
- `/admin` without a trailing slash is mounted on the same authenticated handler. Otherwise `ServeMux` answers it with a redirect to `/admin/` before auth runs, which tells anyone whether admin is mounted.
- Catch-all `/` writes `WriteError(w, NotFound)`, so unknown paths get the JSON body. The inner admin mux needs the same catch-all for authenticated requests to unknown admin paths.
- The recovery middleware wraps the whole router. It logs the panic value and writes `Internal`. Without it, `net/http` drops the connection without a response.
- **No 405.** The catch-all `/` matches every method, so a wrong method on a known path (`POST /booths`) gets the JSON 404 instead of `ServeMux`'s plain-text 405. Every error stays JSON, as SPEC-002 §2 requires, at the cost of a less precise status for requests the clients never send.

### Store

Consumer-owned and minimal. `GetBooth` is added with the answer endpoint, not now.

```go
var ErrNotFound = errors.New("not found")

type Booth struct {
    ID              int64
    Token           string
    TokenHash       string
    Question        string
    AcceptedAnswers []string
    Flag            string
    Presentation    string
}

type Store interface {
    ListBooths(ctx context.Context) ([]Booth, error)               // ordered by id
    CreateBooth(ctx context.Context, token string, in BoothInput) (Booth, error)
    UpdateBooth(ctx context.Context, id int64, in BoothInput) (Booth, error) // ErrNotFound
    DeleteBooth(ctx context.Context, id int64) error                // ErrNotFound
}
```

- `ListBooths` ordered by `id` is part of the contract: the `ETag` must not change while the data stays the same.
- `Booth` maps to the existing contract types via two methods: `Participant() ParticipantBooth`, and `Admin() AdminBooth`, which sets `Payload` with `Payload(token)`.
- Errors other than `ErrNotFound` become `Internal` and are logged.

### Handlers

- Request bodies: `http.MaxBytesReader(w, r.Body, MaxBodyBytes)` → `DecodeJSON` → `Validate`. Any failure gives `InvalidRequest`.
- `{id}`: `strconv.ParseInt`. A non-numeric or non-positive id is `NotFound`, not `InvalidRequest`. To the client it is an unknown booth, and SPEC-002's error table stays unchanged.
- Admin handler order: auth → id → body → store.
- `POST /admin/booths` generates the token with `NewToken`. A token collision on the unique constraint returns `Internal` without a retry; at 128 bits a collision is not a realistic case.
- Success bodies are written by `writeJSON(w, status, v)`. `GET /booths` encodes its body once for the `ETag` and writes those exact bytes with `writeJSONBody(w, status, body)`, so the `ETag` is the hash of the body sent (SPEC-002 2.1). Lists encode as `[]`, never `null`, and so do `acceptedAnswers`.
- `GET /booths` marshals the body first, sets `ETag: ETag(body)`, and returns `304` with no body if any comma-separated entry of `If-None-Match` equals the tag or is `*`.

### Middleware

- Device ID: `ValidDeviceID(r.Header.Get(DeviceIDHeader))`, else `InvalidRequest`.
- Admin auth: expects `Authorization: Bearer <secret>`. It compares `sha256(given)` with `sha256(secret)` using `subtle.ConstantTimeCompare`, so the secret's length doesn't leak either (`TokenEqual` returns early when lengths differ). A failure gives `Unauthorized` plus `WWW-Authenticate: Bearer` (RFC 6750).

## Risks

1. Admin routes reachable without the secret, or without auth.
2. `GET /booths` leaks token, answers or flag.
3. Unstable `ETag`, so the app re-downloads on every start, or a `304` sent for changed data.
4. A non-JSON error body that breaks the app's error parsing (404 default text, panics).
5. A `null` list that crashes the Dart decoder.
6. An oversized or unknown-field body that gets accepted.

## Plan

One commit per step, Conventional Commits with the `api` scope. All files are in `code/api/internal/api/` unless a path says otherwise. Keep each file under 300 lines.

1. `feat(api): add booth store interface`: `store.go` with `ErrNotFound`, `Booth`, `Store`, `Participant()`, `Admin()`. Add the mapping tests to `booth_test.go` or a new `store_test.go`.
2. `feat(api): add router and middleware`: `router.go` with `NewRouter`, the catch-alls, recovery, device ID, admin auth, `writeJSON`, plus `router_test.go`. Put the fake `Store` in a `_test.go` file shared by the handler tests.
3. `feat(api): serve participant booth list`: `participant.go` (`GET /booths`), plus `participant_test.go`.
4. `feat(api): add admin booth endpoints`: `admin.go` (list, create, update, delete), plus `admin_test.go`.

Before each commit: `just api fmt`, `just api lint` (zero findings), `just api test`.

## Verification

All checks use `httptest` against `NewRouter` with the fake store.

| Risk | Check |
| --- | --- |
| 1 | Secret set: no, wrong, wrong-length and non-Bearer `Authorization` → 401 with `WWW-Authenticate` on each admin route. Correct secret → handler runs. Empty secret → `/admin/booths` is a JSON 404 even with a header. Authenticated unknown admin path → JSON 404 |
| 2 | Decode the `GET /booths` body into `map[string]any`: keys are exactly `id`, `tokenHash`, `question`, `presentation` |
| 3 | Same store data twice → same `ETag`. Matching `If-None-Match` → 304 and empty body. A list with the tag among others, and `*` → 304. Changed data → 200 with a new tag |
| 4 | Unknown path → 404 with `{"error":"not_found"}`. A handler that panics → 500 with `{"error":"internal"}`. Missing or invalid `X-Device-ID` on `GET /booths` → 400 |
| 5 | Empty store → body `[]` on both list endpoints |
| 6 | Body over 16 KiB, an unknown field, trailing JSON, or a blank or padded `flag` → 400. Non-numeric, zero, negative and missing ids → 404. Store `ErrNotFound` on PUT/DELETE → 404. Other store error → 500 with no detail in the body |

## Assumptions

- The handlers live in package `api` next to the contract types; there is no `handlers` subpackage.
- `main.go` and `main_test.go` stay unchanged in this PR.
- No logger dependency: `log.Printf` for recovered panics and store errors.
