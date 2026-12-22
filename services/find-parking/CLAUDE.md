# CLAUDE.md

Find-parking service: search over published listings (`GET /v1/search/parkings`, the explore screen and map). Shared Go conventions are in `../CLAUDE.md`.

## Scope

- Search near a point, with a radius in meters, using PostGIS `ST_DWithin`. Filters: free text (`q`), `spot_type`, `vehicle_size`, hourly price range, and an availability window (`start_time` / `end_time`). Sorting by distance, price, rating or `created_at`, with the id as the last sort key so pages never overlap. Limit/offset paging.
- This service owns no listings. It keeps its own small index table (location plus the fields it filters and sorts on). Kafka events from parking-operation keep that table up to date. Full details come from parking-operation.
- Tables (`db/migrations/000001_initial_schema`): `explore_parkings` holds the fields of the explore result plus every field search filters or sorts on. The location is written only as a `geography(Point, 4326)`, so `ST_DWithin` and `ST_Distance` use its GIST index without a cast; `latitude` and `longitude` are columns generated from it, so they always match the point and the consumer never writes them. Upserts replace the row without comparing `updated_at`: a listing's events arrive in the order they happened, so the last one applied is the latest (decided). A deleted listing keeps its row with `deleted_at` set (a tombstone), search filters on `deleted_at is null`, and the indexes are partial on it. Upserts never clear `deleted_at`, so a late or replayed listing event can't put a deleted listing back on the map. `parking_stats` holds the rating average and count, the five review perks and the booking count per listing.
- `idx_explore_parkings_hourly_price` indexes the hourly price, `coalesce(hourly_rate, daily_rate / 24)`. The repository's `hourlyPriceSQL` must stay the same expression, or Postgres can't use the index. The price filters use it; for `sort_by=price` the planner can use it but usually prefers the location index and a top-N sort, which is fine at a 50 km radius.

## Layout

- `internal/transport/http/handler`: implements `oapi.StrictServerInterface`. `handler.go` declares the `SearchService` it needs, `search.go` holds the operation, `convert.go` turns the query parameters into `dto.SearchQuery` and results into the response, and `errors.go` holds `MapError`.
- `internal/transport/http/server`: `server.New` puts the generated routes on `shared/httpserver` with the request validator derived from the spec. It has no token verifier and fails if an operation stops being public (see HTTP API). `server_test.go` tests the API through real HTTP requests, with a mocked `SearchService` (`mocks/handler`), and once with the real service and gRPC client while booking-payment is down.
- `internal/service`: `SearchService.Search` and `IndexService` (`index.go`, called only by the event handlers), plus the interfaces they need: `SearchRepository`, `BookingPaymentService` and `IndexRepository` (mocked in `mocks/repository`). `dto/` holds `SearchQuery`, `ParkingSummary`, `Listing` and `Rating`; `errs/` holds `AppError` and the sentinels `ErrorInvalidInput`, `ErrorDependencyUnavailable` and `ErrorInternal`.
- `internal/transport/kafka/handler`: handles the events the index is built from (see Crossing service boundaries). `convert.go` turns a listing's event into `dto.Listing`.
- `internal/repository/postgres`: `IndexRepository` (`index.go`) writes the index with plain upserts. `SearchRepository` builds the search with squirrel over `explore_parkings` left joined with `parking_stats`. It reads a missing stats row as zeros, and a listing with no reviews gets a null average. It returns no sentinels: any failure of a search is internal. There is no Redis cache: every search depends on its point and on what is booked right now, so there's no shared page worth caching.
- `internal/api`: clients of other services, one file per service. `booking_payment.go` holds the gRPC client behind `BookingPaymentService` (see Crossing service boundaries).
- `internal/domain/entity`: the value objects of a result (`SpotType`, `VehicleSize`, `Location`, `ParkingRate`, `ParkingPerks`), with no validation: parking-operation validated them before publishing. There is no aggregate.
- `internal/config`: `Config` (`http_server`, `service_key`, `booking_payment`, `db`, `kafka`; no `auth`), loaded by `shared/config.Load[T]`. `internal/app`: `di.go` and `app.go`. `cmd/main.go` takes `-config` (default `configs/config.yaml`).
- `db/seeds/001_explore_parkings.sql`: seven listings around central Kyiv for local runs (see State).

## HTTP API

`api/openapi.yaml` is the contract, written by hand; `task generate` and `task api-lint` work as described in `../CLAUDE.md`. It has one operation, `searchParkings`, which is public (`security: []`). Because of that the service has no auth config and no verifier: `server.New` refuses a spec in which any operation takes a token. Adding one means adding `auth.VerifierConfig` to `Config` and passing a verifier, as notification does. `TestAccess` pins `searchParkings` as the only operation callable without a token.

Differences from the monolith's `GET /api/parkings`:

