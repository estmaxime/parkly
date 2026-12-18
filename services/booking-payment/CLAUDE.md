# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Booking-payment service: bookings, Stripe payments, and the end-of-booking reminder. Shared Go conventions are in `../CLAUDE.md`.

## Scope

- Bookings (`/v1/bookings/*`): create; get; the caller's own list (`/mine`); a listing's bookings for its owner; cancel, confirm, reject and complete; delete an unpaid booking; admin list (`/v1/admin/bookings`).
- Payments (`/v1/payments/*`): `POST` creates a Stripe PaymentIntent for a booking; `GET` one payment; refunds go through `BookingPaymentRefunder`; `POST /v1/webhooks/stripe` receives Stripe events.
- Reminder job: every `check_interval` it finds active bookings whose end time has passed and asks for one "leave a review" push per booking. A Redis key with a TTL stops repeats.
- Tables it owns: `bookings`, `parking_sessions` (this is the payments table, name kept from the monolith), `processed_stripe_events`, and the Stripe customer id that currently sits in `users.stripe_customer_id`.

## Code to take over from `../backend`

`internal/application/{booking,payment,booking_reminder}.go`, `handler/{booking,payment}.go`, `repository/postgres/{booking,payment}.go`, `repository/redis/booking.go`, and the migrations that create these tables (`000001` `bookings`, `000002`, `000005`). `internal/payment/` is already copied from `pkg/payment`. `internal/domain/` already holds the `Booking` aggregate, `BookingStatus`, `PaymentStatus`, the booking, parking and user IDs, the booking errors. Roles, `JWTAuth` and `RequireRole` come from `shared/auth`.

## HTTP API

`api/openapi.yaml` is the contract; `task generate` and `task api-lint` work as described in `../CLAUDE.md`. The Stripe webhook is left out of the generated code (`exclude-operation-ids` in `api/oapi-codegen.yaml`) because checking `Stripe-Signature` needs the raw body: write that handler by hand and register it next to the generated routes. Differences from the monolith's routes:

- **The service sets every price.** The monolith took `total_price` from the client when booking and `amount_cents` and `currency` when paying, and checked neither against the listing's rates, so a driver could book any listing and pay one cent. Now `POST /v1/bookings` takes only `parking_id`, `start_time` and `end_time`, and the service prices the booking from the listing's rates (read from parking-operation) and enforces the minimum duration. `POST /v1/payments` takes only `booking_id` and charges the booking's `total_price`.
- **Money is `Money` from `../shared/openapi/common.yaml`**: integer `amount_cents` plus an ISO 4217 `currency`, never a float. The monolith used a float `total_price` on bookings and cents on payments.
- **Ownership:** only the driver who booked can pay for a booking. `GET /v1/payments/{payment_id}` is for the user who paid or an admin; the monolith let anyone signed in read any payment. `GET /v1/bookings/{booking_id}` is for the driver, the listing's owner or an admin; the monolith left out the owner.
- **The entry code is only for the driver, only while the booking is `active`.** The monolith put it on every booking response, including the one `POST /bookings` returns, so anyone signed in could book any listing, read the code, and delete the booking unpaid.
- **Status changes are actions:** `POST .../cancel`, `.../confirm`, `.../reject`, `.../complete` instead of `PATCH .../status` with a status in the body. Each returns the updated `Booking`, or 409 if the current status doesn't allow it. Cancel and reject refund a paid booking, as before.
- **Delete is only for unpaid bookings** (409 otherwise). The app deletes a booking when its payment isn't completed; a booking that stands is cancelled so it's refunded.
- **Lists:** `GET /bookings/user/:user_id` became `GET /v1/bookings/mine`, and `GET /bookings/parking/:parking_id` became `GET /v1/bookings?parking_id=` (the listing's owner or an admin). The admin list gained `status`, `user_id` and `parking_id` filters.
- **Booking shape:** the listing's title, address and coordinates are in `parking`, copied when the booking is made so the booking keeps them if the listing changes. The driver's name (`renter_name` in the monolith) is gone; the app gets it from the user service.
- `POST /v1/payments` returns 200 with the existing unfinished payment when called again for the same booking, and 201 for a new one.

Open questions, not decided:
- Should the owner be able to confirm a booking that isn't paid yet? The monolith doesn't connect payment and booking status at all.
- Listing rates in `parking-operation/api/openapi.yaml` are still decimal numbers with no currency, while prices here are `Money`.

## Invariants to keep

- The database itself blocks double booking: the `booking_no_overlap` constraint is an `EXCLUDE USING gist` (it needs the `btree_gist` extension). A violation maps to `ErrBookingSlotTaken`, which the API returns as 409. Keep this in the database, not only in Go code.
- Stripe webhooks are idempotent: check `processed_stripe_events` before applying an event and record the event after.

## Crossing service boundaries

- Reads parking price and owner from parking-operation (`ParkingReader`) and users from the user service (`BookingUserReader`), over gRPC.
- The reminder calls `NotificationService` directly today. Split up, it publishes an event that the notification service consumes.
- find-parking needs to know which parkings are booked during a time window.
- parking-operation asks whether a user has an `active` booking at a listing, to decide whether `GET /v1/parkings/{parking_id}` shows them the entry code.

## State

- `cmd/main.go` logs "Starting notification service", a copy-paste mistake.
- `internal/payment/stripe/client.go` still imports `github.com/estmaxime/parkly/pkg/payment`. Point it at `../interface.go` in this service. Until then `go mod tidy` needs `-e`, and the module builds only inside the workspace.
- The generated API code (`internal/transport/http/oapi`) exists; there is no handler, service or repository yet.
