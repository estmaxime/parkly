# CLAUDE.md

Go conventions shared by every service under `services/`. Each service's own `CLAUDE.md` covers what it owns.

## Current state of the split

- `backend/` is the working monolith (module `github.com/estmaxime/parkly`). New services are built by moving code out of it, so look there first for the existing implementation of anything.
- All six new services (`notification`, `user`, `parking-operation`, `booking-payment`, `find-parking`, `chatting`) serve their whole OpenAPI spec on the generated code, with their own config, DI container and app lifecycle, and each was run against a local Postgres. `notification` is the smallest, and the reference for layout, transport, config and app wiring. What each service still lacks is in the State section of its own `CLAUDE.md`. The gRPC calls and the Kafka events between services work: all six were run together locally with a real Kafka, Postgres and Redis (see Events between services). Kafka isn't in a docker-compose file yet, and nothing sends the emails yet (see `notification/CLAUDE.md`). Each has a `Dockerfile` (see Docker).
- Every service and `shared/` has its own `go.mod`, tied together by `go.work` at the repo root. A service requires `github.com/estmaxime/parkly/services/shared v0.0.0` with `replace ... => ../shared`, and `services/protos` the same way (`shared` itself requires `protos`), so it also builds with `GOWORK=off`. A service is moved out of the monolith once `GOWORK=off go build ./...` and a plain `go mod tidy` pass in it.
- No new service imports the monolith. Each one owns the code it took from it: the monolith's `internal/application` became `internal/service`, and `internal/infrastructure/repository` became `internal/repository`.
- `protos/` holds the protobuf contracts between services, one package per service that owns some (`parkly/<service>/v1`): its gRPC API in `*_service.proto`, and the events it sends over Kafka in `events.proto` (see Events between services). Every RPC names the services that may call it with the `allowed_callers` option (`parkly/auth/v1/callers.proto`). It is its own Go module: after changing a `.proto`, run `task generate` in `protos/` and commit `protos/gen` (never edit it by hand).
- `shared/` holds infrastructure code that every service needs. Keep domain types out of it.
  - `httpserver`: `New` builds the Echo instance (trace, metrics and log line of the request, request ID, logger in the context, Recover, CORS, body limit) with `ErrorHandler`, which writes every error as a Problem. `OperationMiddlewares` derives each operation's middlewares from the embedded spec (see HTTP APIs). `Server` runs and shuts down the HTTP server. `RegisterHealth` adds the health endpoints (see Health), and `RegisterSpec` the one that serves the contract (see HTTP APIs). `httpservertest` has `AssertAccess`, which checks a service's access rules over HTTP, `AssertHealth` and `AssertSpec`.
  - `httpserver/httperror`: the RFC 9457 body (`Problem`) and `Write`, the only place a Problem is written. It is a package of its own because `auth` writes Problems too, and `httpserver` imports `auth`.
  - `auth`: `Signer` (only the user service uses it) and `Verifier` for Ed25519-signed JWTs, with keys picked by the `kid` header so they can be rotated. `VerifierConfig` and `NewVerifierFromConfig` read the public keys from PEM files. The Echo middlewares are `JWTAuth`, `OptionalJWTAuth` (no header means anonymous; a bad token is still 401), `JWTAuthFromQuery` (sockets) and `RequireRole`. Also the `Role` constants and the context helpers `UserIDFromContext` and `RoleFromContext`.
  - `auth` also holds service tokens (`service.go`): `ServiceSigner` and `ServiceVerifier`, with `ServiceKeyConfig` and `ServiceCallersConfig` for their keys. They are separate from users' access tokens.
  - `grpc`: `NewServer`, `NewClient`, `ParseID` and `Unavailable` (see gRPC between services), the server's `interceptors`, and `grpctest` (`Fake` serves a fake of another service in memory, for client tests).
  - `config.Load[T]`: the config loading order below, in one call. Each service's `newDIContainer` (`di.go`) calls it with its own type, `sharedconfig.Load[config.Config](configPath)`.
  - `kafka`, `outbox` and `outbox/outboxtest`: events between services (see Events between services).
  - `storage/postgres`: the pgx pool with a squirrel builder, migrations applied on start, transactions (`InTx` for one repository, `WithinTx` for several, see Events between services), the Postgres error checks, and `TranslatePostgresErr`, which turns those errors into its sentinels (`ErrConstraintViolation`, `ErrForeignKeyMissing`, `ErrInvalidInput`, `ErrDeadlockDetected`).
  - `closer`: closes what was added, last first. `RunJob` starts a background job and stops it before the connections it uses.
  - `observability` and `logger` (zap): see Logs, traces and metrics.
  - `cache/redis`, `validation`.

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
- The gateway (Envoy Gateway) also checks access tokens, but only as an extra layer. Every service still checks tokens itself, and never takes the caller's identity from headers the gateway sets.
- Auth and validation come from the spec. `httpserver.OperationMiddlewares(spec, verifier)` reads each operation's `security` and tags. `bearerAuth` (own or inherited) gets `JWTAuth`, `[{}, bearerAuth]` gets `OptionalJWTAuth`, and `security: []` gets nothing. A query `apiKey` gets `JWTAuthFromQuery`, and the `admin` tag also gets `RequireRole(admin)`. Each operation then gets the kin-openapi request validator, which enforces lengths, ranges, enums, formats (`uuid` and `email` included) and required fields, and fills in query defaults, so handlers don't re-check them. Pass the result as `RegisterHandlersOptions.OperationMiddlewares`.
- Every `api/oapi-codegen.yaml` sets `compatibility.preserve-original-operation-id-casing-in-embedded-spec: true`. Without it the embedded spec's operation ids are capitalised while the generated routes look up `registerDevice`, so no middleware is attached. Each service has a `TestAccess` (`httpservertest.AssertAccess`) that lists the operations callable without a token and checks that every other one answers 401 with `JWTAuth`'s challenge.
- Transport layout: `internal/transport/http/handler` implements `oapi.StrictServerInterface` (`handler.go` with the service interfaces it needs, one file per tag, `errors.go` with `MapError`). `internal/transport/http/server` (`server.New`) registers the generated routes on `httpserver.New`. Handlers return the generated success types and plain errors, never the generated error responses, and read the caller with `auth.UserIDFromContext`.
- oapi-codegen only follows cross-file `$ref`s through import mappings to another Go package. To keep each service's generated types self-contained, `task generate` runs `redocly bundle` first and generates from `api/openapi.bundled.yaml`.
- `httpserver.RegisterSpec`, called in each service's `server.New`, serves the service's whole contract as JSON at `GET /openapi.json` on the HTTP port, without a token. It is for developers and their tools (Postman, code generators): it is outside `/v1`, so the gateway must not route to it, and it is not in the contract itself. The spec oapi-codegen embeds (`oapi.GetSpec`) lacks the operations in `exclude-operation-ids`, so a service that has some (`booking-payment`, `chatting`) embeds the bundled file in `api/spec.go` and passes `api.Spec()`. Each service's `TestSpec` compares what it serves with the bundled file.

