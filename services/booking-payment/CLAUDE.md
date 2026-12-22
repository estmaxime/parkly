# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Booking-payment service: bookings, Stripe payments, and the end-of-booking reminder. Shared Go conventions are in `../CLAUDE.md`.

## Scope

- Bookings (`/v1/bookings/*`): create; get; the caller's own list (`/mine`); a listing's bookings for its owner; cancel, confirm, reject and complete; delete an unpaid booking; admin list (`/v1/admin/bookings`).
- Payments (`/v1/payments/*`): `POST` creates a Stripe PaymentIntent for a booking; `GET` one payment; refunds go through `BookingPaymentRefunder`; `POST /v1/webhooks/stripe` receives Stripe events.
- Reminder job: every `check_interval` it finds the active bookings whose end time has passed and publishes `BookingEnded` once for each, which the notification service answers with a "leave a review" push. `bookings.review_reminded_at` is set in the same transaction, so nothing is published twice. It can be turned off (`booking_reminder.enabled`).
- Refund job: at startup and every 15 minutes it finishes the called-off bookings that still have a paid payment or an event to publish (see Calling a booking off).
- Tables it owns: `bookings`, `parking_sessions` (this is the payments table, name kept from the monolith), `processed_stripe_events`, `stripe_customers` (the Stripe customer id, `users.stripe_customer_id` in the monolith), and `outbox` (events waiting to be sent, see `../CLAUDE.md`). `db/migrations/000001_initial_schema` creates them all; it folds in the monolith's `000002` and `000005`.
- Columns of `bookings` that the monolith didn't have: `owner_id` (the listing's owner when it was booked, to find the bookings on a deleted user's listings and to name the owner in events), `called_off_reason`, `call_off_event_pending` and `review_reminded_at`.

## Layout

- `internal/transport/http/handler`: implements `oapi.StrictServerInterface`. `handler.go` declares the `BookingService` and `PaymentService` it needs; `bookings.go`, `payments.go` and `admin.go` hold one tag each; `webhooks.go` is the hand-written Stripe webhook; `convert.go` maps service types to the generated ones; `errors.go` holds `MapError`, `callerID` and `caller`.
- `internal/transport/http/server`: `server.New` puts the generated routes on `shared/httpserver` with the middlewares derived from the spec, and the webhook at `StripeWebhookPath`. `server_test.go` tests every operation over real HTTP with mocked services (`mocks/handler`); `webhook_test.go` runs the webhook through the real `PaymentService` and Stripe client with a generated webhook secret and self-signed events.
- `internal/transport/grpc`: the gRPC server for the other services (`HasActiveBooking`, `GetBookedParkingIds`), answered by `ActiveBookingService` in `internal/service/active_booking.go`.
- `internal/service`: `BookingService` (`booking.go`; the status actions and their transition table in `booking_status.go`; cancelling and rejecting, deletions included, in `call_off.go`; prices in `pricing.go`), `PaymentService` (`payment.go`, refunds in `refund.go`, webhook events in `webhook.go`), `BookingReminderJob` and `RefundJob`. Interfaces for everything they call live next to them, `PaymentGateway` included; `EventPublisher` and `Transactor` are in `events.go`. `errs/` holds `AppError`, its sentinels and `MapRepoError`; `dto/` the types the handler gets.
- `internal/events`: `Publisher`, the implementation of `EventPublisher`: it turns a booking into the messages of `../protos/parkly/booking_payment/v1/events.proto` and saves them with `shared/outbox`. `internal/transport/kafka/handler`: handles the events of the other services.
- `internal/repository/postgres`: `BookingRepository` (`booking.go`, and `call_off.go` for bookings called off), `PaymentRepository` (`parking_sessions` and `processed_stripe_events`) and `StripeCustomerRepository`. Postgres errors go through `shared/storage/postgres.TranslatePostgresErr`, except the exclusion violation, which is `ErrBookingSlotTaken` here. `internal/repository/redis`: the booking cache. `internal/repository/errs`: the sentinels.
- `internal/payment`: the gateway's types and event names; `internal/payment/stripe`: the Stripe client (`STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET`).
- `internal/api`: clients of other services, one file per service: `parking_operation.go` and `user.go` (gRPC).
- `internal/config`: `Config` (`http_server`, `grpc_server`, `service_callers`, `service_key`, `user_service`, `parking_operation`, `db`, `redis`, `kafka`, `auth`, `stripe`, `booking_reminder`). `internal/app`: `di.go` and `app.go`. `cmd/main.go` takes `-config` (default `configs/config.yaml`).

