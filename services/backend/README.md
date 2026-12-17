# Parkly Backend
REST API backend for the Parkly parking marketplace. Owners can list and manage parking spots; drivers can explore, book, and pay for them.

**Stack:** Go 1.25 · Echo v4 · PostgreSQL 17 + PostGIS · Redis 7 · Cloudflare R2 (S3-compatible) · Stripe · JWT + Google OAuth2 · WebSocket

---

## Requirements

| Dependency | Version | Notes |
|---|---|---|
| Go | ≥ 1.25 | |
| Docker + Docker Compose | any recent | for local infra |
| [Task](https://taskfile.dev/docs/installation) | v3 | task runner (`brew install go-task`) |
| PostgreSQL | 17 + PostGIS 3.5 | geospatial queries |
| Redis | 7 | caching, session storage |
| `golang-migrate` CLI | latest | manual migration commands |
| Stripe account | — | payments (optional for local dev) |
| Google OAuth2 credentials | — | OAuth login (optional) |

Install `golang-migrate`:
```bash
brew install golang-migrate   # macOS
# or: go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

---

## Quick Start

### 1. Clone and configure

```bash
cp configs/config.example.yaml configs/config.yaml
cp .env.example .env        # see Environment Variables section
```

### 2. Start everything

```bash
task docker-up
```

Starts PostgreSQL (port 5432), Redis (port 6379), and the application (port 8080) via Docker Compose. Migrations run automatically on startup.

The API is available at `http://localhost:8080`. Health check: `GET /health`.

---

## Environment Variables

Required variables (put in `.env` at the project root):

```env
# PostgreSQL
POSTGRES_PASSWORD=your_secure_password

# Redis
REDIS_PASSWORD=your_redis_password

# JWT
SIGNING_KEY=a-secret-key-of-at-least-32-characters

# Admin account (seeded on first run)
ADMIN_EMAIL=admin@example.com
ADMIN_PASSWORD=your_admin_password
ADMIN_DEVICE_ID=some-device-id

# Google OAuth2 (optional)
GOOGLE_CLIENT_ID=...
GOOGLE_CLIENT_SECRET=...

# Stripe (optional)
STRIPE_SECRET_KEY=sk_test_...
STRIPE_WEBHOOK_SECRET=whsec_...

# Cloudflare R2 / AWS S3 (required: avatars and parking photos are stored there)
S3_ACCESS_KEY_ID=...
S3_SECRET_ACCESS_KEY=...
```

All config fields can also be overridden via environment variables — see `configs/config.example.yaml` for the full list and their `env:` tags.

---

## Configuration File

Copy `configs/config.example.yaml` to `configs/config.yaml` and adjust as needed.

Key sections:

```yaml
db:
  host: localhost
  port: 5432
  database: parkly
  username: parkly
  min-conns: 2
  max-conns: 10
  mig-path: ./db/migrations

redis:
  host: localhost
  port: 6379

s3:
  endpoint: <cloudflare-r2-endpoint>
  bucket_name: parkly-bucket

http_server:
  host: 0.0.0.0
  port: "8080"
  rw_timeout: 15s
  idle_timeout: 60s

swagger:
  enabled: false      # set true to expose /api/swagger

access_token_duration: 15m
refresh_token_duration: 168h
```

---

## Task Commands

Tasks are defined in `Taskfile.yml`. Run them from this directory, or from `services/` with a `backend:` prefix (`task backend:test`). `task` on its own lists everything.

### Development

| Command | Description |
|---|---|
| `task run-web` | Build binary and start the HTTP server |
| `task build-web` | Compile binary to `./out/parkly-web` |
| `task docker-up` | Start PostgreSQL + Redis containers |
| `task docker-down` | Stop and remove containers |

### Database

| Command | Description |
|---|---|
| `task migrate-up` | Apply all pending migrations |
| `task migrate-down` | Roll back all migrations (`task migrate-down -- 1` rolls back one) |

Target database is determined by `DB_URL`, built from `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_HOST` and `POSTGRES_DB`. Set them in the environment or override at invocation:
```bash
task migrate-up POSTGRES_PASSWORD=secret POSTGRES_HOST=localhost
```

### Code Quality

| Command | Description |
|---|---|
| `task fmt` | Run `go fmt ./...` |
| `task vet` | Run `go vet ./...` |
| `task lint` | Run `golangci-lint` (downloads if absent) |
| `task check-quality` | Run lint + fmt + vet together |

### Testing

| Command | Description |
|---|---|
| `task test` | Run all tests with the race detector; emit `coverage.out`. Extra flags go after `--`: `task test -- -run TestBooking` |
| `task coverage` | Run tests and open the HTML coverage report |

### API Documentation

| Command | Description |
|---|---|
| `task swagger` | (Re)generate OpenAPI artifacts into `docs/swagger/` |
| `task swagger-check` | Verify generated artifacts are up to date (CI) |
| `task swagger-download` | Download live OpenAPI JSON from `http://localhost:8080/api/openapi.json` |
| `task swagger-markdown` | Export endpoint docs to `docs/export/api.md` |
| `task swagger-docx` | Export endpoint docs to `docs/export/api.docx` (requires `pandoc`) |

### Utilities

| Command | Description |
|---|---|
| `task vendor` | Sync `vendor/` directory |
| `task clean` | Remove binaries, coverage files |
| `task --list` | List all tasks with descriptions |

---

## Project Structure

```
backend/
├── cmd/
│   ├── parkly-web/           # HTTP server entrypoint (main.go)
│   └── parkly-cli/           # CLI entrypoint
├── configs/
│   └── config.example.yaml   # Config template
├── db/
│   └── migrations/           # SQL migration files (golang-migrate format)
├── docs/
│   └── swagger/              # Generated OpenAPI 3.1 spec + Go bindings
├── internal/
│   ├── app/                  # Application wiring: DI container + lifecycle
│   ├── application/          # Service layer (business logic + use cases)
│   │   ├── dto/              # Application-level data transfer objects
│   │   └── errs/             # Sentinel errors and error mapper
│   ├── config/               # Config loading (YAML + env merge + validation)
│   ├── domain/
│   │   ├── aggregate/        # Domain aggregates (Parking, User, Booking, …)
│   │   ├── entity/           # Value objects and sub-entities
│   │   └── repository/       # Repository interfaces (domain layer only)
│   ├── infrastructure/
│   │   └── repository/
│   │       ├── postgres/     # PostgreSQL repository implementations
│   │       └── redis/        # Redis cache implementations
│   └── transport/
│       └── http-server/
│           ├── dto/
│           │   ├── request/  # Validated request structs (param/query/json/form tags)
│           │   └── response/ # Response structs
│           ├── handler/      # Echo handlers (one file per domain)
│           ├── middleware/   # JWT auth, request ID, role checks
│           ├── ws/           # WebSocket server (chat)
│           └── routes.go     # Route registration
└── pkg/
    ├── cache/redis/          # Redis client wrapper
    ├── closer/               # Graceful shutdown helper
    ├── hasher/               # bcrypt password hashing
    ├── logger/               # Zap logger setup
    ├── oauth/                # Google OAuth2 client
    ├── payment/stripe/       # Stripe client
    ├── storage/
    │   ├── object/           # Object storage (S3)
    │   └── postgres/         # pgx connection pool + query builder
    └── validation/           # go-playground/validator adapter
```

---

## API Reference

All routes are prefixed with `/api`. Responses follow a consistent envelope:

```json
{ "message": "...", "attachment": { "..." } }
// errors:
{ "error": "...", "message": "..." }
```

Authentication uses **HTTPOnly cookies** (`access_token`, `refresh_token`). Include credentials on every request.

### Auth — `/api/auth`

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/auth/register` | — | Register a new user |
| POST | `/auth/login` | — | Login with email + password |
| POST | `/auth/refresh` | — | Refresh access token |
| POST | `/auth/logout` | — | Logout |

### OAuth — `/api/oauth`

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/oauth/google` | — | Login or register via Google ID token |

### Users — `/api/users`

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/users/:id` | JWT | Get user profile |
| PATCH | `/users/:id/name` | JWT | Update display name |
| PATCH | `/users/:id/avatar` | JWT | Upload avatar (multipart) |
| POST | `/users/:id/avatar/upload-url` | JWT | Get pre-signed S3 upload URL |
| POST | `/users/:id/avatar/confirm` | JWT | Confirm S3 upload |
| GET | `/users/:id/avatar/url` | JWT | Get avatar download URL |
| GET | `/users/:id/avatar/file` | JWT | Stream avatar file |
| PATCH | `/users/:id/role` | JWT | Update user role |
| DELETE | `/users/:id` | JWT | Delete account |

### Parkings — `/api/parkings`

**Public:**

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/parkings` | — | Explore parkings (filterable by location, price, vehicle type, availability window) |
| GET | `/parkings/:id` | — | Get full parking details |

**Owner (JWT required):**

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/parkings` | JWT | Create parking listing |
| GET | `/parkings/owner` | JWT | List own parkings (minified) |
| GET | `/parkings/owner/full` | JWT | List own parkings (full details + stats) |
| GET | `/parkings/owner/:parking_id` | JWT | Get one owned parking |
| PATCH | `/parkings/owner/:parking_id/details` | JWT | Update title, description, type |
| PATCH | `/parkings/owner/:parking_id/location` | JWT | Update address + coordinates |
| PATCH | `/parkings/owner/:parking_id/pricing` | JWT | Update rates + minimum duration |
| PATCH | `/parkings/owner/:parking_id/rules` | JWT | Update access rules |
| DELETE | `/parkings/owner/:parking_id` | JWT | Soft-delete parking |

**Explore query parameters:**

| Param | Type | Description |
|---|---|---|
| `latitude` / `longitude` | float (required) | Centre point |
| `radius_m` | float | Search radius in metres |
| `query` | string | Free-text (title/address/description) |
| `vehicle_type` | `compact\|suv\|van` | Filter by max vehicle size |
| `spot_type` | `driveway\|garage\|street` | Filter by spot type |
| `price_min` / `price_max` | float | Hourly rate filter |
| `sort_by` | `price\|distance\|created_at` | Sort field |
| `desc` | bool | Descending order |
| `start_time` / `end_time` | RFC3339 | Availability window (both required) |
| `limit` / `offset` | uint | Pagination (default limit 50) |

### Parking Photos — `/api/parkings/:parking_id/photos`

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/photos` | JWT | Upload photo (multipart) |
| POST | `/photos/upload-url` | JWT | Pre-signed S3 upload URL |
| POST | `/photos/confirm` | JWT | Confirm S3 upload |
| PATCH | `/photos` | JWT | Update photo metadata |
| DELETE | `/photos` | JWT | Delete photo |
| PUT | `/photos/order` | JWT | Reorder photos |
| GET | `/parking-photos/:photo_id/url` | JWT | Get photo download URL |
| GET | `/parking-photos/:photo_id/file` | JWT | Stream photo file |

### Reviews — `/api/reviews`

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/reviews` | JWT | Create a review |
| GET | `/reviews/:id` | JWT | Get review by ID |
| GET | `/reviews/parking/:parking_id` | JWT | Get all reviews for a parking |
| DELETE | `/reviews/:id` | JWT | Delete review |

### Bookings — `/api/bookings`

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/bookings` | JWT | Create booking |
| GET | `/bookings/:id` | JWT | Get booking by ID |
| GET | `/bookings/user/:user_id` | JWT | Get bookings for a user |
| GET | `/bookings/parking/:parking_id` | JWT | Get bookings for a parking |
| DELETE | `/bookings/:id` | JWT | Delete booking |
| PATCH | `/bookings/:id/cancel` | JWT | Cancel booking |
| PATCH | `/bookings/:id/status` | JWT | Change booking status |

### Payments — `/api/payments`

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/payments` | JWT | Create payment intent (Stripe) |
| GET | `/payments/:id` | JWT | Get payment details |
| POST | `/webhooks/stripe` | — | Stripe webhook receiver |

### Chat — `/api/chat`

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/chat/inbox` | JWT | Get all conversations |
| POST | `/chat/conversations` | JWT | Create conversation |
| GET | `/chat/conversations/:conversation_id` | JWT | Get conversation + messages |
| POST | `/chat/conversations/:conversation_id/messages` | JWT | Send message |
| DELETE | `/chat/conversations/:conversation_id` | JWT | Delete conversation for all |
| DELETE | `/chat/conversations/:conversation_id/me` | JWT | Delete conversation for me |
| DELETE | `/chat/messages/:message_id` | JWT | Delete message |
| GET | `/api/ws` | JWT (query token) | WebSocket connection |

### Admin — `/api/admin`

Requires `admin` role.

| Method | Path | Description |
|---|---|---|
| GET | `/admin/users` | List all users |
| DELETE | `/admin/users/:id` | Delete any user |
| DELETE | `/admin/parkings/:id` | Delete any parking |
| GET | `/admin/bookings` | List all bookings |

### Health

| Method | Path | Description |
|---|---|---|
| GET | `/health` | Liveness probe |
| GET | `/ready` | Readiness probe (checks DB + Redis) |

### Swagger UI

Set `swagger.enabled: true` in config (or `SWAGGER_ENABLED=true`). Then open:

```
http://localhost:8080/api/swagger/index.html
```

---

## Docker Deployment

Build and run everything with Docker Compose (requires a populated `.env`):

```bash
task docker-up
task migrate-up
```

The `app` service image is built from `Dockerfile` using a two-stage build (builder → alpine). It runs as a non-root user on port 8080.

---

## Architecture Overview

The codebase follows **clean / layered architecture**:

```
transport  (HTTP handlers, request/response DTOs, middleware)
    ↓
application  (services, use cases, application DTOs)
    ↓
domain  (aggregates, entities, repository interfaces — no external deps)
    ↑
infrastructure  (PostgreSQL + Redis implementations of domain interfaces)
```

Import rule: each layer may only import the layer directly below it. Handlers never touch repositories; repositories never import application logic.