## Health

- `httpserver.RegisterHealth`, called in each service's `server.New`, serves `GET /health/live` and `GET /health/ready` on the HTTP port, without a token. They are for Kubernetes probes: they are outside `/v1`, so the gateway must not route to them, and they are not in the OpenAPI specs.
- `/health/live` answers 200 while the server answers. It checks nothing else, because a failed liveness probe restarts the pod, and that brings no database back.
- `/health/ready` runs the `httpserver.Check`s that `di.go` passes to `server.New`, and answers 503 with a Problem naming the first one that fails. All six services check Postgres and nothing else. Don't add Kafka or Redis, which the services keep running without, or another service, whose outage would then take its callers out too.
- The checks of one request have 2 seconds together, so a readiness probe needs `timeoutSeconds: 3`; Kubernetes' default is 1.
- Both are left out of request logs, traces and metrics. An outage is logged once when it starts, with the cause, and once when it ends.
- The three services with a gRPC port also answer the standard gRPC health check there.

## gRPC between services

- `user`, `parking-operation` and `booking-payment` serve gRPC on their own port (`grpc_server`, default 50051). `user` only serves; `find-parking` and `chatting` only call. The gateway never routes to these ports.
- **Service tokens.** `sharedgrpc.NewClient` signs a one-minute Ed25519 JWT for each call, with the caller's own key (`service_key`) and the target service as audience. `sharedgrpc.NewServer` checks it against the callers' public keys (`service_callers`), then checks the caller against the RPC's `allowed_callers`. A key speaks only for the service in its ID (`<service>/<n>`). A server refuses to start if an RPC has no `allowed_callers`. Only `grpc.health.v1.Health` needs no token.
- A token says which service calls, never which user: user ids are explicit request fields, and the calling service has already checked them.
- **Server layout:** `internal/transport/grpc/handler` implements the generated server interface (it declares the service interface it needs; `MapError` gives sentinels a gRPC status, and anything unmapped is `INTERNAL` without internal text), and `internal/transport/grpc/server.New` puts it on `sharedgrpc.NewServer`. Handlers read ids with `sharedgrpc.ParseID`. Mocks are in `mocks/grpc`.
- **A handler never calls another service**, or two services could end up calling each other in a loop.
- **Clients** are in the consumer's `internal/api` and take the connection from `di.go`. They turn `NOT_FOUND` into the service's own sentinel, `sharedgrpc.Unavailable` errors into `ErrDependencyUnavailable` (503), and anything else into `ErrInternal`. A call has 2 seconds by default, retries included, and only `UNAVAILABLE` is retried. Connections are made on first use, so services start in any order.
- The request ID goes along with each call, so one request can be followed through every service's logs. Message bodies are never logged: they hold emails and entry codes.

