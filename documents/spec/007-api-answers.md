---
status: done
pr: [25]
depends: [002, 003, 005]
supersedes: []
superseded_by: []
---

# SPEC-007: API Answer Endpoint

Builds on [SPEC-002](002-api.md) (contract: `POST /booths/{id}/answers`, rate limit, error codes), [SPEC-003](003-api-router.md) (router, `Store` interface) and [SPEC-005](005-api-storage.md) (PostgreSQL store; `GetBooth` and the answer endpoint were deferred to this spec). The answer check and rate limit rationale are in the [Technical Direction](../technical-direction.md#answer-check).

## Why

The API lists booths but cannot yet hand out a flag. The answer endpoint is the only other call the app makes, and its contract is frozen, so the Flutter work (scan, question, retry flow) can build against the real API once it exists.

## Scope / Non-goals

In scope:

- `POST /booths/{id}/answers` as specified in SPEC-002 §4.1.
- `GetBooth` on `Store`: sqlc query, `internal/store` method, fake.
- The answer check (normalise, fuzzy match) as pure functions.
- The in-memory rate limiter.
- The staff override code (`STAFF_OVERRIDE_CODE`, already loaded by config).
- Wiring in `NewRouter` and `cmd/api/main.go`.

Non-goals:

- Persisting attempts or solves, metrics, logging of answers.
- Rate limiting admin routes, a janitor goroutine, a cap on limiter keys.
- Changing the SPEC-002 contract, the error codes or the migration.
- Tuning the Levenshtein thresholds (starting values, tuned with real answers).

## Design

### Request flow

Order is fixed by SPEC-002; the handler only composes the pieces below.

1. `requireDeviceID` (existing) → `400` on a missing or non-UUID header.
2. Decode the body with `DecodeJSON`: `token` non-empty, `answer` 1–200 runes on the raw value → `400`.
3. `limiter.Allow(deviceID)`. Denied → `WriteRateLimited` with the retry delay rounded up to whole seconds. Every attempt that passes step 2 counts, including those that end in `404`. A stale cached booth (deleted by an admin) therefore costs an attempt; accepted, because token guessing must never be free.
4. `store.GetBooth(ctx, id)`. `ErrNotFound` → `404`. A non-numeric `{id}` → `404`, not `400`, so probing cannot tell the two apart.
5. Token compare, constant time (sha256 of both sides, then `subtle.ConstantTimeCompare`, same as `adminAuth`). Mismatch → `404`.
6. `correct := staffOverride(code, answer) || answerMatches(answer, booth.AcceptedAnswers)`.
7. `200 {"correct":true,"flag":…}` or `200 {"correct":false}`. A solved booth is not tracked, so a repeat answer behaves the same and returns the flag again.

Validation failures in step 2 do not count as attempts: the request never reaches the check.

### Answer check

File `internal/api/answer.go`, pure functions, no I/O.

- `normalise(s string) string`: trim, lowercase, collapse runs of whitespace to one space, strip diacritics (NFD decompose via `golang.org/x/text/unicode/norm`, drop `unicode.Mn` runes, recompose). Stdlib has no diacritic strip; `x/text` is the standard answer and is pinned.
- `levenshtein(a, b string) int`: over runes, two-row dynamic programming.
- `maxDistance(accepted string) int`: `1` when the normalised accepted answer has ≤ 8 runes, else `2`. The bucket uses the accepted answer's length, not the submitted one, so a short accepted answer (`ssh`) is never matched by a long submission.
- `answerMatches(answer string, accepted []string) bool`: normalise both sides, correct when any distance ≤ `maxDistance(accepted)`. Distance 0 is the exact match.
- A normalised answer that is empty (e.g. only diacritic-free whitespace, which passes the 1–200 rune check) never matches.

### Staff override

`staffOverride(code, answer string) bool`: false when `code` is empty; otherwise compared on the raw submitted value, sha256 + `ConstantTimeCompare`. No normalisation and no fuzzy match: a fuzzy master code would let a near-miss unlock every booth. It counts as a rate-limited attempt like any other.

### Rate limiter

File `internal/api/ratelimit.go`.

```go
// Limiter decides whether a device may make another answer attempt.
type Limiter interface {
    Allow(deviceID string) (retryAfter time.Duration, ok bool)
}
```

The interface is owned by `internal/api` (the consumer). The implementation `NewWindowLimiter(limit int, window time.Duration, now func() time.Time)` keeps `map[deviceID][]time.Time` behind a `sync.Mutex`:

- Sliding window: drop timestamps older than `now() - window`, deny when `limit` remain, otherwise record and allow. `retryAfter` is when the oldest remaining timestamp leaves the window.
- Memory: expired keys are swept inside `Allow` (the touched key is deleted when its window is empty; a full scan of the map runs when the last sweep is older than one window). No goroutine and no key cap. // shortcut: a flood of fake device IDs grows the map for one window, upgrade to a key cap if the API is ever exposed beyond the venue.
- Values: limit 3 per window of 1 minute, as constants in `main.go`.
- `now` is injected so tests do not sleep.

### Store

- `queries/booths.sql`: `-- name: GetBooth :one` `SELECT * FROM booths WHERE id = $1;`, then `sqlc generate`.
- `Store` gains `GetBooth(ctx, id int64) (Booth, error)`; `pgx.ErrNoRows` → `api.ErrNotFound`, like `UpdateBooth`.
- `fakeStore` in `fake_store_test.go` gets a `get` func field.

### Wiring

`NewRouter(store Store, adminSecret, overrideCode string, limiter Limiter)`. The route is mounted behind `requireDeviceID`: `mux.Handle("POST /booths/{id}/answers", requireDeviceID(postAnswer(store, overrideCode, limiter)))`. Existing call sites (`main.go`, `participant_test.go`, `router_test.go`, `admin_test.go`) pass `""` and an always-allow limiter, or the new arguments in `main.go`. `main.go` passes `cfg.StaffOverrideCode` and `api.NewWindowLimiter(answerLimit, answerWindow, time.Now)`.

### File layout

Each file stays under 300 lines and under `gocognit` 15: `answer.go` (check, override), `ratelimit.go`, `answers_handler.go` (handler and request decoding). The handler delegates every decision to a named function so no branch nest exceeds the lint limit.

## Tests

Written first, in the same commit as the code.

- `answer_test.go` (table): normalisation (case, whitespace runs, `é`→`e`, mixed), distance boundaries (exactly 8 runes with 1 error ok, 2 errors rejected; 9 runes with 2 errors ok, 3 rejected), the short-accepted/long-submission case, several accepted answers, empty-after-normalise, multi-byte runes.
- `ratelimit_test.go` (fake clock): 3 allowed then denied with the right `retryAfter`; window slides; devices are independent; sweep deletes expired keys.
- `answers_handler_test.go` (fake store and limiter): correct → flag; wrong → no `flag` field in the body; wrong token, unknown id, non-numeric id → identical `404`; rate limited → `429` + `Retry-After`; `404` paths consume an attempt, `400` paths do not; override accepted, override unset never matches an empty-looking answer; unknown JSON field and oversize body → `400`; missing device ID → `400`.
- `store_test.go` (integration, needs `TEST_DATABASE_URL`): `GetBooth` returns the row, unknown id → `ErrNotFound`.

## Risks

1. The flag or accepted answers leak in a wrong-answer response or in an error body.
2. A timing difference between "unknown booth" and "wrong token" reveals which booth ids exist. Mitigation: both return the same `404`; the token compare is constant time; the lookup time difference is accepted.
3. Fuzzy threshold too loose (accepts a different but similar answer) or too strict (rejects a typo). Staff override is the escape hatch.
4. The limiter map grows without bound under spoofed device IDs (accepted, see shortcut).
5. Limiter state is lost on API restart, giving every device a fresh budget (accepted, SPEC-002).
6. The sweep races with `Allow`; the mutex covers both.
7. `NewRouter` signature change misses a call site (compile error, caught by `go vet`).

## Plan

One commit per step. Run `just api fmt`, `just api lint` and `just api test` before each commit; set `TEST_DATABASE_URL` for step 1.

1. `feat(api): add GetBooth to the store`: query, generated code, `Store` method, fake, integration test.
2. `feat(api): add answer check`: `answer.go`, `answer_test.go`, `golang.org/x/text` in `go.mod`.
3. `feat(api): add in-memory rate limiter`: `ratelimit.go`, `ratelimit_test.go`.
4. `feat(api): add answer endpoint`: handler, `NewRouter` signature, existing call sites, handler tests, `main.go` wiring.
5. `spec(007): mark as done`.

## Verification

1. `just api fmt`, `just api lint`, `just api test` pass (with `TEST_DATABASE_URL` for the store test).
2. Against the dev stack: `curl` a booth created through `/admin/booths` with its token: correct answer returns the flag, a typo within the threshold returns the flag, a wrong answer returns `{"correct":false}`, the fourth attempt within a minute returns `429` with `Retry-After`.
3. A wrong token and an unknown booth id return byte-identical `404` bodies.
4. The `.env.example` already documents `STAFF_OVERRIDE_CODE`; confirm, and with it set the code unlocks any booth.

## Assumptions

- `golang.org/x/text` is acceptable as a new dependency (diacritic stripping has no stdlib equivalent); verify the pinned version against the package source before use.
- Event scale is tens of booths; one indexed row read per attempt is negligible.
- A single API instance serves the event, so in-memory limiter state is correct.
