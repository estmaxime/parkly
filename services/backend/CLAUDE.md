# CLAUDE.md

The legacy monolith. It is still the backend the app uses, and its code is being moved out into the other services: each new service's `CLAUDE.md` names the monolith files it takes over. Shared Go conventions are in `../CLAUDE.md`. `README.md` has the full endpoint list.

## Commands

```bash
cp .env.example .env && cp configs/config.example.yaml configs/config.yaml
task docker-up                      # Postgres 17 + PostGIS, Redis 7 and the app on :8080
docker compose --profile seed up    # optional: load db/seeds/* into the running stack
task run                            # build ./out/parkly-web and run it with -config=./configs/config.yaml
task test                           # go test -race -shuffle=on -count=1 with coverage
go test -race -run 'TestBooking_CreateBooking' ./internal/application/   # run one test or group
task fmt-lint                       # golangci-lint v2.11.4 (using ../.golangci.yml), go fmt and go vet
task swagger                        # regenerate docs/swagger from swag annotations
```

Tasks live in `Taskfile.yml` in this directory. `task --list` shows them all. Variables (`POSTGRES_*`, `DB_URL`, `CONFIG_PATH`, ...) come from the environment or the command line (`task migrate-up POSTGRES_PASSWORD=secret`). Task does not load `.env`.

Migrations run automatically on startup from `db.mig-path`. `task migrate-up` / `task migrate-down` need the `migrate` CLI and `POSTGRES_PASSWORD` set.

## Architecture

- `cmd/parkly-web/main.go` → `internal/app` builds everything in `di.go`, then runs the HTTP server, the booking reminder job and the refund job. On startup it creates the admin user from the `admin` config block if that user doesn't exist.
- Every route lives under `/api`, registered in `internal/transport/http-server/routes.go`. Auth is a `Authorization: Bearer <jwt>` header: an HS256 token signed with `signing_key` and checked by `middleware/jwt.go`. Refresh tokens are random strings stored in the `sessions` table. `/api/admin/*` also requires the `admin` role. (The README's mention of auth cookies is out of date.)
- Responses use the envelope `{message, attachment}`, and errors use `{error, message}` (see `dto/response`).
- There are two WebSocket servers: `ws/chat` and `ws/calls` (WebRTC signaling, with TURN servers served from `/api/calls/ice-servers`). Both use `ws/session.Hub`, which keeps connections in memory with at most one per user. That only works with a single instance: messages for a user connected to another pod are lost. The code's TODO plans Redis pub/sub for this.
- `application/booking_reminder.go` runs every `booking_reminder.check_interval`. It finds active bookings whose end time has passed and sends one "leave a review" push per booking, using a Redis key with a TTL to avoid sending twice.
- Confirming a booking makes a database trigger reject the overlapping pending ones. `BookingRepository.Confirm` returns the bookings rejected in its own transaction, and `BookingService` refunds the paid ones after the commit, for at most 8 seconds. A refund that fails there is logged and left to the refund job; the confirm stands.
- `application/refund_job.go` runs at startup and every 15 minutes. It refunds the `cancelled` and `rejected` bookings that still have a `paid` payment, soft-deleted ones included: the refund failed or never ran, or the payment succeeded only after the booking was called off. Whatever fails is tried again at the next check.
  - It skips bookings called off less than 15 minutes ago (`refundGrace`), because a cancel or reject request puts the status back if its refund fails.
  - It finds payments by `booking_id`, so it misses old payments that have none. A booking that was deleted without being cancelled or rejected isn't refunded either.
  - Its first run on an existing database refunds every old booking that matches, with real money.
- Stripe: `POST /api/payments` creates a PaymentIntent, and `POST /api/webhooks/stripe` updates the payment status. Webhook events are made idempotent through the `processed_stripe_events` table: an event is recorded there only after it was applied, so Stripe sends a failed one again. An event changes only a payment that is still `pending` or `failed`, and the update itself checks that (`ChangeUnsettledStatus`); refunds use the unconditional `ChangeStatus`, so money Stripe gave back is always recorded. Payments are stored in the `parking_sessions` table (the name was kept for backward compatibility).
- Photos (avatars and parking photos) go to S3-compatible storage (Cloudflare R2), either uploaded through the API or through a pre-signed URL followed by a confirm call. The `photos` table holds the storage keys.
- One database holds every domain's tables, and services read across domains freely. For example, `BookingService` reads parkings and users, and `UserService` invalidates the parking and booking caches. Each of these calls becomes a gRPC call or a Kafka event once the domains are in separate services.

## Gotchas

- `backend-ci.yml` checks the monolith like every other Go module (see CI in `../CLAUDE.md`). `backend-cd.yml` and `security.yml` run this directory's tasks with `GOWORK=off` and cover only the monolith.
