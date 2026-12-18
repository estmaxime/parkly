# CLAUDE.md

The legacy monolith. It is still the backend the app uses, and its code is being moved out into the other services: each new service's `CLAUDE.md` names the monolith files it takes over. Shared Go conventions are in `../CLAUDE.md`. `README.md` has the full endpoint list.

## Commands

```bash
cp .env.example .env && cp configs/config.example.yaml configs/config.yaml
task docker-up                      # Postgres 17 + PostGIS, Redis 7 and the app on :8080
docker compose --profile seed up    # optional: load db/seeds/* into the running stack
task run-web                        # build ./out/parkly-web and run it with -config=./configs/config.yaml
task test                           # go test -race -shuffle=on -count=1 with coverage
go test -race -run 'TestBooking_CreateBooking' ./internal/application/   # run one test or group
task lint                           # golangci-lint v2.11.4, using ../.golangci.yml
task swagger                        # regenerate docs/swagger from swag annotations
```

Tasks live in `Taskfile.yml`; `services/Taskfile.yml` includes it, so `task backend:<name>` works from `services/`. `task --list` shows them all. Variables (`POSTGRES_*`, `DB_URL`, `CONFIG_PATH`, ...) come from the environment or the command line (`task migrate-up POSTGRES_PASSWORD=secret`). `.env` is not loaded, because Task refuses to include a Taskfile with top-level `dotenv:`.

Migrations run automatically on startup from `db.mig-path`. `task migrate-up` / `task migrate-down` need the `migrate` CLI and `POSTGRES_PASSWORD` set.

## Architecture

- `cmd/parkly-web/main.go` → `internal/app` builds everything in `di.go`, then runs the HTTP server and the booking reminder job. On startup it creates the admin user from the `admin` config block if that user doesn't exist.
- Every route lives under `/api`, registered in `internal/transport/http-server/routes.go`. Auth is a `Authorization: Bearer <jwt>` header: an HS256 token signed with `signing_key` and checked by `middleware/jwt.go`. Refresh tokens are random strings stored in the `sessions` table. `/api/admin/*` also requires the `admin` role. (The README's mention of auth cookies is out of date.)
- Responses use the envelope `{message, attachment}`, and errors use `{error, message}` (see `dto/response`).
- There are two WebSocket servers: `ws/chat` and `ws/calls` (WebRTC signaling, with TURN servers served from `/api/calls/ice-servers`). Both use `ws/session.Hub`, which keeps connections in memory with at most one per user. That only works with a single instance: messages for a user connected to another pod are lost. The code's TODO plans Redis pub/sub for this.
- `application/booking_reminder.go` runs every `booking_reminder.check_interval`. It finds active bookings whose end time has passed and sends one "leave a review" push per booking, using a Redis key with a TTL to avoid sending twice.
- Stripe: `POST /api/payments` creates a PaymentIntent, and `POST /api/webhooks/stripe` updates the payment status. Webhook events are made idempotent through the `processed_stripe_events` table. Payments are stored in the `parking_sessions` table (the name was kept for backward compatibility).
- Photos (avatars and parking photos) go to S3-compatible storage (Cloudflare R2), either uploaded through the API or through a pre-signed URL followed by a confirm call. The `photos` table holds the storage keys.
- One database holds every domain's tables, and services read across domains freely. For example, `BookingService` reads parkings and users, and `UserService` invalidates the parking and booking caches. Each of these calls becomes a gRPC call or a Kafka event once the domains are in separate services.

## Gotchas

- The workflows in `.github/workflows/` (`backend-ci.yml`, `backend-cd.yml`, `security.yml`) still run `make` from the repo root and have no `working-directory`, so they don't reach this directory yet. The Makefile has been replaced by `Taskfile.yml`, so they also need `task` (e.g. the `go-task/setup-task` action).