## HTTP API

`api/openapi.yaml` is the contract; `task generate` and `task api-lint` work as described in `../CLAUDE.md`. The Stripe webhook is left out of the generated code (`exclude-operation-ids` in `api/oapi-codegen.yaml`) because checking `Stripe-Signature` needs the raw body. oapi-codegen also drops it from the embedded spec, so `server.New` registers `HandleStripeWebhook` by hand with no middleware, and `TestAccess` lists no public operation. `api.Spec()` (`api/spec.go`) is the whole contract, webhook included; `server.New` only serves it at `/openapi.json` and takes the middlewares from the embedded spec. The service rejects a missing or wrong signature, a stale timestamp or a body that isn't an event with 400.

`handler.MapError` gives the service's sentinels a status: 400 for `ErrorValidationFailed`, `ErrorInvalidInput`, `ErrorInvalidParkingPricing`; 403 `ErrorNotOwner`; 404 for a missing booking, listing or payment; 409 for `ErrorBookingSlotTaken`, `ErrorStatusChangeNotAllowed`, `ErrorBookingPaid`, `ErrorBookingNotPayable`, `ErrorConcurrentUpdate` (lost compare-and-set or deadlock: try again), constraint errors; 503 `ErrorDependencyUnavailable`; anything else is a 500 that shows no internal text. A 403 comes before a 409: a caller who may not take an action learns nothing about the booking's status.

Rules where the spec left room:
- Prices: hourly rate × hours, pro rata, rounded to the cent; a listing with only a daily rate is charged daily ÷ 24 per hour. Bookings are priced in EUR (`service.BookingCurrency`) until listings have a currency. Shorter than the listing's minimum is 400.
- `POST /v1/bookings` is 409 when an active booking of the listing overlaps; pending bookings may overlap until the owner confirms one.
- The driver can't cancel within two hours of the start (400), as in the monolith; an admin can. Only an admin completes a booking.
- Lists are ordered by `start_time` descending. The first default page of `/mine` is cached.
- Delete is blocked only by a `paid` payment, so the app can still delete a booking whose payment was abandoned.
- A late or out-of-order webhook event never changes a payment that is paid, refunded or cancelled.

Differences from the monolith's routes:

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

