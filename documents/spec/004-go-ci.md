# SPEC-004: Go CI

Status: draft

Follows the pattern of `.github/workflows/ci-flutter.yml`. The quality gate it enforces is in `AGENTS.md`.

## Why

The Go API has no CI. The quality gate (format, lint, test) only runs in the lefthook pre-commit hook, which anyone can skip, and nothing runs the tests on a pull request. Two related gaps: `.env` is not gitignored although `AGENTS.md` says it is, and no Dependabot config exists, so SHA-pinned actions never update.

## Scope / Non-goals

In scope:

- `.github/workflows/ci-go.yml`, calling the reusable workflow of `dotactions/go`.
- A root `.golangci.yml` with the linter set and `gofmt -s`, enforced in CI; local formatting and `just lint` follow.
- `.github/dependabot.yml` for `github-actions` and `gomod`.
- `.gitignore` entries for `.env` files and the Go test outputs.

Non-goals (do not do these here):

- Service containers or integration tests. SPEC-005 replaces this workflow's reusable call with the composite actions to get a PostgreSQL service.
- `govulncheck`: `security.yml` already runs Trivy on `go.mod`. Add it later if reachability analysis is wanted.
- Docker image builds (SPEC-006), release or deploy jobs, coverage thresholds.
- Branch protection. It is a repository setting; a human makes the check required after the first green run.
- Dependabot for Flutter (`pub`) or Docker.

## Design

- **Reusable workflow, not the composite actions.** `dotactions/go/.github/workflows/ci.yml` gives parallel lint and test jobs plus a coverage PR comment for about 20 lines. Pin it by the SHA of its release tag with `git ls-remote`. Inputs: `working-directory: code/api`; the race detector and the coverage report stay at their defaults (on).
- **Permissions.** Top-level `contents: read`. The calling job grants `contents: read`, `actions: read`, `pull-requests: write` and `statuses: write`, which the reusable workflow requires even with the report disabled. It skips the report on fork PRs by itself.
- **Triggers** mirror `ci-flutter.yml`: push to `main` and every pull request, filtered to `code/api/**`, `.golangci.yml`, `.github/workflows/ci-go.yml` and `!**.md`. Concurrency group `${{ github.workflow }}-${{ github.ref }}`, with `cancel-in-progress` off on `main`. Workflow name: `Go CI Pipeline`.
- **`.golangci.yml` at the repo root:** `version: "2"`, `default: none` with an explicit list: `errcheck`, `govet`, `ineffassign`, `staticcheck`, `unused`, `gosec`, `goconst`, `revive`, `gocritic`, `dupl`, `gocognit` (15) and `nestif`, plus the `gofmt` formatter with `simplify: true`. `revive` runs `exported`, `package-comments`, `early-return`, `redundant-import-alias`, `use-any` and `file-length-limit` (300, comments and blank lines skipped), which matches the 300-line rule. Test files are exempt from `dupl`, `goconst`, `gocognit` and `nestif`: table tests repeat strings by nature (12 `goconst` findings otherwise). `AGENTS.md` lists the same set. golangci-lint finds the config by searching parent directories and analyses the module in its working directory, so it must run from `code/api` (CI sets `working-directory`; `just lint` and the lefthook job run there). At the repo root it logs a typecheck error and exits non-zero, although it still prints `0 issues.`.
- **Local tooling follows CI.** `code/api/justfile` `fmt` and the `gofmt` job in `lefthook.yml` change to `gofmt -s`; otherwise `just fmt` passes and CI fails on simplifiable code. `just lint` runs only `golangci-lint`, since `govet` is one of its linters.
- **`.gitignore`:** `.env`, `.env.*` with `!.env.example`, `code/api/coverage.out`, `code/api/unit-tests.xml` (the test action writes the last two into the module directory). The current file has no trailing newline; add one before appending.
- **Dependabot:** `github-actions` for `/` and `gomod` for `/code/api`, both weekly.

## Risks

1. The first run reports a data race, or `gofmt -s` finds changes in existing code.
2. The path filter misses a file that affects the Go build, so a broken change merges without CI.
3. The check is not required by branch protection, so a red run does not block a merge.
4. A mutable action reference lets upstream change what CI executes.
5. golangci-lint runs in the wrong directory, or a rule is misconfigured, and reports `0 issues.` without analysing anything.

## Plan

One commit per step. Run `cd code/api && just fmt`, `just lint` and `just test` before each commit.

1. `chore: ignore env files and go test output`: `.gitignore`.
2. `chore(api): enforce gofmt -s and lint rules`: `.golangci.yml`, `code/api/justfile`, `lefthook.yml`, and any reformatting of existing code that `gofmt -s -w .` produces.
3. `ci(go): add go workflow`: `.github/workflows/ci-go.yml`. Run `actionlint` and `zizmor` on it and fix the findings.
4. `ci: add dependabot`: `.github/dependabot.yml`.

## Verification

| Risk | Check |
| --- | --- |
| 1 | Before pushing, `cd code/api && go test -race ./...` passes and `gofmt -s -l .` prints nothing. Fix any race in its own `fix(api)` commit, with a regression test |
| 1 | After pushing, the `Go CI Pipeline` run is green on the PR (for the human) |
| 2 | A PR that touches only `code/flutter` does not start Go CI; one that touches only `.golangci.yml` does (for the human) |
| 3 | After the first green run, the human marks the Go CI jobs required in the branch protection of `main` |
| 4 | `actionlint` and `zizmor` report nothing; every `uses:` is a 40-character SHA with its version in a comment |
| 1 | A throwaway commit with unformatted Go fails the lint job, then is dropped (for the human, optional) |
| 5 | `cd code/api && golangci-lint run -v` logs the config file used, the active linters and the packages loaded; a canary file with a deeply nested `if` and an exported function without a doc comment makes `nestif` and `revive` fire, then is deleted (done once by hand on 2026-12-03) |
| Dependabot | The repository's Dependabot page lists both ecosystems without errors (for the human) |

## Assumptions

- Commands run from `code/api` through its own `justfile` (`cd code/api && just <recipe>`). The root `justfile` exposes the same module as `just go <recipe>`, while `AGENTS.md` says `just api`; this spec does not change that.
- Weekly Dependabot runs and no grouping are enough for a handful of dependencies.
