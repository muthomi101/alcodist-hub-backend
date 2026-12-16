# Alcodist Hub Backend

A Go backend for a personal blogging platform, built with [Gin](https://gin-gonic.com/) and MongoDB. The service provides author authentication, blog management, comments, and share tracking.

![Language](https://img.shields.io/badge/Language-Go_1.24+-00ADD8?style=flat-square&logo=go)
![Framework](https://img.shields.io/badge/Framework-Gin-000000?style=flat-square&logo=gin)
![Database](https://img.shields.io/badge/Database-MongoDB-47A248?style=flat-square&logo=mongodb)
![CI](https://img.shields.io/badge/CI-GitHub_Actions-2088FF?style=flat-square&logo=github-actions)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)

## Features

- Author registration, login, and JWT-protected author operations
- Public blog browsing and protected blog creation, updates, deletion, likes, and unlikes
- Comment creation, listing, and likes
- Blog share recording and listing
- MongoDB persistence
- Swagger UI and generated OpenAPI specifications
- Docker and Docker Compose support

## Technology

- Go 1.24.2 (module version)
- Gin 1.11
- MongoDB Go Driver
- JWT (`golang-jwt/jwt`)
- Swagger (`swaggo`)
- GitHub Actions

## Repository structure

```text
.
├── api/
│   ├── handler/       # HTTP handlers and handler tests
│   ├── middleware/    # Authentication middleware
│   └── router.go      # Route registration
├── cmd/
│   └── main.go        # Application entry point
├── configs/           # Environment configuration
├── internal/
│   ├── database/      # MongoDB connection
│   ├── models/        # Author, blog, comment, and share models
│   └── repository/    # Data access implementations and interfaces
├── migrations/        # Database migration scripts
├── swagger/           # Generated Swagger/OpenAPI assets
├── .github/workflows/ # CI workflow
├── .air.toml          # Air live-reload configuration
├── .env-example       # Environment variable example
├── Dockerfile
├── docker-compose.yml
└── go.mod
```

## Requirements

- Go 1.24 or newer
- MongoDB, either local or hosted (for example, MongoDB Atlas)
- Docker and Docker Compose (optional)
- [Air](https://github.com/air-verse/air) (optional, for live reload)

## Configuration

Copy the included example file and edit the values:

```bash
cp .env-example .env
```

The application reads these environment variables:

| Variable | Purpose | Required |
|---|---|---|
| `PORT` | HTTP server port; default `8080` | No |
| `MONGO_URI` | MongoDB connection URI | Yes |
| `MONGO_DB_NAME` | MongoDB database name; default `razorblog` | No |
| `JWT_SECRET` | Secret used to sign and verify JWT tokens | Yes |
| `ALLOWED_ORIGINS` | Comma-separated list of frontend origins allowed by CORS (production) | Yes* |
| `FOUNDER_EMAIL` | Email of the author to assign the `founder` role during migration | No |
| `READ_TIMEOUT` | HTTP read timeout; default `10s` | No |
| `WRITE_TIMEOUT` | HTTP write timeout; default `10s` | No |
| `HEADER_TIMEOUT` | HTTP header read timeout; default `10s` | No |
| `IDLE_TIMEOUT` | HTTP idle timeout; default `120s` | No |

\* `ALLOWED_ORIGINS` is required in production. When unset, cross-origin requests are denied by default. Set it to your frontend's production domain(s), for example:

```dotenv
ALLOWED_ORIGINS=https://your-frontend.vercel.app,https://app.example.com
```

For example:

```dotenv
JWT_SECRET=replace-with-a-long-random-secret-at-least-32-chars
MONGO_URI=mongodb://localhost:27017
PORT=8080
ALLOWED_ORIGINS=http://localhost:5173
```

The application connects to the `razorblog` MongoDB database. The sample values in `.env-example` are placeholders. Keep real credentials out of version control.

## Run locally

```bash
git clone https://github.com/muthomi101/alcodist-hub-backend.git
cd alcodist-hub-backend
cp .env-example .env
# Edit .env with your MongoDB URI, JWT secret, and port.
go mod download
go run cmd/main.go
```

For live reload, run:

```bash
air
```

The server registers Swagger UI at `http://localhost:8080/swagger/index.html` when `PORT=8080`.

## Run with Docker Compose

Configure `.env`, then run:

```bash
docker compose up --build
```

Compose builds the backend from the root `Dockerfile`, loads `.env`, maps host port `8080` to container port `8080`, and uses the `unless-stopped` restart policy. Stop it with:

```bash
docker compose down
```

## API routes

Routes marked **JWT** are registered behind the authentication middleware and expect a bearer token in the `Authorization` header.

| Method | Route | Access | Purpose |
|---|---|---|---|
| `GET` | `/` | Public | Welcome response |
| `GET` | `/health` | Public | Server and MongoDB health check |
| `POST` | `/authors/register` | Public | Register an author |
| `POST` | `/authors/login` | Public | Log in an author |
| `GET` | `/authors/public/:id` | Public | Get public author information |
| `GET` | `/authors/:id` | JWT | Get an author |
| `PUT` | `/authors/:id` | JWT | Update an author |
| `DELETE` | `/authors/:id` | JWT | Delete an author |
| `GET` | `/blogs` | Public | List blogs |
| `GET` | `/blogs/author/:author_id` | Public | List blogs by author |
| `GET` | `/blogs/:id` | Public | Get a blog |
| `POST` | `/blogs` | JWT | Create a blog |
| `PUT` | `/blogs/:id` | JWT | Update a blog |
| `DELETE` | `/blogs/:id` | JWT | Delete a blog |
| `PATCH` | `/blogs/:id/like` | JWT | Like a blog |
| `PATCH` | `/blogs/:id/unlike` | JWT | Unlike a blog |
| `POST` | `/comments` | Public | Create a comment |
| `GET` | `/comments/:blog_id` | Public | List comments for a blog |
| `POST` | `/comments/:id/like` | Public | Like a comment |
| `POST` | `/shares` | Public | Record a blog share |
| `GET` | `/shares/:blog_id` | Public | List shares for a blog |

The health endpoint returns server status and MongoDB status; it retries the database ping before responding.

## Tests and CI

Run the handler tests with:

```bash
go test -v ./api/handler/...
```

The GitHub Actions workflow in `.github/workflows/test.yml` runs on pushes and pull requests. It sets up Go 1.24, runs `go mod tidy`, then runs the handler tests.

## API documentation

Swagger UI is served by the application at:

```text
http://localhost:8080/swagger/index.html
```

Generated Swagger assets are in `swagger/`.

## CORS and security

The server no longer allows all origins by default. Cross-origin requests are
restricted to the origins listed in `ALLOWED_ORIGINS`. Configure this before
deploying to production; otherwise the frontend will be blocked from calling
the API.

`JWT_SECRET` is required at startup and the service refuses to start without
it, preventing accidental deployment with a weak or missing secret.

## Migrations

One-time data migrations run via:

```bash
go run ./cmd/migrate
```

This backfills missing author roles (`guest`), assigns the `founder` role to
the email in `FOUNDER_EMAIL`, backfills missing blog types (`blog`), and
backfills missing author bios.

## Graceful shutdown

The HTTP server honors `SIGINT`/`SIGTERM` and shuts down with a 15-second
grace period, allowing in-flight requests to complete before the process exits.


## License

This project is licensed under the MIT License. See [LICENSE](LICENSE) for the full text.
