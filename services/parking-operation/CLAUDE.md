# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Parking-operation service: the source of truth for parking listings, their photos and their reviews. Shared Go conventions are in `../CLAUDE.md`.

## Scope

- Listings: create (`createParking`), list the caller's own with stats (`listMyParkings`, paged), the public detail page (`getParking`), one partial `PATCH` for every part of a listing (`updateParking`), soft delete (`deleteParking`), and the admin count and delete (`countParkings`, `adminDeleteParking`). Publish and unpublish are planned, but the domain has no published state yet, so they aren't in the spec.
- Photos: direct upload of 1 to 10 images in one multipart request, or a pre-signed S3 upload URL followed by a confirm call; set the cover or move one photo, reorder all of them, delete, and download (pre-signed URL or streamed file). A listing holds at most 10 photos; the first one is the cover.
- Reviews: create (one per user and listing), get, list by listing (paged), delete (author or admin).
- Tables it owns: `parkings` (PostGIS `location_point`), `photos` (parking photos only; avatars are columns on the user service's `users`), `parking_photos`, `reviews`, `parking_booking_counts` (`total_bookings` per listing, written from booking-payment's events), and `outbox` (events waiting to be sent, see `../CLAUDE.md`).

Open questions, not decided:
- Should creating a listing need the `parking_owner` role? The monolith lets any signed-in user create one, and so does this service.
- Should only drivers with a finished booking at the listing be able to review it? The monolith lets anyone signed in review any listing once, and so does this service.

## Layout

- `internal/transport/http/handler`: implements `oapi.StrictServerInterface`. `handler.go` declares the `ListingService`, `PhotoService` and `ReviewService` it needs; one file per spec tag (`listings.go`, `photos.go`, `reviews.go`, `admin.go`); `convert.go` maps between the generated types and the service DTOs; `errors.go` holds `MapError` and the caller helpers (`callerID`, `caller`, `optionalCaller`).
- `internal/transport/http/server`: `server.New` puts the generated routes on `shared/httpserver`. `server_test.go` tests every operation through real HTTP requests with mocked services (`mocks/handler`), plus `TestAccess`.
- `internal/service`: `ParkingService`, `ParkingPhotoService`, `ReviewService`, each declaring the repository and cache interfaces it uses (mocks in `mocks/repository`). `ownership.go` holds `Caller` and the one ownership check, `authorizeParkingOwner`, used by every write (403 `ErrorNotOwner`). `parking_update.go` merges a partial update. `errs/` holds `AppError`, the sentinels and `MapRepoError`; `dto/` the service inputs and outputs.
- `internal/repository/postgres`: the three Postgres repositories (with `dto/` rows). `errs/` holds the repository sentinels, aliasing `shared/storage/postgres.TranslatePostgresErr`'s.
- `internal/repository/redis`: caches for single listings (entry code included; the service decides who sees it), single photos and each listing's photo list, and single reviews.
- Photo bucket: `shared/storage/s3` (`*s3.S3Client`, configured by the shared `s3.Config`) writes objects and pre-signs links; the service sees it as `PhotoObjectStore`. The shared client can't read objects, so `internal/storage/objects.Reader` (`PhotoObjectReader`, copied from the user service) does: it pre-signs a download link and fetches it with plain HTTP (`Exists` asks for the first byte only). Delete it once the shared client can read objects.
- `internal/api`: clients of other services, one file per service. `booking_payment.go` and `user.go` hold the gRPC clients behind `BookingPaymentService` and `UserService` (see Crossing service boundaries).
- `internal/events`: `Publisher` turns the service's changes into the messages of `../protos` and saves them in the outbox. `internal/service/events.go` declares it (`EventPublisher`) with `Transactor`, and holds `listingPublisher`, the one place that reads a listing back and publishes it. `internal/protoconv` holds the conversions the events share with the gRPC server.
- `internal/transport/kafka/handler`: handles the events of the other services.
- `internal/transport/grpc`: the gRPC server for the other services (`GetParking`, called by booking-payment). It is answered by `internal/service/parking_for_services.go`, which never calls another service.
- `internal/config`: `Config` (`http_server`, `grpc_server`, `service_callers`, `service_key`, `user_service`, `booking_payment`, `db`, `redis`, `kafka`, `auth`, `s3`), loaded by `shared/config.Load[T]`. `internal/app`: `di.go` and `app.go`. `cmd/main.go` takes `-config` (default `configs/config.yaml`).

## HTTP API