- **Path:** `/v1/parkings` belongs to parking-operation, so search lives under `/v1/search`.
- **Result shape:** each item is a `ParkingSummary` with `location`, `pricing` and `rating` nested as in parking-operation's `Parking`, plus `spot_type`, `max_vehicle_size`, `review_tags`, `total_bookings`, `cover_photo_id` and `distance_m`, in whole meters (the monolith sent `distance_km`). The schemas copied from parking-operation are marked in the spec; change both specs together. The index allows a null `address`, but parking-operation always sends one, so the spec requires it and a null reads as `""`.
- **List filters:** `vehicle_type` became `vehicle_size`. It and `spot_type` take comma-separated lists. The app already sends several vehicle types joined by commas, which the monolith rejected because it accepted one value.
- **Price:** `min_hourly_price`/`max_hourly_price` and `sort_by=price` use the hourly rate, or the daily rate ÷ 24 when there is no hourly rate. That's the rule bookings are priced with. The monolith compared `hourly_rate` only, so a price filter dropped every daily-only listing.
- **Free text:** `q` (capped at 100 characters) is matched with `ILIKE` against the title, description and address, with `%`, `_` and `\` escaped so they match literally. The monolith passed them through as wildcards.
- **Limits:** `radius_m` defaults to 1200 (the app's default) and is capped at 50 km; the monolith searched everywhere when no radius was sent. Paging uses the shared `Limit` (default 20, max 100); the monolith defaulted to 50 with no maximum. The request validator writes every query default into the request before the generated binder reads it (`TestValidatorFillsDefaults` checks this); `convert.go` applies the same defaults only for a request that reaches the handler without the validator.
- `sort_by=rating` works; the monolith accepted it but sorted by `created_at`. Listings without reviews come last in both directions.
- `start_time` and `end_time` come together or not at all, and the end must be after the start (400 otherwise, from the service: OpenAPI 3.0 can't express either rule). Without them, listings booked right now are left out, as before.
- Dropped: the `owner_id` filter, which the app doesn't use. `query` became `q`.
- `MapError`: `ErrorInvalidInput` is 400 and `ErrorDependencyUnavailable` is 503, both with the `AppError` message; anything else is a 500 that shows no internal text. The spec lists no 503: it falls under the `default` response.

## Crossing service boundaries

- **Availability (booking-payment, synchronous):** search leaves out the listings booked during the window, or booked right now without one. Bookings belong to booking-payment, so `SearchService` asks `BookingPaymentService` over gRPC (`GetBookedParkingIds`). When it is unavailable:
  - a search with `start_time`/`end_time` answers 503;
  - a search without them still answers, but listings booked right now are not left out, and each such search logs a warning. Leaving them out is best effort by design: an outage of booking-payment must not take the map down.
- **Listing index (`parkly.listings`, from parking-operation):** `ListingChanged` carries the whole listing after it was created or changed, its cover photo included, and `ListingDeleted` comes whenever a listing is deleted, whether by its owner, by an admin, or because the owner's account was deleted. The consumer upserts the row, or sets `deleted_at` on it. A listing without coordinates is skipped, because search is by distance. A spot type or vehicle size this service doesn't know, or values the index refuses, put the event on `parkly.listings.find-parking.dlq`. find-parking doesn't listen to the user service's "user deleted" event: `explore_parkings` has no `owner_id`, and which listings go away with an account is parking-operation's decision. All of a listing's events are on one topic keyed by `parking_id`, so its delete is never handled before its create. The topic is compacted: a new index can be built by reading it from the start.
- **Stats (`parkly.listing-ratings` from parking-operation, `parkly.booking-counts` from booking-payment):** average rating, review perks and total bookings are kept in `parking_stats` (decided), not fetched per request. parking-operation publishes a listing's recomputed review aggregate after every review change, and booking-payment publishes its recomputed booking count after every booking change. Both send absolute values keyed by `parking_id`, never +1/-1, so a redelivered or replayed event can't make the figures drift. They can arrive before the listing itself, so `parking_stats` has no foreign key.

## State

- The HTTP API works end to end against a local PostGIS with migrations and seeds applied: every filter, every sort in both directions, distances (checked against a haversine), the validator's 400s, 400 for a one-sided or reversed window, 503 for a window, 404 and 405, all errors as `application/problem+json`.
- The Kafka consumers fill the index. To try search without the other services, start the service once (it applies the migrations), then load the seed:
  `psql "postgres://parkly:change-me@localhost:5432/find_parking" -f db/seeds/001_explore_parkings.sql`. Its header lists each listing's type, size, hourly price, rating and distance from the spec's example point (50.4501, 30.5234). Re-running it changes nothing.
- Searching by time window was run against booking-payment itself over gRPC: a booked listing is left out, and back right after its booking ends.
- `configs/config.example.yaml` and `.env.example` list every setting. Copy them to `configs/config.yaml` and `.env`.
