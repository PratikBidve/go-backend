# Go Backend API

Production-grade REST API built with Go, Gin, GORM, PostgreSQL, Redis, and JWT authentication following clean architecture principles.

## Architecture

```
cmd/server/          → Application entry point + graceful shutdown
internal/
  config/            → Environment-based configuration
  database/          → PostgreSQL (GORM) connection + pooling
  cache/             → Redis connection + pooling
  models/            → Domain models (GORM entities)
  repository/        → Data access interfaces + implementations
  service/           → Business logic (auth, JWT, token rotation)
  handler/           → HTTP handlers (Gin) + router setup
  middleware/         → Auth, rate limit, CORS, security, recovery, logging
  dto/               → Request/response data transfer objects
pkg/
  logger/            → Structured Zap logger factory
  utils/             → Password hashing, response helpers
migrations/          → golang-migrate SQL files
docker/              → Dockerfile + docker-compose.yml
```

## Features

- **Authentication**: Register, Login, Token Refresh (rotation), Logout
- **JWT**: Access tokens (15m) + Refresh tokens (7d), Redis-backed blacklist
- **Role-based authorization**: `user` / `admin` roles with middleware enforcement
- **Rate limiting**: Redis-backed per-IP rate limiter
- **Security**: bcrypt hashing, secure headers, CORS, panic recovery
- **Database**: PostgreSQL with UUID PKs, connection pooling, golang-migrate
- **Caching**: Redis with connection pooling
- **Logging**: Structured logging with Zap (JSON in production, console in dev)
- **Health checks**: `/health`, `/livez`, `/readyz` endpoints
- **Graceful shutdown**: Signal-driven with timeout context
- **Docker**: Multi-stage build, distroless runtime, docker-compose for local dev

## Prerequisites

- Go 1.25+
- PostgreSQL 16+
- Redis 7+
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI
- Docker & Docker Compose (optional)

## Quick Start

### With Docker (recommended)

```bash
# Start everything (PostgreSQL, Redis, migrations, app)
make docker-up

# View logs
make docker-logs

# Stop
make docker-down
```

### Local Development

1. **Copy environment file:**
   ```bash
   cp .env.example .env
   # Edit .env with your values
   ```

2. **Start PostgreSQL and Redis** (or use Docker):
   ```bash
   docker compose -f docker/docker-compose.yml up postgres redis -d
   ```

3. **Run migrations:**
   ```bash
   make migrate-up
   ```

4. **Run the server:**
   ```bash
   make run
   ```

## API Endpoints

### Public
| Method | Path                    | Description           |
|--------|-------------------------|-----------------------|
| GET    | `/health`               | Health check          |
| GET    | `/livez`                | Liveness probe        |
| GET    | `/readyz`               | Readiness probe       |
| POST   | `/api/v1/auth/register` | Register new user     |
| POST   | `/api/v1/auth/login`    | Login                 |
| POST   | `/api/v1/auth/refresh`  | Refresh tokens        |
| POST   | `/api/v1/auth/logout`   | Logout (invalidate)   |

### Protected (requires Bearer token)
| Method | Path                | Description       |
|--------|---------------------|-------------------|
| GET    | `/api/v1/auth/me`   | Current user info |

### Admin Only
| Method | Path                  | Description     |
|--------|-----------------------|-----------------|
| GET    | `/api/v1/admin/users` | List users      |

## Testing

```bash
# Run all tests
make test

# Run with coverage
make test-cover
```

## Makefile Commands

```bash
make help           # Show all commands
make run            # Run locally
make build          # Build binary
make test           # Run tests
make test-cover     # Tests with coverage report
make lint           # Run linter
make migrate-up     # Apply migrations
make migrate-down   # Rollback last migration
make docker-up      # Start with Docker Compose
make docker-down    # Stop Docker services
```

## Environment Variables

See [`.env.example`](.env.example) for all available configuration options.
