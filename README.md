# 🚀 Go REST API Boilerplate

<div align="center">

![Go Version](https://img.shields.io/badge/Go-1.22-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![CI](https://img.shields.io/github/actions/workflow/status/afidyoga/go-restapi-boilerplate/ci.yml?style=for-the-badge&label=CI)
![Coverage](https://img.shields.io/codecov/c/github/afidyoga/go-restapi-boilerplate?style=for-the-badge)

**Production-ready REST API built with Go — Clean Architecture · JWT Auth · PostgreSQL · Redis · Docker · Swagger**

[Features](#-features) · [Architecture](#-architecture) · [Quick Start](#-quick-start) · [API Docs](#-api-documentation) · [Testing](#-testing) · [Deployment](#-deployment)

</div>

---

## ✨ Features

| Category | What's included |
|---|---|
| **Framework** | [Gin](https://github.com/gin-gonic/gin) — high-performance HTTP router |
| **Architecture** | Clean Architecture (Domain → Service → Repository → Handler) |
| **Authentication** | JWT access + refresh tokens with Redis blacklist |
| **Authorization** | Role-based access control (`admin` / `user`) |
| **Database** | PostgreSQL 16 via [sqlx](https://github.com/jmoiron/sqlx) + [pgx](https://github.com/jackc/pgx) driver |
| **Migrations** | [golang-migrate](https://github.com/golang-migrate/migrate) — versioned SQL migrations |
| **Cache** | Redis 7 via [go-redis](https://github.com/redis/go-redis) |
| **Validation** | [go-playground/validator](https://github.com/go-playground/validator) with human-readable messages |
| **Logging** | Structured JSON logs via [zerolog](https://github.com/rs/zerolog) |
| **Config** | 12-factor app config via [viper](https://github.com/spf13/viper) + `.env` |
| **API Docs** | Auto-generated Swagger UI via [swaggo](https://github.com/swaggo/swag) |
| **Testing** | Unit + Integration tests with [testify](https://github.com/stretchr/testify) & mocks |
| **Containerisation** | Multi-stage `Dockerfile` + `docker-compose` (app + postgres + redis + adminer) |
| **CI/CD** | GitHub Actions — lint → test → build → push → security scan |
| **Hot reload** | [Air](https://github.com/air-verse/air) for instant feedback during development |
| **Code quality** | `golangci-lint` with 20+ linters pre-configured |

---

## 🏗 Architecture

This project follows **Clean Architecture** principles. Dependencies always point inward — the domain layer has zero external dependencies.

```
┌─────────────────────────────────────────────────────────┐
│                    HTTP Layer (Gin)                      │
│         handler/http/v1  ·  middleware                  │
└────────────────────────┬────────────────────────────────┘
                         │  calls
┌────────────────────────▼────────────────────────────────┐
│                  Service Layer                          │
│    auth_service · user_service · product_service        │
│         Business rules live here                        │
└────────────────────────┬────────────────────────────────┘
                         │  depends on interfaces
┌────────────────────────▼────────────────────────────────┐
│               Repository Layer (PostgreSQL)             │
│    user_repository · product_repository                 │
│         Concrete DB implementations                     │
└────────────────────────┬────────────────────────────────┘
                         │
┌────────────────────────▼────────────────────────────────┐
│                    Domain Layer                         │
│    entities · repository interfaces · error types       │
│         Zero external dependencies                      │
└─────────────────────────────────────────────────────────┘
```

### Directory layout

```
go-restapi-boilerplate/
├── cmd/
│   └── api/
│       └── main.go              # Entrypoint — wires everything together
├── internal/
│   ├── config/                  # Viper config loader
│   ├── domain/
│   │   ├── entities.go          # User, Product, TokenPair, PaginatedResult
│   │   └── repository.go        # Repository interfaces (contracts)
│   ├── handler/http/v1/
│   │   ├── router.go            # Route registration
│   │   ├── auth_handler.go      # POST /auth/register|login|refresh|logout
│   │   ├── user_handler.go      # CRUD /users
│   │   └── product_handler.go   # CRUD /products
│   ├── middleware/
│   │   ├── auth.go              # JWT validation + role guard
│   │   └── middleware.go        # Logger, CORS, Recovery, RequestID
│   ├── repository/postgres/
│   │   ├── user_repository.go
│   │   └── product_repository.go
│   └── service/
│       ├── auth_service.go      # Register, Login, Refresh, Logout
│       ├── user_service.go
│       ├── product_service.go
│       └── services.go          # DI container
├── pkg/
│   ├── database/                # Postgres + Redis connection factories
│   ├── logger/                  # zerolog wrapper
│   ├── response/                # Standardised JSON envelope
│   └── validator/               # Human-readable validation errors
├── migrations/                  # SQL migration files (golang-migrate)
├── tests/
│   ├── unit/                    # Pure unit tests (no DB)
│   └── integration/             # Handler-level tests with httptest
├── docs/                        # Auto-generated Swagger (swag init)
├── .github/workflows/ci.yml     # GitHub Actions pipeline
├── Dockerfile                   # Multi-stage production build
├── docker-compose.yml           # Full local stack
├── Makefile                     # Developer shortcuts
└── .env.example                 # Config template
```

---

## ⚡ Quick Start

### Prerequisites

| Tool | Version |
|---|---|
| Go | ≥ 1.22 |
| Docker & Docker Compose | ≥ 24 |
| make | any |

### 1 — Clone & configure

```bash
git clone https://github.com/afidyoga/go-restapi-boilerplate.git
cd go-restapi-boilerplate

cp .env.example .env
# Edit .env — at minimum change JWT_ACCESS_SECRET and JWT_REFRESH_SECRET
```

### 2 — Start the full stack with Docker

```bash
make docker-up
```

This spins up:

| Service | URL |
|---|---|
| API | http://localhost:8080 |
| Swagger UI | http://localhost:8080/swagger/index.html |
| Adminer (DB) | http://localhost:8081 |
| PostgreSQL | localhost:5432 |
| Redis | localhost:6379 |

### 3 — OR run locally (without Docker)

```bash
# Start only infra
docker-compose up -d postgres redis

# Install dependencies
go mod download

# Hot-reload development
make dev        # requires: go install github.com/air-verse/air@latest

# OR build and run once
make run
```

---

## 📡 API Documentation

Interactive Swagger UI is available at **http://localhost:8080/swagger/index.html** when the server is running.

### Endpoints at a glance

#### Auth

| Method | Path | Auth | Description |
|---|---|---|---|
| `POST` | `/api/v1/auth/register` | ❌ | Create account |
| `POST` | `/api/v1/auth/login` | ❌ | Get token pair |
| `POST` | `/api/v1/auth/refresh` | ❌ | Refresh tokens |
| `POST` | `/api/v1/auth/logout` | ✅ | Invalidate tokens |
| `GET`  | `/api/v1/auth/me` | ✅ | Current user info |

#### Users

| Method | Path | Role | Description |
|---|---|---|---|
| `GET`    | `/api/v1/users` | admin | Paginated user list |
| `GET`    | `/api/v1/users/:id` | any | Get user by ID |
| `PATCH`  | `/api/v1/users/:id` | self/admin | Update profile |
| `DELETE` | `/api/v1/users/:id` | admin | Soft-delete user |

#### Products

| Method | Path | Auth | Description |
|---|---|---|---|
| `GET`    | `/api/v1/products` | ❌ | Paginated product list |
| `GET`    | `/api/v1/products/:id` | ❌ | Get product |
| `POST`   | `/api/v1/products` | ✅ | Create product |
| `PATCH`  | `/api/v1/products/:id` | owner | Update product |
| `DELETE` | `/api/v1/products/:id` | owner/admin | Delete product |

### Example: Register + Login flow

```bash
# 1. Register
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice","email":"alice@example.com","password":"Secret@123"}'

# 2. Login — get tokens
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"alice@example.com","password":"Secret@123"}'

# Response:
# {
#   "success": true,
#   "data": {
#     "access_token": "eyJ...",
#     "refresh_token": "eyJ..."
#   }
# }

# 3. Use access token
curl http://localhost:8080/api/v1/auth/me \
  -H 'Authorization: Bearer eyJ...'
```

### Standard response envelope

All endpoints return the same JSON shape:

```json
// Success
{
  "success": true,
  "data": { ... }
}

// Error
{
  "success": false,
  "message": "resource not found"
}

// Validation error (422)
{
  "success": false,
  "message": "validation failed",
  "errors": [
    { "field": "email", "message": "email must be a valid email address" }
  ]
}
```

---

## 🧪 Testing

```bash
# Run all tests
make test

# Unit tests only (fast, no DB required)
make test-unit

# Integration tests
make test-integration

# Coverage report (opens coverage.html)
make test-cover
```

The test suite uses **table-driven tests**, **interface mocks** (via `testify/mock`), and `httptest.ResponseRecorder` for handler tests — no real database needed for unit tests.

---

## 🗄 Database Migrations

```bash
# Apply all pending migrations
make migrate-up

# Roll back the last migration
make migrate-down

# Create a new migration pair
make migrate-create NAME=add_orders_table
# → creates migrations/000003_add_orders_table.up.sql
# → creates migrations/000003_add_orders_table.down.sql
```

Migrations run **automatically on startup** — no manual step needed in Docker.

---

## 🚢 Deployment

### Docker (production)

```bash
# Build image
make docker-build

# Run with production env
docker run -d \
  --name go_api \
  -p 8080:8080 \
  --env-file .env \
  go-restapi-boilerplate:latest
```

The image uses `scratch` as base — binary size is typically **< 15 MB**.

### Environment variables (required for production)

| Variable | Description |
|---|---|
| `POSTGRES_*` | PostgreSQL connection details |
| `REDIS_*` | Redis connection details |
| `JWT_ACCESS_SECRET` | ≥ 32 random chars — **keep secret** |
| `JWT_REFRESH_SECRET` | ≥ 32 random chars — **keep secret** |
| `APP_ENV` | Set to `production` |
| `LOG_FORMAT` | Set to `json` in production |

---

## 🛠 Developer Commands

```bash
make help           # Show all available commands
make build          # Compile binary to bin/
make dev            # Hot-reload with Air
make test           # Run all tests
make test-cover     # Tests + HTML coverage report
make swagger        # Regenerate Swagger docs
make lint           # Run golangci-lint
make fmt            # Format code
make tidy           # go mod tidy
make mock           # Regenerate interface mocks
make docker-up      # Start full Docker stack
make docker-down    # Stop Docker stack
make migrate-up     # Apply migrations
make migrate-down   # Roll back last migration
```

---

## 🔐 Security Highlights

- Passwords hashed with **bcrypt** (cost 10)
- JWT tokens use **HS256** with separate access/refresh secrets
- Refresh token **blacklist** in Redis on logout
- Soft-deletes — no data is permanently destroyed via the API
- SQL queries use **parameterized statements** (no string concatenation)
- Column names in ORDER BY are **whitelisted** to prevent injection
- `scratch`-based Docker image — minimal attack surface
- Trivy security scan runs automatically in CI on every push

---

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feat/awesome-feature`)
3. Commit your changes (`git commit -m 'feat: add awesome feature'`)
4. Push to the branch (`git push origin feat/awesome-feature`)
5. Open a Pull Request

Please ensure `make ci` passes before submitting a PR.

---

## 📄 License

This project is licensed under the [MIT License](LICENSE).

---

<div align="center">
Made with ❤️ and Go · <a href="https://github.com/afidyoga">@afidyoga</a>
</div>
