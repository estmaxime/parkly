# CLAUDE.md

Go conventions shared by every service under `services/`. Each service's own `CLAUDE.md` covers what it owns.

## Current state of the split

- `backend/` is the working monolith (module `github.com/estmaxime/parkly`). New services are built by moving code out of it, so look there first for the existing implementation of anything.
- The new services (`user`, `parking-operation`, `find-parking`, `booking-payment`, `notification`, `chatting`) are skeletons: a `cmd/main.go` that only logs, empty `internal/app/{app,di}.go`, and empty `Dockerfile`, `.env.example` and `configs/config.example.yaml`.
- Every service and `shared/` has its own `go.mod`, tied together by `go.work` at the repo root.
- Files already copied out of the monolith still import monolith packages and must be rewritten once modules exist: `shared/cache/redis` (`internal/utils`), `booking-payment/internal/payment/stripe` (`pkg/payment`), `notification/internal/push/expo` (`internal/application/dto`).
- The monolith's `internal/application` and `internal/infrastructure/repository` files are copied unchanged into each service's `internal/service` (with `dto/` and `errs/`) and `internal/repository` (`errs/`, `postgres/`, `postgres/dto/`, `redis/`). Their package names and imports are still the monolith's, so they compile against `backend/` through `go.work` until the imports are rewritten. find-parking holds full copies of the parking files and must be cut down to the explore code. Four declarations live in files that went to another service: `ParkingReader` (parking-operation needs it, it's in booking-payment's `booking.go`), `ParkingPhotoRepository` (find-parking, in parking-operation's `parking_photo.go`), `ChatMessageNotifier` (chatting, in notification's `notification.go`), and the pgxmock helpers `newMockDB`/`anyArgs` (booking-payment's Postgres tests, in user's `postgres/user_test.go`).
- `protos/` is empty. gRPC contracts between services go there.
- `shared/` holds infrastructure code that every service needs: `cache/redis`, `closer`, `logger` (zap), `validation`. `shared/auth` holds the access-token code: `Signer` (only the user service uses it) and `Verifier` for Ed25519-signed JWTs, with keys picked by the `kid` header so they can be rotated; the Echo middlewares `JWTAuth` and `RequireRole`; the `Role` constants; and the context helpers `UserIDFromContext` and `RoleFromContext`. Attach the middlewares per operation through the generated `RegisterHandlersOptions.OperationMiddlewares`. Keep domain types out of `shared/`.

## Service skeleton

`cmd/main.go` → `internal/app` (`di.go` wiring, `app.go` lifecycle) → `internal/transport` → `internal/service` → `internal/repository`, plus `configs/config.yaml`, `.env`, `db/migrations`, `db/seeds` and `mocks/`. The monolith calls these layers `transport`, `application`, `domain` and `infrastructure/repository`. Its `domain/` package is copied into each service's `internal/domain/{entity,aggregate,errs}`, with only the types that service uses. Small value objects such as `UserID` are duplicated in each service on purpose, not shared.

## HTTP APIs (spec-first)

- Each service's client-facing API is described in its own `api/openapi.yaml` (OpenAPI 3.0.3, because oapi-codegen's 3.1 support is incomplete). `notification/` is the reference setup: copy its `api/oapi-codegen.yaml` and `Taskfile.yml`.
- Each service keeps its own complete `Taskfile.yml`, with no shared or included task files (decided; don't propose sharing them). When a tool version changes (oapi-codegen, Redocly), update it in every service's Taskfile.
- Paths are the full public path, starting with `/v1` (for example `/v1/notifications/devices/{device_id}`). Services serve them unchanged, so the gateway only forwards requests and never rewrites paths.
- Errors are RFC 9457 Problem Details (`application/problem+json`). Success responses return the resource itself or 204, with no envelope. The shared `Problem` schema, error responses and `bearerAuth` live in `shared/openapi/common.yaml`; reference them with `$ref: '../../shared/openapi/common.yaml#/components/...'`.
- Lists are paged with the shared `Limit` (1–100, default 20) and `Offset` parameters and returned as an object `{"items": [...]}`, never a bare array, so paging fields can be added later without breaking clients. Counts use the shared `Count` schema.
- Amounts of money use the shared `Money` schema: integer `amount_cents` in the currency's smallest unit plus an ISO 4217 `currency`, never a float. Prices are always computed by the service; clients never send an amount to be charged.
- Endpoints that act on the signed-in user go under `.../me` (see `user/api/openapi.yaml`), so ownership can't be forgotten in a handler. Things a user owns but that have their own id, such as a listing, keep that id in the URL (`/v1/parkings/{parking_id}`). The service checks ownership in one shared helper and returns 403. The caller's own collection is `.../mine` (`GET /v1/parkings/mine`).
- A path prefix belongs to exactly one service, because the gateway routes by prefix. Never put another service's resource under your prefix (no `/v1/users/me/parkings`).
- The gateway (Envoy Gateway) also checks access tokens, but only as an extra layer. Every service still attaches `JWTAuth`, plus `RequireRole` where needed, to its signed-in operations, and never takes the caller's identity from headers the gateway sets.
- oapi-codegen only follows cross-file `$ref`s through import mappings to another Go package. To keep each service's generated types self-contained, `task generate` runs `redocly bundle` first and generates from `api/openapi.bundled.yaml`.

## Patterns to carry over from the monolith

- **Interfaces live where they are used.** Handlers declare the service interface they need; services declare their repository and cache interfaces. Implementations are checked at compile time with `var _ Iface = (*Impl)(nil)`.
- **Errors move through three layers.** Repositories return sentinels from `repository/errs` (Postgres codes are translated in `errs/pg.go`). Services turn them into `*errs.AppError` through `errs.MapRepoError`: `Message` is shown to the client, `Err` is the sentinel used for status mapping, and `ServiceErr` is the internal cause. Handlers always return `handleError(c, err, l)`, which maps sentinels to HTTP status codes and never puts internal errors in the response.
- **Config loading order.** `cleanenv` reads the YAML file at the `-config` path, `godotenv.Overload()` loads `.env`, environment variables override both, and the result is validated with go-playground/validator. Fields use `yaml`, `env`, `env-default` and `validate` tags.
- **DI container.** `internal/app/di.go` builds each dependency lazily in a getter and exits the process if setup fails. Anything that must be closed is registered with `closer.Add`. `app.go` stops on SIGINT/SIGTERM and calls `closer.CloseAll` with a 20-second timeout.
- **Caching.** A Redis cache sits next to each Postgres repository. Writes invalidate the affected cache keys, sometimes in another domain's cache. Once those domains live in different services, that cross-domain invalidation has to become an event.
- **Data access.** pgx v5 with squirrel for building queries; PostGIS for geographic queries.
- **Migrations.** golang-migrate files named `NNNNNN_name.up.sql` / `.down.sql`. The monolith applies them on startup from `db.mig-path`.

## Tests and mocks

- Tests go in `_test` packages and use the standard library only (no testify).
- Mocks are generated with `go.uber.org/mock` from source files into `mocks/`, with no `go:generate` directives. Regenerate a mock with the command written in its file header, for example:
  `mockgen -source=internal/application/booking.go -destination=mocks/repository/booking_mock.go -package=repomocks`
- Redis repositories are tested against `miniredis`; Postgres repositories against `pgxmock`.

## Lint

`services/.golangci.yml` is shared by every service (golangci-lint v2, very strict: `exhaustruct`, `wsl_v5`, `nlreturn`, `err113`, `funlen` 80 lines / 50 statements, `lll` 130). golangci-lint picks up a config file from parent directories, so running it inside a service finds this one:

```bash
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.4 run ./...
```

The import-grouping settings (`gci`, `goimports`, `gofumpt`) still use the prefix `github.com/dcmedical/rigel-v2`, copied from another project. Fix it to this repo's module path before trusting the import ordering they enforce.

## Docker

When an image is built with `services/` as the build context (needed so it can copy `shared/`), `services/.dockerignore` applies. It excludes `.env`, `configs/config.yaml`, `out/` and coverage files.
