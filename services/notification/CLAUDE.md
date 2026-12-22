# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Notification service: push notifications through Expo, sent for the other services' events, and emails over SMTP (**written, but sending them is still to be built**, see Emails still to be sent). Shared Go conventions are in `../CLAUDE.md`.

## Scope

- Device registration over HTTP: `PUT` and `DELETE /v1/notifications/devices/{device_id}` (operations `registerDevice` and `removeDevice`). They replace the monolith's `POST`/`DELETE /api/notifications/push-tokens`. Expo tokens must match `ExponentPushToken[...]` / `ExpoPushToken[...]`. Platform is `ios` or `android`; provider is `expo`.
- `removeDevice` takes only the device id (the monolith's `Disable` also needed the token and provider), and returns 204 even when the device isn't registered to the user.
- Sending pushes: each send records success or failure for every token, and tokens that Expo reports as invalid are disabled.
- Notification types today: `chat_message` (body cut to 180 characters) and `booking_over_review`.
- Tables it owns: `push_tokens`, and `processed_events` (which events were handled, see Crossing service boundaries).

## Layout

- `internal/transport/http/handler`: implements `oapi.StrictServerInterface`. `handler.go` declares the `DeviceService` it needs, `devices.go` holds the two operations, `errors.go` holds `MapError` and `callerID`.
- `internal/transport/http/server`: `server.New` puts the generated routes on `shared/httpserver`, with the auth and validation middlewares derived from the spec. `server_test.go` tests the API through real HTTP requests, with a mocked `DeviceService` (`mocks/handler`).
- `internal/transport/kafka/handler`: handles the events of the other services.
- `internal/service`: `NotificationService` (`RegisterPushToken`, `RemoveDevice`, `RemoveAllDevices`, `NotifyChatMessage`, `NotifyBookingOverReview`) and `ProcessedEventsJob`, with `errs/` (`AppError` and its sentinels) and `dto/` (push message and ticket).
- `internal/repository/postgres`: `PushTokenRepository` on `push_tokens` and `ProcessedEventRepository` on `processed_events`; `errs/` translates Postgres errors into sentinels.
- `internal/push/expo`: the Expo push client.
- `internal/email`: `Mailer` (`github.com/wneessen/go-mail`), the data type of each email (`data.go`) and `templates/` (see Emails).
- `internal/config`: `Config` (`http_server`, `db`, `kafka`, `auth`, `expo`, `email`), loaded by `shared/config.Load[T]`. `internal/app`: `di.go` and `app.go`. `cmd/main.go` takes `-config` (default `configs/config.yaml`).

## HTTP API

- `api/openapi.yaml` is the contract, written by hand. Change it first, then run `task generate`.
- `task generate` bundles it with `../shared/openapi/common.yaml` into `api/openapi.bundled.yaml`, then oapi-codegen writes `internal/transport/http/oapi/oapi.gen.go` (config in `api/oapi-codegen.yaml`). Commit both generated files and never edit them.
- The handler implements the generated `oapi.StrictServerInterface`. It returns the generated success types and plain Go errors, never the generated error responses. `handler.MapError` gives the service's errors a status: `ErrorInvalidInput` is 400 with the `AppError` message, `ErrorConstraintViolation` and `ErrorReferencedRowMissing` are 409, and anything else is a 500 that shows no internal text.
- Auth and request validation come from the spec, through `httpserver.OperationMiddlewares` (see `../CLAUDE.md`). Both operations need a token. `TestAccess` fails if an operation becomes callable without one.
- `task api-lint` checks the spec with `../redocly.yaml`. Both tasks need Node (`npx`).

## Emails

`mailer.Send(ctx, recipient, email.TemplateBookingApproved, email.BookingApproved{...})`: each template takes the data type named after it. `booking_*` go to the driver, `parking_*` to the listing's owner.

| Template | Sent when | Event from |
| --- | --- | --- |
| `email_verification` | someone signs up with a password | user |
| `user_welcome` | the address is verified, or the first Google sign-in | user |
| `pass_reset` | a password reset is requested | user |
| `pass_changed` | the password was changed or reset | user |
| `user_deleted` | the account was deleted, by the user or an admin | user |
| `booking_requested`, `parking_reserved` | a pending booking is paid (not when it is made: the app deletes unpaid ones) | booking-payment |
| `booking_approved` | the owner confirms | booking-payment |
| `booking_rejected` | the owner rejects, or confirms an overlapping booking (`SlotTaken`) | booking-payment |
| `booking_canceled`, `parking_canceled` | a paid booking is canceled | booking-payment |
| `booking_over` | the booking has ended; optional email, needs an unsubscribe link | booking-payment |
| `parking_removed` | an admin deletes the listing | parking-operation |

- A template file defines `subject`, `preheader`, `plainBody` and `htmlBody`; `layout.tmpl` has the shared parts. Change the plain text and the HTML together. A new template needs a constant, a data type and a case in `emailCases` (`email_test.go` fails without one).
- `text/template` renders the subject and the plain text, `html/template` only the HTML. `html/template` drops HTML comments, so Outlook's conditional comments come from the `outlookOpen` and `outlookClose` functions.
- Never put an entry code, a password or a card detail in an email. `email_verification` has no name on purpose: anyone can sign up with someone else's address.
- Times are shown in the zone of the `time.Time`, with its name. Listings have no time zone yet, so whoever fills `email.Booking` has to choose one.
- `Refund` is set only when a refund was made: the email then says so.
- Buttons need `email.app_url`, an https address whose paths open the app. The app only has the `com.dimondev.parkly://` scheme today, which mail clients don't open, so `app_url` stays empty and emails have no buttons.
- TLS is required: from the first byte on port 465, through STARTTLS on any other. `email.disable_tls` is only for a local server such as Mailpit.
- `Send` tries three times, except after a 5xx answer. It never sends an email again that the server accepted. If the connection breaks before the answer it can't tell, and the retry may deliver twice.
- go-mail is at v0.8.1 because v0.8.2 needs Go 1.26.10. v0.8.1 leaves the connection open after a failed TLS handshake or login, until the garbage collector closes it; v0.8.2 closes it.

## Crossing service boundaries

Other services never call this one synchronously; only the app calls its HTTP API. It acts on their Kafka events:

| Topic | Event | What happens |
| --- | --- | --- |
| `parkly.chat-messages` | `MessageSent` | push to the recipient; skipped when older than 1 hour |
| `parkly.bookings` | `BookingEnded` | push to the driver asking for a review; skipped when the booking ended more than 48 hours ago |
| `parkly.bookings` | the other booking events | nothing yet; they are there for the emails |
| `parkly.users` | `UserDeleted` | the user's devices are deleted |

- **One push per event.** Kafka can deliver an event again, so its id is stored in `processed_events` right after the push. Only a crash between the two repeats a push. `ProcessedEventsJob` deletes ids older than 8 days once a day, which is longer than any topic with pushes is kept (7 days).
- **What is tried again:** a push of which nothing was sent (Expo or the database is down) returns an error, and the consumer tries the event again. A single device that fails is only recorded, because trying again would push to the others twice. A push that Expo refuses for good (`errs.ErrorPushRejected`, such as devices of two different apps) is given up: retrying would hold up every later push of the partition.

## Emails still to be sent

**Sending the emails is needed and not built yet.** Nothing builds or calls `email.Mailer`. The events behind these templates arrive already, and the handler in `internal/transport/kafka/handler` skips them:

| Event | Templates |
| --- | --- |
| `BookingRequested` | `booking_requested` (driver), `parking_reserved` (owner) |
| `BookingConfirmed` | `booking_approved` |
| `BookingRejected` | `booking_rejected`; `SlotTaken` when the reason is `SLOT_TAKEN` |
| `BookingCancelled` | `booking_canceled` (driver), `parking_canceled` (owner); `refund` is set when money went back |
| `BookingEnded` | `booking_over`; also needs an unsubscribe endpoint |
| `UserDeleted` | `user_deleted`; the event carries the address and the first name, because the account is gone |
| `ListingDeleted` with reason `ADMIN` (`parkly.listings`, not consumed here yet) | `parking_removed` |

What is missing:
- A way to get a user's address and first name: booking and listing events only have user ids, and this service makes no gRPC calls (`../protos/parkly/auth/v1/callers.proto`).
- A time zone for a booking's times: listings have none.
- Events from the user service for `email_verification`, `user_welcome`, `pass_reset` and `pass_changed`, and the verification and reset flows themselves. A code or link in such an event is a secret: decide how to pass it before adding one to a topic.
- Remembering which emails were sent, as `processed_events` does for pushes. One event can need two emails, so a single row per event isn't enough.

## State

- The HTTP API works end to end: it was run against a local Postgres with migrations applied and checked with curl (204s, 400 from the validator, 401, 404, 405, all errors as `application/problem+json`).
- Pushes are sent from events (see Crossing service boundaries). Emails aren't sent yet (see Emails still to be sent). The emails were tested against an in-process SMTP server and looked at in Chrome (light, dark, phone width), not in real mail clients.
- `configs/config.example.yaml` and `.env.example` list every setting. Copy them to `configs/config.yaml` and `.env`. `auth.public_key_files` must point at the user service's Ed25519 public key(s).
