# Shrinkr - URL Shortener Microservice

A production-style URL shortener built with Go, demonstrating clean architecture, JWT authentication, Redis caching, and comprehensive testing.

## Architecture

```mermaid
graph TB
    Client[Client] -->|HTTP| Router[Chi Router]
    Router --> MW[Middleware Layer]
    MW -->|Auth/RateLimit/CORS/Log| Handlers[Handlers]
    Handlers --> Services[Service Layer]
    Services --> URLRepo[URL Repository]
    Services --> UserRepo[User Repository]
    Services --> Cache[Cache Repository]
    URLRepo --> PG[(PostgreSQL)]
    UserRepo --> PG
    Cache --> RD[(Redis)]

    subgraph Clean Architecture
        Handlers
        Services
        URLRepo
        UserRepo
        Cache
    end
```

### Layers

- **Handler** - HTTP request/response handling, input validation, error mapping
- **Service** - Business logic, short code generation, cache-aside pattern
- **Repository** - Data access via interfaces (PostgreSQL + Redis implementations)

## Architecture Decisions

| Decision | Choice | Why |
|----------|--------|-----|
| Router | Chi | Built on `net/http`, zero framework lock-in, idiomatic Go |
| Database driver | pgx/v5 | Fastest pure-Go PostgreSQL driver, native types |
| Caching | Redis with cache-aside | Read-heavy workload benefits from cache-aside; invalidation on write is simple |
| Auth | JWT (HS256) | Stateless, no session storage needed, standard approach |
| Logging | `log/slog` | Go 1.21+ stdlib structured logging, no external dependency |
| DI | Manual constructor injection | Explicit, readable, no magic. ~50 lines in main.go |
| Project layout | `internal/` | Go compiler enforces visibility, prevents API surface leakage |
| Testing | testify + table-driven | Idiomatic Go test patterns, mocked repository interfaces |
| Short code | Crypto-random base62 | Secure, collision-resistant, URL-safe characters |

## Getting Started

### Prerequisites
- Go 1.22+
- Docker & Docker Compose

### Quick Start (Docker)

```bash
docker compose up -d
# API available at http://localhost:8080
# Health check: curl http://localhost:8080/health
```

### Local Development

```bash
cp .env.example .env
docker compose up -d postgres redis   # Start dependencies only
make run                               # Start API with hot-reload
```

## API Endpoints

### Public

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check (DB + Redis status) |
| `GET` | `/{shortCode}` | 301 redirect to original URL |
| `POST` | `/api/v1/auth/register` | Register a new user |
| `POST` | `/api/v1/auth/login` | Login, receive JWT |

### Protected (Bearer token required)

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/v1/urls` | Create a shortened URL |
| `GET` | `/api/v1/urls` | List your URLs (paginated) |
| `GET` | `/api/v1/urls/{id}` | Get URL details |
| `PUT` | `/api/v1/urls/{id}` | Update URL |
| `DELETE` | `/api/v1/urls/{id}` | Delete URL |
| `GET` | `/api/v1/urls/{id}/stats` | Click analytics |

### Example Usage

```bash
# Register
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com", "password": "secret123"}'

# Login
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com", "password": "secret123"}' | jq -r '.data.access_token')

# Create short URL
curl -X POST http://localhost:8080/api/v1/urls \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"original_url": "https://github.com"}'

# Redirect
curl -L http://localhost:8080/{shortCode}
```

## Testing

```bash
make test            # Unit tests
make test-coverage   # Unit tests with coverage report
make lint            # Run golangci-lint
```

## Project Structure

```
shrinkr/
├── cmd/api/main.go              # Entrypoint, DI wiring, graceful shutdown
├── internal/
│   ├── config/                  # Environment-based configuration
│   ├── domain/                  # Entities (URL, User) + sentinel errors
│   ├── handler/                 # HTTP handlers
│   │   ├── middleware/          # Auth, rate limiting, CORS, logging
│   │   └── response/           # Standardized JSON responses
│   ├── service/                 # Business logic + unit tests
│   ├── repository/
│   │   ├── interfaces.go       # Repository contracts
│   │   ├── postgres/           # PostgreSQL implementations + migrations
│   │   └── redis/              # Redis cache implementation
│   └── router/                 # Chi route definitions
├── Dockerfile                   # Multi-stage production build (~15MB)
├── docker-compose.yml           # API + PostgreSQL + Redis
├── Makefile                     # Common commands
└── .github/workflows/ci.yml    # Lint → Test → Docker build
```

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `:8080` | Server port |
| `DATABASE_URL` | `postgres://...` | PostgreSQL connection string |
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `JWT_SECRET` | `dev-secret-...` | JWT signing secret |
| `JWT_EXPIRATION` | `15m` | Token expiration duration |
| `RATE_LIMIT_PER_MIN` | `100` | Requests per minute per IP |

## License

MIT