## Events between services

A service tells the others what happened with an event on Kafka, never by calling them.

| Topic | Key | Events | Published by | Read by | Kept |
|---|---|---|---|---|---|
| `parkly.users` | user_id | `UserDeleted` | user | parking-operation, booking-payment, chatting, notification | 7 days |
| `parkly.listings` | parking_id | `ListingChanged`, `ListingDeleted` | parking-operation | find-parking, booking-payment | compacted |
| `parkly.listing-ratings` | parking_id | `ListingRatingChanged` | parking-operation | find-parking | compacted |
| `parkly.booking-counts` | parking_id | `BookingCountChanged` | booking-payment | find-parking, parking-operation | compacted |
| `parkly.bookings` | booking_id | `BookingRequested`, `BookingConfirmed`, `BookingRejected`, `BookingCancelled`, `BookingEnded` | booking-payment | notification | 7 days |
| `parkly.chat-messages` | conversation_id | `MessageSent` | chatting | notification | 1 day |

- **Contracts** are protobuf messages in `protos/parkly/<service>/v1/events.proto`, and each names its topic with the `topic` option (`parkly/events/v1/topic.proto`). A topic with several kinds of events has one wrapper message with a `oneof`. An event never holds an entry code, entry instructions, a password or card details.
- **Topics** are created by `deploy/infra/kafka/create-topics.sh`, not by the services. Add a new topic, or a new reader of one, there: every reader has a dead-letter topic, `<topic>.<service>.dlq`.
- **Publishing.** Events are saved in the service's own `outbox` table in the transaction of the change, so an event goes out exactly when its change is stored. The relay (`outbox.Relay`, run by `app.go`) sends them to Kafka in order and deletes them; one instance of a service sends at a time. While Kafka is down the service keeps working and events wait in the table.
  - `internal/service/events.go` declares `EventPublisher`, with only that service's own methods, and `Transactor`, whose `WithinTx` is `*postgres.DB`'s. `internal/events.Publisher` implements the first: it maps a DTO to the message and calls `outbox.Store.Add`, which fails outside a transaction.
  - Every repository call with the context `WithinTx` gives runs in its transaction, `InTx` included; there are no savepoints. Return every error from inside, and never call Stripe, another service, object storage or Redis there.
