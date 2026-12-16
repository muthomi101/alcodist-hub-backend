# Alcodist Hub Backend

[![CI Security Gatekeeper](https://github.com/muthomi101/alcodist-hub-backend/actions/workflows/test.yml/badge.svg)](https://github.com/muthomi101/alcodist-hub-backend/actions/workflows/test.yml)
[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![Framework](https://img.shields.io/badge/Framework-Gin-000000?style=flat-square&logo=gin)](https://gin-gonic.com/)
[![Database](https://img.shields.io/badge/Database-MongoDB-47A248?style=flat-square&logo=mongodb)](https://www.mongodb.com/)
[![Documentation](https://img.shields.io/badge/Docs-Scalar_UI-007ACC?style=flat-square)](https://scalar.com)
[![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)](LICENSE)

Production-grade, hardened Go backend service powering the **Alcodist Hub** ecosystem. Built with strict type safety, zero-trust input sanitization against NoSQL injection, structured logging, RBAC authorization, and zero-downtime containerized architecture.

---

## Architecture & Production Hardening

- **Zero-Trust NoSQL Defense:** Recursive BSON sanitization in repository updates (`author_repository.go`, `blog-repository.go`) strips malicious MongoDB query operators (`$` or `.`) at system boundaries.
- **Strict RBAC & Document Typing:** Canonical normalization of blog document types (`blog.NormalizeType()`) with role-based write guards preventing unauthorized elevation by guests.
- **Modern Interactive Documentation:** Replaced legacy Swagger UI with **Scalar UI** (`/docs`) backed by machine-readable OpenAPI 2.0 specs (`/openapi.json`).
- **Resilient Lifecycle Management:** Explicit context timeouts, proper connection pool teardowns, and structured database migrations.
- **Secure Containerization:** Non-root distroless-ready multi-stage `Dockerfile` (`golang:1.25-alpine`) with healthcheck probes and isolated docker-compose orchestration.

---

## Tech Stack

- **Language:** Go 1.25+
- **HTTP Engine:** Gin v1.11 (Production Mode enabled by default)
- **Database:** MongoDB (Official Go Driver + Connection Pooling)
- **Authentication:** JWT (`golang-jwt/jwt/v5`) with Bearer token authentication
- **Documentation:** Scalar (`/docs`) & OpenAPI 3.0/2.0 (`/openapi.json`)
- **CI/CD:** GitHub Actions (Linter, go.mod consistency, test suites, doc drift validation)

---

## Repository Structure

```text
.
├── api/
│   ├── handler/       # Typed HTTP handlers & request bindings
│   ├── middleware/    # JWT authentication & authorization middleware
│   └── router.go      # Centralized route registration & CORS
├── cmd/
│   ├── main.go        # Application entrypoint & graceful shutdown
│   └── migrate/       # Idempotent DB migration runner
├── configs/           # Strict environment configuration loader
├── internal/
│   ├── database/      # MongoDB connection manager & ping probes
│   ├── models/        # Domain entities (Author, Blog, Comment, Share)
│   └── repository/    # Data access layer with NoSQL sanitization
├── swagger/           # Typed OpenAPI specs & generated docs
├── Dockerfile         # Multi-stage production container build
├── docker-compose.yml # Local development stack (Backend + MongoDB)
└── go.mod
```

---

## Environment Configuration

Copy `.env-example` to `.env` and configure your deployment parameters:

```bash
cp .env-example .env
```

| Variable | Description | Required | Default |
|---|---|---|---|
| `PORT` | HTTP server port | No | `8080` |
| `MONGO_URI` | MongoDB connection URI | Yes | `mongodb://localhost:27017` |
| `MONGO_DB_NAME` | Target database name | No | `razorblog` |
| `JWT_SECRET` | Cryptographic secret for JWT signing | Yes | — |
| `ALLOWED_ORIGINS` | Comma-separated CORS allowed origins | Yes (Prod) | `""` (Deny all) |
| `APP_ENV` | Environment mode (`development` / `production`) | No | `development` |
| `FOUNDER_EMAIL` | Email assigned founder role during migration | No | — |

---

## Getting Started

### 1. Local Development
```bash
# Install dependencies
go mod download

# Run migrations (optional)
go run ./cmd/migrate

# Start application
go run cmd/main.go
```

### 2. Docker Compose
```bash
docker compose up --build -d
```
This boots MongoDB with a health check probe and starts the backend API on port `8080`.

---

## API Endpoints & Documentation

Once the server is running, explore the interactive documentation:
- **Scalar UI:** `http://localhost:8080/docs`
- **OpenAPI JSON Spec:** `http://localhost:8080/openapi.json`
- **Health Check:** `http://localhost:8080/health`

### Key Routes

| Method | Endpoint | Access | Description |
|---|---|---|---|
| `GET` | `/health` | Public | System and MongoDB health probe |
| `POST` | `/authors/register` | Public | Register new author account |
| `POST` | `/authors/login` | Public | Authenticate and obtain JWT token |
| `GET` | `/blogs` | Public | List published blogs |
| `POST` | `/blogs` | Bearer JWT | Create blog post |
| `PUT` | `/blogs/:id` | Bearer JWT | Update blog post (RBAC protected) |
| `DELETE` | `/blogs/:id` | Bearer JWT | Delete blog post |
| `PATCH` | `/blogs/:id/like` | Bearer JWT | Like blog post |

---

## Testing & Quality Assurance

Run the test suite locally:
```bash
go test -v ./...
```
The GitHub Actions CI pipeline enforces static analysis (`golangci-lint`), dependency tidiness (`go mod tidy`), unit tests, and OpenAPI spec drift prevention (`swag init`).

---

## License

MIT License — see [LICENSE](LICENSE) for details.
