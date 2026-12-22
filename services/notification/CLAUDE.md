# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Notification service: push notifications through Expo. Email is planned. Shared Go conventions are in `../CLAUDE.md`.

## Scope

- Device registration over HTTP: `PUT` and `DELETE /v1/notifications/devices/{device_id}` (operations `registerDevice` and `removeDevice`). They replace the monolith's `POST`/`DELETE /api/notifications/push-tokens`. Expo tokens must match `ExponentPushToken[...]` / `ExpoPushToken[...]`. Platform is `ios` or `android`; provider is `expo`.
- `removeDevice` takes only the device id (the monolith's `Disable` also needed the token and provider), and returns 204 even when the device isn't registered to the user.
- Sending pushes: each send records success or failure for every token, and tokens that Expo reports as invalid are disabled.
- Notification types today: `chat_message` (body cut to 180 characters) and `booking_over_review`.
- Table it owns: `push_tokens`.

## Code to take over from `../backend`

`internal/application/notification.go`, `internal/domain/aggregate/push_token.go`, `handler/notification.go`, and `repository/postgres/push_token.go`. `db/migrations/000001_initial_schema` already creates `push_tokens` (the monolith's `000004`). `internal/push/expo/` is already copied from `pkg/push/expo`.

## HTTP API

- `api/openapi.yaml` is the contract, written by hand. Change it first, then run `task generate`.
- `task generate` bundles it with `../shared/openapi/common.yaml` into `api/openapi.bundled.yaml`, then oapi-codegen writes `internal/transport/http/oapi/oapi.gen.go` (config in `api/oapi-codegen.yaml`). Commit both generated files and never edit them.
- The handler implements the generated `oapi.StrictServerInterface` and is registered with `oapi.RegisterHandlersWithOptions(e, oapi.NewStrictHandler(h, nil), ...)`. Errors are returned as the generated `...ApplicationProblemPlusJSONResponse` types.
- `task api-lint` checks the spec with `../redocly.yaml`. Both tasks need Node (`npx`).

## Crossing service boundaries

Today other code calls this one directly: `MessageService` calls `NotifyChatMessage` and `BookingReminderJob` calls `NotifyBookingOverReview`. After the split those calls become Kafka events from chatting and booking-payment, and this service consumes them. Other services never call it synchronously; only the app calls its HTTP API.

## State

- `internal/push/expo/client.go` still imports the monolith's `internal/application/dto` (for `PushMessage` and `PushTicket`). Move those types into this service. Until then it only builds inside the workspace (`go.work` at the repo root), and `go mod tidy` fails on it: use `go mod tidy -e`.
- `cmd/main.go` just logs. The generated API code exists, but there is no handler, service or repository yet.
