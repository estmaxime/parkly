# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Find-parking service: read-only search over published listings (`GET /parkings`, the "explore" screen). Shared Go conventions are in `../CLAUDE.md`.

## Scope

- Search near a point, with a radius in meters, using PostGIS `ST_DWithin`. Filters: free text, `vehicle_type`, `spot_type`, price range, and an availability window (`start_time` / `end_time`). Sorting by price, distance or `created_at`. Limit/offset paging.
- This service owns no listings. It keeps its own small index table (location plus the fields it filters and sorts on). Kafka events from parking-operation keep that table up to date. Full details come from parking-operation over gRPC.
- Not settled: exactly which listing fields the index stores. Every field that search filters or sorts on has to be in it.

## Code to take over from `../backend`

`ParkingService.ExploreList` in `internal/application/parking.go`; `ListExploreParking`, `listExploreBuilder` and `buildListFilter` in `internal/infrastructure/repository/postgres/parking.go`; the `explore_parking` DTOs in `application/dto`, `repository/postgres/dto`, `transport/.../dto/request/parking.go` and `dto/response`; and the explore-list cache in `repository/redis/parking.go`. `internal/domain/` already holds the value objects search works with: `Location`, `ParkingRate`, `ParkingPerks`, `SpotType`, `VehicleSize`, `ParkingID`, and their errors. There is no aggregate: the full listing stays in parking-operation.

## Crossing service boundaries

- Availability: the monolith asks the booking repository (`ParkingAvailabilityRepository`) which parkings are booked during the window and leaves them out (`ExcludedParkingIDs`). That data now belongs to booking-payment.
- Explore results also show average rating, review flags and total bookings, which the monolith gets by joining `reviews` and `bookings`. Either those values arrive through events or they are dropped from the results.

## State

Skeleton only: `cmd/main.go` just logs. There is no `go.mod` yet.
