# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Parking-operation service: the source of truth for parking listings, their photos and their reviews. Shared Go conventions are in `../CLAUDE.md`.

## Scope

- Owner listing management: create; list own listings with stats; update any part of a listing with one `PATCH`; soft delete; admin delete. Also the public `GET /v1/parkings/{parking_id}` detail page. Publish and unpublish are planned, but the domain has no published state yet, so they aren't in the spec.
- Parking photos: direct upload, or a pre-signed S3 upload URL followed by a confirm call; edit metadata, reorder, delete.
- Reviews: create, get, list by parking, delete.
- Tables it owns: `parkings` (PostGIS `location_point`), `parking_photos`, `photos` (parking photos only; avatars are columns on the user service's `users`), and `reviews`.

## Code to take over from `../backend`

`internal/application/{parking,parking_photo,review}.go`, the `handler/`, `repository/postgres/` and `repository/redis/` files with the same names, and `pkg/storage/object/s3`. `internal/domain/` already holds the `Parking`, `ParkingPhoto` and `Review` aggregates, the value objects (`AccessRules`, `ParkingRate`, `ParkingPerks`, `Location`, `Photo`, `SpotType`, `VehicleSize`), the parking, review and user IDs, the parking, photo and review errors. Roles, `JWTAuth` and `RequireRole` come from `shared/auth`.

## HTTP API

`api/openapi.yaml` is the contract; `task generate` and `task api-lint` work as described in `../CLAUDE.md`. Differences from the monolith's routes:

- **Ownership is checked in the service, in one place.** Every endpoint that changes a listing or its photos is owner-or-admin only and returns 403 otherwise. The monolith checked this for listings (`ParkingService.ownerParking`), but its photo endpoints (`handler/parking_photo.go`, `ParkingPhotoService`) never looked at the caller, so anyone signed in could add, delete or reorder photos on any listing. Its `DELETE /reviews/:id` let anyone delete any review; now only the author or an admin can.
- **The entry code is only for people who need it.** The monolith's public `GET /api/parkings/:id` returned `entry_code` to anyone, even without signing in. `GET /v1/parkings/{parking_id}` is still public, but takes an optional access token: `rules.entry_code` is filled only for the listing's owner, an admin, or a driver whose booking at the listing is `active`, and is `null` for everyone else. There is no separate rules endpoint. `shared/auth` only has `JWTAuth`, which rejects requests without a token, so this operation needs an optional variant that sets the caller when a valid token is sent and still returns 401 for an invalid one.
- **One update endpoint.** The monolith's four `PATCH /parkings/owner/:id/{details,location,pricing,rules}` are one `PATCH /v1/parkings/{parking_id}` that returns the updated `Parking`. Everything in the body is optional: `location` is replaced whole (address and coordinates change together), while `pricing` and `rules` change field by field, so the app's pricing and rules screens send only their own part.
- **Owner routes:** `/parkings/owner/...` became `/v1/parkings/{parking_id}/...` for single listings and `GET /v1/parkings/mine` for the owner's list. That list returns full `Parking` objects with stats; the monolith's separate short and full lists are merged.
- **Listing shape:** `location`, `pricing` and `rules` are nested objects that match the update request and the domain value objects. The owner is only `owner_id`; the app gets the name and avatar from the user service, so this service doesn't join on `users`.
- **Photos:** single and bulk upload are one endpoint (`images`, 1 to 10 files). The photo id moved from request bodies into the path, so `DELETE` has no body. Download URLs moved from `/parking-photos/:photo_id/...` to `/v1/parkings/{parking_id}/photos/{photo_id}/...`.
- **Reviews:** created at `POST /v1/parkings/{parking_id}/reviews` (no `parking_id` in the body), listed with paging, and the five booleans are grouped as `tags`. `review_text` is capped at 2000 characters (the monolith had no limit).

Open questions, not decided:
- Should creating a listing need the `parking_owner` role? The monolith lets any signed-in user create one.
- Should only drivers with a finished booking at the listing be able to review it? The monolith lets anyone signed in review any listing once.

## Crossing service boundaries (decided)

- Every listing change is published to Kafka so find-parking can keep its search index up to date. Search itself is not done here. A listing's events, deletion included, go to one topic keyed by `parking_id`, so consumers see them in order.
- On the user service's "user deleted" event, soft-delete all of that owner's listings and publish "parking deleted" for each, the same event as when an owner or admin deletes a listing. That event is how find-parking takes them off the map. This happens for every deleted account, whoever deleted it: there is no option to keep the listings (decided). The monolith does the same in `UserRepository.DeleteCascade`, which also soft-deletes the bookings on those listings.
- `GET /v1/parkings/{parking_id}` asks booking-payment over gRPC whether the caller has an `active` booking at the listing, to decide whether to fill in the entry code. Only ask when the caller is signed in and is neither the owner nor an admin.
- find-parking and booking-payment get full listing details from this service over gRPC. In the monolith, `BookingService` reads parkings directly through `ParkingReader`.
- The owner's full listing view and the explore results include booking counts and review stats. The monolith computes these with SQL joins on `bookings` and `reviews` (`repository/postgres/parking.go`). Booking counts now live in booking-payment, so they have to come from events or a gRPC call.
- After every review change, publish the listing's recomputed review aggregate (average rating, count, the five review perks) for find-parking's `parking_stats`.

## State

`cmd/main.go` just logs. The domain types and the generated API code (`internal/transport/http/oapi`) exist; there is no handler, service or repository yet.
