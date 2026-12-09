---
status: done
pr: [22]
depends: [004, 005]
supersedes: []
superseded_by: []
---

# SPEC-006: API Deployment

Builds on [SPEC-005](005-api-storage.md), which gives the API a database and a development `code/docker-compose.yml` (renamed `docker-compose.dev.yml` here) with a `postgres` service, and on [SPEC-004](004-go-ci.md). The deployment decision is in the [Technical Direction](../technical-direction.md), section "Deployment".

## Why

On event day the API and PostgreSQL run from Docker Compose on a laptop at the venue. During development, teammates without a Go toolchain (the Flutter developers) also need the API running against a database, with code changes picked up without rebuilding by hand. Two compose files cover both: a development one that runs the API in watch mode, and a production one that runs the compiled binary.

## Scope / Non-goals

In scope:

- `code/api/Dockerfile` (production) and `code/api/Dockerfile.dev`, `code/api/.air.toml` and `code/api/.dockerignore`.
- `code/docker-compose.dev.yml` (development, the SPEC-005 file renamed) extended with the `api` service; `code/docker-compose.yml` (production, the default file); `code/.env.example` for the compose variables.
- CI: build the `prod` image and validate both compose files.
- Dependabot for `docker` and `docker-compose`.
- Documentation: the Deployment section of the Technical Direction, and the repository layout and commands in `AGENTS.md`.

Non-goals (do not do these here):

- TLS, a reverse proxy, a health route (`/healthz`), pushing images to a registry, deploy jobs.
- Hardening options beyond what is listed here (`read_only`, `cap_drop`, seccomp profiles).
- Backup automation; the backup is a documented manual command.
- Changes to Go code or to the API contract.

## Design

### Dockerfiles (`code/api/Dockerfile`, `code/api/Dockerfile.dev`)

- Base `golang:1.27`; the toolchain image satisfies `go 1.27.1` in `go.mod`.
- `Dockerfile.dev`: installs `github.com/air-verse/air@v1.67.4`, sets `GOMODCACHE` and `GOCACHE` under a world-writable `/cache` so the container can run as a non-root host UID, and runs `air`. The source is bind-mounted, not copied.
- `build` stage: `go mod download` in its own layer, then `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"` of `./cmd/api`.
- `Dockerfile` final stage: `gcr.io/distroless/static-debian13:nonroot`, the binary as entrypoint, `EXPOSE 8000`.
- `.air.toml` rebuilds on changes to `.go` and `.sql` files (migrations are embedded), skips `_test.go`, and builds into `tmp/`, which is gitignored.

### Development (`code/docker-compose.dev.yml`)

- `postgres` stays as defined in SPEC-005 (published on `127.0.0.1:5432`), except the volume is renamed `pgdata_dev` so it cannot be confused with the production `pgdata`.
- `api`: build context `./api`, `dockerfile: Dockerfile.dev`, source bind-mounted, named volumes for the module and build caches, `user: "${DEV_UID:-1000}:${DEV_GID:-1000}"` so files created in the bind mount are not owned by root, `depends_on` postgres with `condition: service_healthy`.
- The API publishes `8000:8000` on all interfaces, because a phone on the venue or office network must reach it during AR testing. PostgreSQL stays on loopback.
- `DATABASE_URL` is set in the service to the in-network host `postgres` and overrides anything from a file. `ADMIN_SECRET` and `STAFF_OVERRIDE_CODE` come from `code/.env`; empty means admin routes are not mounted (SPEC-002 section 6).

### Production (`code/docker-compose.yml`)

A standalone file, not an override of the development one, so nothing from watch mode leaks in.

- `postgres`: `postgres:18-alpine`, no published port, a named volume `pgdata` at `/var/lib/postgresql`, the `pg_isready` healthcheck, `restart: unless-stopped`. `POSTGRES_PASSWORD` has no default: `${POSTGRES_PASSWORD:?...}` stops `compose` when it is missing.
- `api`: built from `Dockerfile`, published on `8000:8000`, `DATABASE_URL` assembled from the same password, `ADMIN_SECRET` and `STAFF_OVERRIDE_CODE` passed through, `depends_on` postgres healthy, `restart: unless-stopped`. It has no healthcheck: a distroless image has no shell or curl, and the contract has no health route.
- `code/.env.example` lists `POSTGRES_PASSWORD`, `ADMIN_SECRET`, `STAFF_OVERRIDE_CODE`, `DEV_UID` and `DEV_GID`, with no values that work as secrets. Comments say how to generate them: `openssl rand -hex 24` for the password (it goes into a URL, so it must be URL-safe) and `openssl rand -base64 32` for the admin secret. The existing `code/api/.env.example` stays for running the API without Docker.