- `api/openapi.yaml` is the contract, written by hand. Change it first, then run `task generate`, which bundles it into `api/openapi.bundled.yaml` and writes `internal/transport/http/oapi/oapi.gen.go`. Commit both generated files and never edit them. `task api-lint` checks the spec. Both tasks need Node (`npx`).
- Auth and request validation come from the spec through `httpserver.OperationMiddlewares` (see `../CLAUDE.md`). Only `getParking` runs without a token; `TestAccess` fails if another operation becomes callable without one. The validator doesn't read multipart bodies, so `uploadParkingPhotos` checks its images itself (1 to 10 parts named `images`, each with a `Content-Type`).
- `handler.MapError` follows the monolith's `mapError`: validation and domain errors are 400, `ErrorNotOwner` 403, not found 404, conflicts 409 (a full photo list is 409, as the spec says; the monolith used 400), `ErrorDependencyUnavailable` 503, and anything else a 500 that shows no internal text. Every error is `application/problem+json`.
- **Ownership is checked in the service, in one place.** Every operation that changes a listing or its photos is owner-or-admin only and returns 403 otherwise; the monolith's photo endpoints never looked at the caller. A review can be deleted by its author or an admin only; the monolith let anyone delete any review.
- **The entry code is only for people who need it.** `getParking` takes an optional token: `rules.entry_code` is filled for the listing's owner, an admin, or a driver whose booking at the listing is `active`, and is `null` for everyone else, anonymous callers included. Hiding it works on a copy, so cached listings keep it.
- **One update endpoint.** `PATCH /v1/parkings/{parking_id}` replaces the monolith's four `PATCH /parkings/owner/:id/{details,location,pricing,rules}`. `ParkingService.UpdateParking` locks the row (`SELECT ... FOR UPDATE`), merges the body into the stored listing, validates the result as a whole and writes it, in one transaction. `location` is replaced whole; `pricing` and `rules` change field by field. The generated type can't tell a `null` `description` from a missing one, so both leave it unchanged; an empty string clears it (the same for `rules.entry_instructions`). A Postgres deadlock is a 409 that is safe to retry.
- **Listing shape:** the owner is only `owner_id` (the app gets names and avatars from the user service). `rating.average` is `null` while there are no reviews. `photo_ids` lists the cover first, then the other photos in display order (making a photo the cover doesn't move it). Rates are decimal numbers in the listing's currency (not the shared `Money` schema).
- **Photos:** a photo of another listing is 404 under this listing's URL. `is_cover: false` is rejected (a listing always has a cover); setting a cover demotes the old one. Moving a photo with `sort_order` shifts the ones in between and renumbers from 1; reordering all photos makes the first one the cover. Deleting the cover makes the first remaining photo the cover; the deletion and the renumbering succeed or fail together. Confirming checks that the object exists in the bucket (404 if nothing was uploaded, 409 if already confirmed). Uploaded objects of a failed or abandoned upload are left for the bucket's lifecycle rules.
- **Reviews:** created at `POST /v1/parkings/{parking_id}/reviews`, listed newest first with paging; `review_text` is capped at 2000 characters.

## Crossing service boundaries (decided)

- `getParking` asks booking-payment over gRPC whether the caller has an `active` booking at the listing, only when the caller is signed in, is neither the owner nor an admin, and the listing has an entry code. If booking-payment can't be asked, the code is hidden and the read still succeeds (logged as a warning, never a 503).
- `owner_id` is a user service id with no foreign key. Before creating a listing, the service calls the user service's `UserExists`: a deleted account whose token still works is a 401 (`ErrorOwnerNotFound`), and an unavailable user service a 503. Nothing is stored in either case.
- Every listing change is published to `parkly.listings` so find-parking can keep its search index up to date: `ListingChanged` with the whole listing (never its access rules) after a create, an update and every photo change, and `ListingDeleted` with the reason. Search itself is not done here. The key is `parking_id`, so consumers see a listing's events in order. That order is the order of the changes because every write locks the listing's row before its event is saved: keep it that way.
- On `UserDeleted` (`parkly.users`), all of that owner's listings are soft-deleted (`ParkingService.DeleteOwnerListings`) and `ListingDeleted` is published for each, the same event as when an owner or admin deletes a listing. This happens for every deleted account; there is no option to keep the listings.
- booking-payment gets a listing's details from this service over gRPC (`GetParking`), entry code included. In the monolith, `BookingService` reads parkings directly through `ParkingReader`.
- `total_bookings` comes from `parking_booking_counts`, kept up to date from booking-payment's `BookingCountChanged` (`parkly.booking-counts`). Counts of unknown listings are ignored.
- After every review change, `ListingRatingChanged` (`parkly.listing-ratings`) carries the listing's recomputed review aggregate (average rating, count, the five review tags) for find-parking's `parking_stats`. Nothing is locked for it: two reviews at the same moment can leave it one behind until the next review (accepted).

## State

- The HTTP API works end to end: it was run against a local PostGIS and Redis with migrations applied and dev tokens for an owner, a second owner, a driver and an admin, and checked with curl (entry code per caller, partial `PATCH`, 400 from the validator and the domain, 401, 403, 404, 409, every error as `application/problem+json`). The photo operations were run through the shared S3 client against a local fake S3 (direct and pre-signed uploads, confirm, both downloads, cover, order, delete, the 10-photo limit); against R2 itself they are untested.
- The gRPC server and both clients were run together with the other four services.
- `configs/config.example.yaml` and `.env.example` list every setting. Copy them to `configs/config.yaml` and `.env`. `auth.public_key_files` must point at the user service's Ed25519 public key(s); `s3` at the photo bucket, which is Cloudflare R2 for now. The example config notes three quirks of the shared S3 client on R2, to be fixed in `shared/`: `token_value` must be non-empty though unused, `endpoint` must be set, and `force_path_style` is ignored.
