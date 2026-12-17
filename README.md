# Alcodist Hub Backend

Production-grade blog API built with Go and Gin. Author authentication, blog management, comments, and share tracking — backed by MongoDB, containerized with Docker, and guarded by a six-stage GitHub Actions CI pipeline.

**Live site:** https://alcodist-hub.vercel.app/ (frontend) · **API docs:** `https://alcodist-hub.vercel.app/openapi.json`

> This is my primary personal engineering project. It began as a community blogging platform; when the other contributors moved on, I converted it into my personal blogging site and rebuilt the backend with production operations in mind — fail-fast configuration validation, deny-by-default CORS, graceful shutdown, OpenAPI drift protection, and advisory-mode container scanning. Every decision was made to run in production, not just "work on my machine."

[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?style=for-the-badge&logo=go)](https://go.dev/)
[![Gin](https://img.shields.io/badge/Gin-v1.11-000000?style=for-the-badge&logo=gin)](https://gin-gonic.com/)
[![MongoDB](https://img.shields.io/badge/MongoDB-47A248?style=for-the-badge&logo=mongodb)](https://www.mongodb.com/)
[![CI](https://img.shields.io/badge/CI-GitHub_Actions-2088FF?style=for-the-badge&logo=github-actions)](https://github.com/muthomi101/alcodist-hub-backend/actions)
[![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)](LICENSE)

---

## Origin story

Alcodist Hub started as a community blogging site with multiple authors. When the other bloggers left, I took ownership of the codebase and converted it into my personal publishing platform. That transition shaped the architecture:

- **Multi-tenant → single-tenant.** Routes and migrations still support multiple authors (`/authors/:id`, `FOUNDER_EMAIL` role assignment), but the site now serves one writer.
- **Blogs + technical writing.** Content spans blog posts and TDD (test-driven development) notes — the API serves both public browsing and protected author operations.
- **Production-grade rewrite.** Rather than patch the legacy code, I rebuilt the backend with explicit config validation, secure-by-default CORS, and a CI pipeline that treats documentation and container images as first-class concerns.

---

## What this solves

A blog API is CRUD until it isn't. The real work is the operational surface: secrets management, CORS policy, graceful degradation, configuration drift, and supply-chain visibility. This backend treats those as first-class concerns:

| Concern | Approach |
|---|---|
| **Configuration** | 12-factor environment variables, validated at startup. The service refuses to boot with a missing `JWT_SECRET` or `MONGO_URI` — no silent degradation in production. |
| **CORS** | Deny-by-default. `ALLOWED_ORIGINS` empty means no cross-origin access. The middleware is only registered when origins are configured, avoiding a known `gin-contrib/cors` panic on empty allow lists. |
| **Secrets** | Nothing hardcoded. CI writes `.env` at runtime from GitHub secrets; local dev uses `.env-example`. Secrets never enter version control. |
| **Startup safety** | Fail-fast config validation (`configs.LoadConfig`) before any route or database connection is established. |
| **Shutdown safety** | HTTP server honors `SIGINT`/`SIGTERM` with a 15-second grace period so in-flight requests complete. |
| **Supply chain** | Multi-stage Docker build (`golang:1.25-alpine` → `alpine:3.19`), non-root user, `CGO_ENABLED=0`, stripped binary. Trivy scans the built image in advisory mode on every push. |
| **Documentation drift** | CI regenerates the OpenAPI spec with `swag` and fails if it drifted — the spec stays honest to the code. |

---

## Senior engineering decisions

These are the calls I made, and why:

1. **Fail-fast config, not defensive defaults.**  
   `JWT_SECRET` and `MONGO_URI` are required at startup. A missing secret is a deployment error, not a runtime surprise. `log.Fatal` here is a feature: the container never starts in an insecure or misconfigured state.

2. **CORS deny-by-default, and only when needed.**  
   `gin-contrib/cors` panics when `AllowOrigins` is empty (`Validate(): "conflict settings: all origins disabled"`). Rather than swallow that or default to `*`, I only register the middleware when `ALLOWED_ORIGINS` is non-empty. Same-origin requests (e.g. `/health` from localhost) still work; cross-origin is denied by the browser. Secure by default, explicit by opt-in.

3. **Advisory security scanning, never a build blocker.**  
   Trivy runs in `exit-code: 0` with `ignore-unfixed` so vulnerability reports surface in CI without blocking merges on legacy base-image issues. Critical/High findings are still visible for triage.

4. **Documentation as a gate, not an afterthought.**  
   CI runs `swag init` and fails on drift. If you change a route handler and forget to regenerate `swagger/`, the pipeline catches it before the spec lies to consumers.

5. **Minimal production image.**  
   Multi-stage build compiles a statically-linked, stripped binary (`-ldflags="-s -w"`, `CGO_ENABLED=0`) and copies it into `alpine:3.19` as a non-root user. Smaller attack surface, smaller image, no build tools in runtime.

6. **TDD on handler logic.**  
   Handler tests live in `api/handler/` and are written test-first where behavior is well-understood (registration role-guarding, update authorization, like/unlike toggling). CI runs `go test -v ./...` on every push, so tests are a gate, not an aspiration.

---

## Trade-offs & known limitations

Honest about where this project is and isn't production-complete:

| Area | Status | Notes |
|---|---|---|
| **Observability** | Partial | Structured logging via `slog`; `/health` endpoint. No distributed tracing or Prometheus metrics yet. |
| **Rate limiting** | Not implemented | No per-IP or per-token rate limiting on public routes. On the roadmap before higher traffic. |
| **Vulnerability blocking** | Advisory only | Trivy reports Critical/High findings but does not fail the build (`exit-code: 0`). Findings require manual triage. |
| **Dependency updates** | Manual | `go mod tidy` runs in CI to catch drift, but there is no automated Dependabot-style bump schedule yet. |
| **Secrets rotation** | Manual | `JWT_SECRET` is required at startup; rotation requires redeploy with a new secret value. |
| **Database backups** | Not automated | MongoDB data persists in a Compose volume locally; production backup/restore procedure is not yet scripted. |

These are known, documented gaps — not hidden surprises. A production deployment would address observability and rate limiting before serving real traffic.

---

## Live site

- **Frontend:** https://alcodist-hub.vercel.app/
- **API:** Served by this backend
- **OpenAPI spec:** `https://alcodist-hub.vercel.app/openapi.json`
- **Scalar docs UI:** `https://alcodist-hub.vercel.app/docs`

The live site runs this exact backend code, containerized and deployed from `main`.

---

## Getting started

### Local development

```bash
git clone https://github.com/muthomi101/alcodist-hub-backend.git
cd alcodist-hub-backend
cp .env-example .env
# Edit .env: set MONGO_URI, JWT_SECRET (>=32 chars), PORT
go mod download
go run cmd/main.go
```

The server listens on `PORT` (default `8080`). OpenAPI spec at `http://localhost:8080/openapi.json`; Scalar docs UI at `http://localhost:8080/docs`.

For live reload during development:

```bash
air   # requires .air.toml (present) and the `air` binary
```

### Docker Compose (recommended local parity)

```bash
cp .env-example .env   # set JWT_SECRET, MONGO_URI, etc.
docker compose up --build
docker compose down
```

The Compose file builds from the root `Dockerfile`, loads `.env` via `env_file`, maps host `8080` → container `8080`, and runs the backend as a non-root user. MongoDB persists data in a named volume.

---

## Configuration

Copy `.env-example` to `.env` and set the values below. Real credentials never go in git (`.env` is gitignored).

| Variable | Purpose | Required | Default |
|---|---|---|---|
| `PORT` | HTTP server port | No | `8080` |
| `APP_ENV` | `development` \| `production` | No | `development` |
| `MONGO_URI` | MongoDB connection string | **Yes** | — |
| `MONGO_DB_NAME` | Database name | No | `razorblog` |
| `JWT_SECRET` | Sign/verify JWT tokens (≥32 chars) | **Yes** | — |
| `ALLOWED_ORIGINS` | Comma-separated CORS origins | No\* | (empty = deny all) |
| `FOUNDER_EMAIL` | Email assigned `founder` role in migration | No | — |
| `READ_TIMEOUT` | HTTP read timeout | No | `10s` |
| `WRITE_TIMEOUT` | HTTP write timeout | No | `10s` |
| `HEADER_TIMEOUT` | HTTP header read timeout | No | `10s` |
| `IDLE_TIMEOUT` | HTTP keep-alive idle timeout | No | `120s` |

\* Required in production. When unset, cross-origin requests are denied. Example: `ALLOWED_ORIGINS=https://your-frontend.vercel.app`.

Generate a strong JWT secret:

```bash
openssl rand -base64 48
```

---

## API routes

| Method | Route | Access | Purpose |
|---|---|---|---|
| `GET` | `/` | Public | Welcome |
| `GET` | `/health` | Public | Server + MongoDB health |
| `GET` | `/openapi.json` | Public | OpenAPI 2.0 spec |
| `GET` | `/docs` | Public | Scalar docs UI |
| `POST` | `/authors/register` | Public | Register author |
| `POST` | `/authors/login` | Public | Authenticate |
| `GET` | `/authors/public/:id` | Public | Public author profile |
| `GET` | `/authors/:id` | JWT | Get author |
| `PUT` | `/authors/:id` | JWT | Update author |
| `DELETE` | `/authors/:id` | JWT | Delete author |
| `GET` | `/blogs` | Public | List blogs |
| `GET` | `/blogs/author/:author_id` | Public | Blogs by author |
| `GET` | `/blogs/:id` | Public | Get blog |
| `POST` | `/blogs` | JWT | Create blog |
| `PUT` | `/blogs/:id` | JWT | Update blog |
| `DELETE` | `/blogs/:id` | JWT | Delete blog |
| `PATCH` | `/blogs/:id/like` | JWT | Like blog |
| `PATCH` | `/blogs/:id/unlike` | JWT | Unlike blog |
| `POST` | `/comments` | Public | Create comment |
| `GET` | `/comments/:blog_id` | Public | List comments |
| `POST` | `/comments/:id/like` | Public | Like comment |
| `POST` | `/shares` | Public | Record share |
| `GET` | `/shares/:blog_id` | Public | List shares |

Routes marked **JWT** require `Authorization: Bearer <token>`. `/health` retries the MongoDB ping before responding, so load balancers can rely on it for readiness checks.

---

## CI pipeline

`.github/workflows/ci.yml` runs on every push and pull request to `main`. Six jobs:

| Job | What it does |
|---|---|
| `lint` | `golangci-lint run ./...` |
| `build-and-test` | `go mod tidy` drift check → `go build` → `go vet` → `go test` |
| `docs-validation` | Regenerate OpenAPI spec with `swag`, fail on drift; validate spec structure |
| `docker-build` | Build the backend image with Buildx + GitHub Actions cache |
| `compose-integration` | `docker compose up -d --build`; verify `/health` (200), `/openapi.json` (200); tear down `if: always()` |
| `security-scan` | Trivy image scan (advisory: `exit-code: 0`, `ignore-unfixed`, `CRITICAL/HIGH`) |

**Automated dependency updates** — `.github/dependabot.yml` runs weekly (Mondays) and opens PRs for:

- **Go modules** — `gomod` ecosystem, keeps `go.mod` / `go.sum` current
- **Docker base image** — `docker` ecosystem, keeps `golang:1.25-alpine` / `alpine:3.19` patched

Dependabot PRs run through the same CI pipeline (lint, build, test, docs-validation, security-scan) before merging, so dependency bumps are validated before they land.

**Required GitHub secrets** (repo → Settings → Secrets and variables → Actions):

- `JWT_SECRET` — required for `compose-integration` (the backend won't boot without it).
- `MONGO_URI` — optional; defaults to `mongodb://mongodb:27017` for Compose networking.

Locally verified before every commit: `go build ./...` and `go vet ./...`.

---

## Database migrations

One-time migrations run via:

```bash
go run ./cmd/migrate
```

Backfills missing author roles (`guest`), assigns `founder` to `FOUNDER_EMAIL`, backfills missing blog types (`blog`), and backfills missing author bios. Idempotent and safe to re-run.

---

## Operating in production

Before serving real traffic, these should be in place:

- **Observability:** Add request tracing (OpenTelemetry) and Prometheus metrics; alert on `/health` failures and elevated error rates.
- **Rate limiting:** Per-IP or per-token middleware on public routes (`/blogs`, `/comments`, `/shares`).
- **Secrets rotation:** Rotate `JWT_SECRET` on a schedule; redeploy with the new value.
- **Database backups:** Scheduled `mongodump` to object storage; test restore procedure quarterly.
- **Dependency updates:** Automated security bumps for Go modules and the base image.
- **Vulnerability triage:** Review Trivy Critical/High findings in CI; fix or formally accept each one.

---

## Project structure

```text
.
├── .github/                 # CI pipeline and Dependabot config
│   ├── dependabot.yml       # Automated dependency updates (Go modules + Docker)
│   └── workflows/           # CI pipeline (ci.yml)
├── .air.toml              # Live-reload config (dev only)
├── .dockerignore
├── .env-example           # Copy to .env; never commit real .env
├── Dockerfile             # Multi-stage: build (1.25-alpine) → runtime (alpine, non-root)
├── docker-compose.yml     # Backend + MongoDB, env_file-driven
├── go.mod / go.sum
├── LICENSE
├── README.md
├── api/                   # Handlers, middleware, router, handler tests (TDD)
├── cmd/                   # main.go, migrate
├── configs/               # LoadConfig — fail-fast env validation
├── internal/              # database, models, repository
├── migrations/            # Migration scripts
├── scripts/               # Setup scripts (gitignored)
└── swagger/               # Generated OpenAPI 2.0 assets (drift-checked in CI)
```

---

## Production readiness checklist

- [x] Fail-fast config validation on startup
- [x] CORS deny-by-default
- [x] Required secrets never hardcoded
- [x] Non-root container user
- [x] Stripped, statically-linked binary
- [x] Graceful shutdown (15s)
- [x] Health endpoint with DB ping
- [x] HTTP timeouts configured
- [x] Structured logging (`slog`)
- [x] OpenAPI drift protection in CI
- [x] Container vulnerability scanning (advisory)
- [x] Migrations idempotent
- [x] `.env` gitignored
- [ ] Observability (tracing + metrics)
- [ ] Rate limiting on public routes
- [x] Automated dependency updates (Dependabot)
- [ ] Database backup/restore procedure
- [ ] Secrets rotation process

Checked items are implemented in this repo. Unchecked items are documented trade-offs to address before higher-traffic production use.

---

## License

MIT. See [LICENSE](LICENSE).

---

_Built and maintained as a demonstration of senior-level Go backend engineering: explicit over implicit, secure by default, and observable in production. Converted from a community blogging platform to a personal publishing site — blogs, TDD notes, and engineering writing live here._