- **Reading.** `internal/transport/kafka/handler` declares the service interface it needs and lists its topics in `Subscriptions`. `kafka.Consumer` (the consumer group is the service's name) gives it each event at least once, and in order for each key. So handling an event twice must be harmless.
  - An instance handles one event at a time. To handle more at once, run more instances, up to one per partition (6).
  - An error means "try again" (after 1 to 30 seconds, for as long as it takes), and the events behind it on that partition wait. The instance handles nothing during that pause; between two tries it goes on with its other partitions. An event that can never be handled must be `kafka.Permanent` (`ParseID` and `PermanentIf` help), which puts it on the dead-letter topic; values the database refuses are the easy ones to forget.
  - One try has 15 seconds. Unknown kinds of events are skipped with a warning (`SkipUnknown`), so a new kind can be published before its readers know it.
- **No version check is needed** to apply a listing's events: every write locks the listing's row before its event is saved, one relay sends in that order, and one key always goes to the same partition. Keep it that way. After a crash the last events may come again, in the same order.
- After a crash (not a normal stop), Kafka waits 45 seconds before it gives the dead instance's partitions to another one.
- Payloads are never logged. The request ID and the trace travel with each event to its readers (the outbox keeps the trace in its `traceparent` column).
- Advisory locks of a database: class 1 is booking-payment's lock on a listing's bookings, `(2, 0)` the outbox relay.
- **Tests:** `outboxtest.Saved` returns the event a publisher saved, without a database. Handlers are plain methods to call with a message.

## Logs, traces and metrics

`di.go` calls `logger.New` and `observability.Setup`, and `shared/` does nearly all the rest: a service gets the following without code of its own. The monolith has none of it.

| | Span | Metrics |
|---|---|---|
| HTTP request | `GET /v1/bookings/:booking_id` | `http.server.request.duration`, `http.server.active_requests` |
| gRPC call, both sides | the method | `rpc.server.call.duration`, `rpc.client.call.duration` |
| SQL statement (`otelpgx`) | `SELECT bookings` | `db.client.operation.duration`, `pgxpool.*` |
| Redis command, cache lookup | the command | `parkly.cache.lookups`, pool metrics |
| Kafka message | `send <topic>`, `process <topic>` | `messaging.process.duration`, `parkly.messaging.{consumer.lag,delivery.delay,dead_letters}` |
| Outbox | (part of the trace of the change) | `parkly.outbox.pending`, `parkly.outbox.oldest.age` |
| WebSocket frame | `chat send_message` | `parkly.websocket.{connections,frame.duration,dropped_frames}` |
| Background job | `job refund` | `parkly.job.duration` |
| Outside service (Stripe, Expo, S3, avatars) | `POST api.stripe.com` | `http.client.request.duration` |

- **To look at them locally:** `docker compose up -d jaeger prometheus grafana` in the repository root, then <http://localhost:3000> for the dashboard and <http://localhost:16686> for traces. The configuration is in `deploy/infra/observability`. Prometheus reads `/metrics` on a port of its own: user 9464, parking-operation 9465, booking-payment 9466, find-parking 9467, chatting 9468, notification 9469. The gateway must never route to these ports.
- **One trace follows a change everywhere:** from the request over gRPC, the outbox and Kafka to whatever handles the event. A client's own `traceparent` is only linked, so that nobody outside can choose which requests are recorded. A socket's frames and each run of a job are traces of their own.
- **When you add something:**
  - A client of an outside service gets `http.Client{Transport: observability.ExternalTransport(nil)}`, which doesn't send our trace ids along.
  - A background job wraps each run in `observability.NewJob().Start`.
  - Count what the business cares about in the service layer, with `observability.NewCounter` in `internal/service/metrics.go`, after the change is stored.
  - Pass the context on. Without it, a query is in no trace.
- **Attributes of metrics** have few possible values: a status, a route's pattern, a topic. Never an id, an email, a raw path or an error's text: every value is a time series of its own.
- **Logs** are JSON on stdout (errors on stderr), `console` in a local config. Inside a request or a message take the logger from the context (`logger.FromCtx`): it has the request id, trace id and span id. Return an error or log it, never both. A request has one line, written by `observability.HTTPServer`: info, warn for 4xx, error for 5xx. It has the path without the query string, where sockets carry their token.
- **Never in logs, spans or metrics:** message bodies, event payloads, SQL arguments, tokens, emails, entry codes.
- `OTEL_EXPORTER_OTLP_ENDPOINT` is where traces go (empty: none are recorded), and `OTEL_TRACES_SAMPLER_ARG` the share that is recorded. When the backend is down, spans are dropped with a warning and requests don't wait. `OTEL_RESOURCE_ATTRIBUTES=service.version=<tag>` tells Prometheus and Jaeger which image runs.
- The dashboard's JSON is the source. Change it in Grafana, export it, and commit `deploy/infra/observability/grafana/dashboards/services.json`.

## Patterns to carry over from the monolith

- **Interfaces live where they are used.** Handlers declare the service interface they need; services declare their repository and cache interfaces. Implementations are checked at compile time with `var _ Iface = (*Impl)(nil)`.
- **An interface to another service is named after that service.** Anything that is a gRPC call to another service goes through `UserService`, `ParkingOperationService` or `BookingPaymentService`, never a name for the question it asks (such as `ListingChecker`). Each consumer still declares only the methods it calls. The implementations live in the consumer's `internal/api` package, one file per service it talks to (`user.go`, `parking_operation.go`, `booking_payment.go`, `notification.go`). Don't confuse it with the service's root `api/`, which holds its own OpenAPI contract.
- **Errors move through three layers.** Repositories return sentinels from `repository/errs` (Postgres codes are translated by `shared/storage/postgres.TranslatePostgresErr`; each service's `repository/errs` aliases its sentinels, and a repository checks its own domain constraints, such as an exclusion constraint, before calling it). Services turn them into `*errs.AppError` through `errs.MapRepoError`: `Message` is shown to the client, `Err` is the sentinel used for status mapping, and `ServiceErr` is the internal cause (included in `Error()`, so it gets logged). Handlers return the error unchanged. The service's `handler.MapError` (an `httpserver.ErrorMapper`) turns sentinels into a status and detail, `httpserver.ErrorHandler` writes the Problem, the request's log line has the cause, and anything unmapped is a 500 that never shows internal text.
- **Config loading order.** `cleanenv` reads the YAML file at the `-config` path, `godotenv.Overload()` loads `.env`, environment variables override both, and the result is validated with go-playground/validator (`shared/config.Load[T]`). Fields use `yaml`, `env`, `env-default` and `validate` tags. Each service's `internal/config.Config` embeds the shared blocks (`httpserver.Config`, `postgres.Config`, `auth.VerifierConfig`).
- **DI container.** `internal/app/di.go` builds the logger and closer up front and every other dependency lazily in a getter, and logs the error and exits the process if setup fails (written out in each getter, with no `must` helper). Anything that must be closed is registered with `closer.Add`; the closer closes in reverse order (the background jobs, then the HTTP server, then the gRPC server, then the database, then the telemetry, then the logger). `app.go` runs the outbox relay and the Kafka consumer with `Closer.RunJob`, and the HTTP server, and the gRPC server where there is one, each in its own goroutine, stops on SIGINT/SIGTERM or a server failure, and closes everything within 20 seconds.
- **Caching.** A Redis cache sits next to each Postgres repository. Writes invalidate the affected cache keys, sometimes in another domain's cache. Between services that invalidation is an event.
- **IDs.** The id of a stored row, and of an event, is a UUIDv7 made in Go with `uuid.Must(uuid.NewV7())`: v7 ids grow with time, so inserts go to the end of the primary key's index. The new services' tables have no default for `id`, so an insert must pass it. The monolith keeps its v4 defaults, but its code passes every id too.
  - `Must` is safe here, so no constructor returns an error for it: since Go 1.24 the random reader never returns one, it ends the process. `uuid.New()` is the same `Must` inside.
  - Everything else stays `uuid.New()` (v4). That matters most for secrets: a v7 id shows when it was made, so never use one as a token.
  - Rows from before the change keep their v4 ids. Both kinds can be in one column, so never read an id's time or sort by id instead of `created_at`.
  - Never shorten an id to its first characters: ids made close together share them. Use the last ones.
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

Decisions recorded in the config: `ireturn` allows the generated `...ResponseObject` interfaces, `errname` skips `internal/service/errs` (the `ErrorXxx` sentinels sit next to `ErrXxx(...)` constructors), `exhaustruct` allows empty structs in returns, `gomoddirectives` allows the local `replace` of `shared` and `protos`, and `errcheck` ignores `Rollback` and `Sync`.

## CI

`.github/workflows/backend-ci.yml` runs on every pull request and on every push to `dev`, `staging` and `main`. A pull request only runs the jobs it touches (`.github/scripts/find-changes.sh`). New modules and services are found by their `go.mod` and `Dockerfile`, so they don't have to be added anywhere.

- **Go**, for each module with `GOWORK=off`: `go mod tidy -diff`, build, tests with the race detector, lint. In `backend/` and `shared/`, which have old lint issues, only the lines a change touches are linted. When `shared/` is clean, take it off that list.
- **Generated code**: lints the OpenAPI specs, runs every `task generate` and fails if a file changes. A new `protoc` version goes into the workflow too.
- **Image**: builds each service's image, then `.github/scripts/smoke-test-image.sh` starts it against a real Postgres and Redis. It has to apply its migrations, become ready and stop cleanly. The script also runs locally. The monolith's image is only built.
- **Workflows**: `actionlint` and ShellCheck.

The job `Backend` sums them up. It and `Frontend` (`frontend-ci.yml`) are the only checks a branch protection rule should require.

## Releases

All services are released together, under one version for the whole repository. `.github/workflows/release.yml` is started by hand (Actions > Release > Run workflow): on `main` for a release such as `v1.2.0`, on `staging` for a release candidate such as `v1.2.0-rc.1`. Its dry run only shows the next version and its notes.

- **Version.** `version.yml` runs semantic-release, which picks the version from the commit messages: a breaking change (`feat!: ...`, or a `BREAKING CHANGE:` footer) makes a major version, `feat` a minor one, `fix`, `perf` and `revert` a patch. If there are only other types since the last release, there is nothing to release. Never create a version tag by hand. The setup and its locked dependencies are in `.github/release/`.
- **Images.** They go to `ghcr.io/estmaxime/parkly/<service>`, first tagged with the commit. Once the release exists, those same images get its version. They run on amd64 and arm64, the monolith's only on amd64.
- **Conditions.** `Backend CI` and `Frontend CI` must have passed for the push of that commit.
- After a release from `main`, merge `main` back into `staging`. Otherwise the next release candidate is numbered from the old version.

The mobile app isn't part of this: its version is set in `frontend/app.json`.

## Docker

- Each new service has its own `Dockerfile`, and all six are the same but for the name and the ports. Change them together. They are built from `services/`, because they need `shared/` and `protos/`: `docker build -f user/Dockerfile -t parkly/user .`. The monolith is built from `backend/`.
- The final image is distroless: a static binary, the migrations, CA certificates and time zones, with no shell. It runs as user 65532, root owns `/app`, and all six run with a read-only root filesystem and no capabilities.
- **There is no configuration in an image.** The example files hold default passwords, and `user` creates an admin account from its config at startup. Mount the config at `/app/configs/config.yaml` and the keys it names at `/app/configs/keys`, and pass secrets as environment variables. Without a config file the service stops.
- There is no `HEALTHCHECK`: Kubernetes ignores it, and the image has nothing to run one with. Use the endpoints above.
- Base images are pinned by digest, so they get no security fixes until the digest is changed. `docker buildx imagetools inspect <image>:<tag>` prints the current one. The Go version in the tag has to match `go.mod`.
- `services/.dockerignore` keeps secrets out of the build as well: `.env*`, everything under `configs/`, `*.pem` and `*.key`. It also leaves out tests and docs, so changing those doesn't rebuild an image.