### Event-day runbook (goes into the Technical Direction)

- While online, build and pull: `docker compose build` and `pull`. At the venue, start with `up -d --no-build`; the venue network may have no internet.
- Set `ADMIN_SECRET` only while booths are being set up. Before the event, unset it and recreate the `api` container, so the admin routes are not mounted.
- Back up after the last booth change: `docker compose exec -T postgres pg_dump -U postgres arctf > booths-$(date +%F).sql`. Restore into an empty volume with `psql`.

### CI

Extend `ci-go.yml` (paths gain `code/docker-compose*.yml`) with an `image` job, `timeout-minutes: 15`, `contents: read`: `docker build code/api` (no push), then `docker compose -f code/docker-compose.dev.yml config -q` and the same for `code/docker-compose.yml`, with dummy values for the required variables. A broken Dockerfile should fail in a PR, not at the venue.

### Dependabot

Add the `docker` ecosystem for `/code/api` and `docker-compose` for `/code`, weekly.

## Risks

1. A lost PostgreSQL volume invalidates every printed QR code: the scan tokens exist only in the database.
2. Plain HTTP on the venue Wi-Fi exposes answers, flags and, while it is set, the admin secret.
3. `ADMIN_SECRET` stays set on event day, leaving the admin routes mounted.
4. The volume mounted at the wrong path (`/var/lib/postgresql/data`) silently loses data when the container is recreated.
5. No internet at the venue, so a build or pull fails there.
6. Root-owned files in the bind-mounted source in development.
7. A broken Dockerfile or compose file is found late.

## Plan

One commit per step. Run `just fmt`, `just lint` and `just test` from `code/api` when Go files or the workflow change, and `actionlint` plus `zizmor` for steps touching `.github/`.

1. `build(api): add dockerfile and air config`: `code/api/Dockerfile`, `Dockerfile.dev`, `.air.toml`, `.dockerignore`, `tmp/` in `.gitignore`.
2. `build: add dev and prod compose files`: `code/docker-compose.dev.yml` (renamed from `docker-compose.yml`, add `api`), `code/docker-compose.yml` (production), `code/.env.example`.
3. `ci(go): build the prod image and validate compose files`: `ci-go.yml`.
4. `ci: add docker ecosystems to dependabot`: `.github/dependabot.yml`.
5. `docs: describe dev and prod deployment`: Deployment section of `documents/technical-direction.md` (the two files, the runbook above, the TLS decision), and the repository layout and commands in `AGENTS.md`.

## Verification

| Risk | Check |
| --- | --- |
| 1 | For the human: `pg_dump` from the running production stack, restore into a fresh volume, and `GET /admin/booths` shows the same payloads |
| 2 | Recorded as accepted in the Technical Direction: the stakes are CTF points, and admin routes are mounted only during setup. No test |
| 3 | The runbook step exists; for the human: after recreating `api` without `ADMIN_SECRET`, `GET /admin/booths` answers `404` |
| 4 | For the human: `docker compose down` then `up -d` keeps the booths; `docker volume inspect` shows the mount at `/var/lib/postgresql` |
| 5 | For the human: after `build` and `pull` while online, `up -d --no-build` works with the network disabled |
| 6 | For the human: after editing a handler in development, `air` rebuilds and restarts the API within a few seconds, and `git status` shows no root-owned files |
| 7 | The `image` job builds the `prod` image and runs both `compose config -q` checks on every PR touching `code/api` or the compose files |
| Image | `docker image inspect` on the built image reports a non-root user; `docker run` without `DATABASE_URL` exits non-zero with the configuration error, so the static binary runs on the distroless base |
| Compose | For the human: `docker compose -f docker-compose.dev.yml up` (development) serves `GET /booths` from a phone on the same network |

## Assumptions

- Development machines run Linux with UID 1000, and Docker Compose v2 (`docker compose`, `--wait`).
- `golang:1.27`, `postgres:18-alpine` and `gcr.io/distroless/static-debian13:nonroot` exist (checked 2026-12-03); Dependabot keeps them current.
- The production API port is 8000 on the laptop, and the app's configured API address points at it (Technical Direction, "Deployment").
- Compose commands run from `code/`.
