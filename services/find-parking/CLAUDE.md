# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Find-parking service: read-only search over published listings (`GET /parkings`, the "explore" screen). Shared Go conventions are in `../CLAUDE.md`.

## Scope

- Search near a point, with a radius in meters, using PostGIS `ST_DWithin`. Filters: free text, `vehicle_type`, `spot_type`, price range, and an availability window (`start_time` / `end_time`). Sorting by price, distance or `created_at`. Limit/offset paging.
- This service owns no listings. It keeps its own small index table (location plus the fields it filters and sorts on). Kafka events from parking-operation keep that table up to date. Full details come from parking-operation over gRPC.
- Tables (`db/migrations/000001_initial_schema`): `explore_parkings` holds the fields of the explore result (`ExploreParking` in the monolith) plus every field search filters or sorts on. The location is written only as a `geography(Point, 4326)`, so `ST_DWithin` and `ST_Distance` use its GIST index without a cast; `latitude` and `longitude` are columns generated from it, so they always match the point and the consumer never writes them. Upserts apply only when the event's `updated_at` is newer than the stored one. A deleted listing keeps its row with `deleted_at` set (a tombstone), search filters on `deleted_at is null`, and the indexes are partial on it. Upserts never clear `deleted_at`, so a late or replayed listing event can't put a deleted listing back on the map. `parking_stats` holds the rating average and count, the five review perks and the booking count per listing.

## Code to take over from `../backend`

`ParkingService.ExploreList` in `internal/application/parking.go`; `ListExploreParking`, `listExploreBuilder` and `buildListFilter` in `internal/infrastructure/repository/postgres/parking.go`; the `explore_parking` DTOs in `application/dto`, `repository/postgres/dto`, `transport/.../dto/request/parking.go` and `dto/response`; and the explore-list cache in `repository/redis/parking.go`. `internal/domain/` already holds the value objects search works with: `Location`, `ParkingRate`, `ParkingPerks`, `SpotType`, `VehicleSize`, `ParkingID`, and their errors. There is no aggregate: the full listing stays in parking-operation.

## Crossing service boundaries

- Deletion: parking-operation publishes a "parking deleted" event whenever a listing is deleted, whether by its owner, by an admin, or because the owner's account was deleted. The consumer sets `deleted_at` on that row. find-parking doesn't listen to the user service's "user deleted" event: `explore_parkings` has no `owner_id`, and which listings go away with an account is parking-operation's decision. This needs all of a listing's events on one topic keyed by `parking_id`, so its delete is never handled before its create.
- Availability: the monolith asks the booking repository (`ParkingAvailabilityRepository`) which parkings are booked during the window and leaves them out (`ExcludedParkingIDs`). That data now belongs to booking-payment.
- Explore results also show average rating, review perks and total bookings, which the monolith gets by joining `reviews` and `bookings`. They are kept in `parking_stats` (decided), not fetched per request: parking-operation publishes a listing's recomputed review aggregate after every review change, and booking-payment publishes its recomputed booking count after every booking change. Both send absolute values keyed by `parking_id`, never +1/-1, so a redelivered or replayed event can't make the figures drift. The explore query left joins `parking_stats` and reads a missing row as zeros.

## State

Skeleton only: `cmd/main.go` just logs. There is no `go.mod` yet.