- The database itself blocks double booking: the `booking_no_overlap` constraint is an `EXCLUDE USING gist` (it needs the `btree_gist` extension). A violation maps to `ErrBookingSlotTaken` (in the repository's `translate`), which the API returns as 409. Keep this in the database, not only in Go code.
- Stripe webhooks are idempotent: check `processed_stripe_events` before applying an event and record the event after.
- A webhook event changes only a payment that is still `pending` or `failed`, and the update itself checks that (`ChangeUnsettledStatus`), because two events for one payment can be applied at the same moment. A refund uses the unconditional `ChangeStatus`: money Stripe gave back is always recorded.
- A status change is a compare-and-set: it updates only `where status = <the status read>`, and 0 rows means another request changed the booking first (409).
- **Calling a booking off** (cancelled or rejected) takes three steps: the status changes, with the reason and `call_off_event_pending`; the payment is refunded if it is paid, outside any transaction; the event is published and the flag cleared, in one transaction. So a booking is never refunded and confirmed at once, and nobody is told about a refund that didn't happen (decided).
  - If the refund of a cancel or reject request fails, the status is put back, nothing is published and the request fails.
  - Bookings called off with something else (rejected by a confirm, or cancelled with a deleted account or listing) stay called off. Their refunds and events are done at once, for at most 8 seconds; what fails or is left is `RefundJob`'s.
  - `RefundJob` takes the bookings called off at least 15 minutes ago, soft-deleted ones included, that have the flag or a paid payment. The 15 minutes keep it away from a request that may still put the status back. It also refunds a payment that succeeds only after the booking was called off; no second event is published for that.
- Confirming (pending → active) runs `trigger_reject_overlapping_bookings`, which rejects the overlapping pending bookings. Two overlapping confirms at the same moment would deadlock (each locks its own booking, then the other's), so a confirm runs in a transaction whose first statement (`Confirm` must come first inside `WithinTx`) is `pg_advisory_xact_lock(1, hashtext(parking_id::text))`: confirms of one parking run one after another, and the later one finds its booking already rejected (`ErrBookingStatusChanged`, 409). Take the lock before touching any booking row, and keep it transaction-level (a session-level lock stays held by a pooled connection if an unlock is missed). Anything else that writes several bookings of a parking at once takes the same lock first: `CancelOpenByAccount` and `CancelOpenByParking` lock every parking they touch, in one order. 40P01 still maps to `ErrDeadlockDetected`, returned as 409 "try again", in case a writer skips it. `index_bookings_parking_pending` keeps the trigger from reading the whole table. The monolith (`backend/`) already works this way.
- `Confirm` finds the bookings it rejected by `xmin = pg_current_xact_id()`, so it must never run inside a savepoint. `WithinTx` has none.
- When an account or a listing is deleted, its open bookings are cancelled and refunded if paid: the ones the user made and the ones on their listings. This is automatic, with no option for the user or the admin (decided). Open means `pending` or `active` with an end time still ahead; a booking that is over was used and is not refunded, and the two-hour cancellation cutoff doesn't apply. The monolith does it before deleting anything (`BookingService.CancelAccountBookings`, then `UserRepository.DeleteCascade`, which refuses while a booking is still open), so a failed refund stops the deletion. Here it follows `UserDeleted`, when the account is already gone, so `RefundJob` retries a failed refund until it succeeds. The user's own bookings are then soft-deleted; the other drivers keep theirs as cancelled, where the monolith removed those too.

## Crossing service boundaries

- `ParkingOperationService` (parking-operation, over gRPC): a listing's rates, owner, title, address, coordinates and entry code. While it is unavailable, `POST /v1/bookings` is 503, and so is every check that needs the listing's owner, for a non-admin (getting someone else's booking, a listing's bookings, confirm and reject). A listing without a location can't be booked (400).
- `UserService` (user service, over gRPC): the email a Stripe customer is created with. While it is unavailable, `POST /v1/payments` is 503 for a user who has no row in `stripe_customers`.
- Served over gRPC: the listings booked during a time window, for find-parking (equal start and end ask about that moment), and whether a user has an `active` booking at a listing, for parking-operation's entry code.
- **Published to `parkly.bookings`** (key `booking_id`), read by the notification service:
  - `BookingRequested`: a pending booking is paid and waits for the owner. Published when the Stripe webhook marks the payment as paid, not when the booking is made.
  - `BookingConfirmed`; `BookingRejected` and `BookingCancelled` with the reason and what was refunded; `BookingEnded`.
- **Published to `parkly.booking-counts`** (key `parking_id`): `BookingCountChanged` with the listing's number of bookings, cancelled and deleted ones left out as in the monolith, after a create, a cancel and a delete. find-parking and parking-operation read it. Two changes at the same moment can leave it slightly off until the next one (accepted).
- **Read:** `UserDeleted` (`parkly.users`) cancels the account's open bookings, and `ListingDeleted` (`parkly.listings`) the listing's (see the invariants). `ListingChanged` is ignored: a booking keeps the listing as it was when booked.

## State

- The HTTP API and the webhook work end to end: they were run against a local Postgres with migrations applied and a local Redis, with bookings and payments inserted by SQL, and checked with curl (each operation's success, 400 from the validator, 401, 403, 404, 409, 503, the webhook with valid, bad, missing and replayed signatures, all errors as `application/problem+json`). Stripe's API was never called.
- The gRPC server and both clients were run together with the other four services: a booking created and confirmed over HTTP, the entry code, and the search window. `GetEmail` was called directly, not through a payment.
- Not covered by tests: the Stripe client against Stripe itself (only webhook verification is tested), and Postgres behaviour beyond pgxmock. Both were tried by hand instead: all six services ran together with a real Kafka, Postgres and Redis and a local fake of Stripe, through payments, overlapping confirms at the same moment, refunds that fail first, late payments, and deleted accounts and listings.
- `configs/config.example.yaml` and `.env.example` list every setting. Copy them to `configs/config.yaml` and `.env`; the Stripe keys come only from the environment.
- Bookings never complete on their own when their end time passes (the spec says they do, the monolith didn't either): only an admin's `complete` does it.
- A payment that succeeds for a booking its driver deleted meanwhile is marked paid and not refunded automatically: the booking wasn't called off, so `RefundJob` doesn't look at it. One that succeeds for a cancelled or rejected booking is refunded.
- The first run of `RefundJob` refunds every cancelled or rejected booking that still has a paid payment, bookings imported from the monolith included. It finds payments by `booking_id`, so it misses old monolith payments that have none.
- The `stripe_customers` row of a deleted user stays.
- `bookings.gate_code` and `parking_instructions` are monolith columns nothing reads; the entry code comes from parking-operation.
