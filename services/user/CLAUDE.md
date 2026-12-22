# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

User service: identity, authentication and profiles. Shared Go conventions are in `../CLAUDE.md`.

## Scope

- Register, login, Google sign-in, refresh, logout (`/v1/auth/*`); the signed-in user's profile, name, role, avatar and account deletion (`/v1/users/me/*`); other users' public profile and avatar URL (`/v1/users/{user_id}/*`); admin user list, count and delete (`/v1/admin/users/*`); creating the admin account at startup.
- Tables it owns: `users`, `sessions` (refresh tokens), `oauth_providers`. The avatar is two nullable columns on `users`, `avatar_storage_key` and `avatar_content_type`, set or cleared together. There is no `photos` table.
- Issues the access tokens every other service checks, with `auth.Signer` from `shared/auth` (Ed25519). Only this service holds the private key; the others verify with the public key. The monolith still signs with HS256 and a shared `signing_key`, so its tokens don't work in the new services.

## Code to take over from `../backend`

`internal/application/user.go`, `GenerateRefreshToken` from `internal/infrastructure/token/` (access tokens and the JWT and role middleware are already in `shared/auth`), `internal/transport/http-server/handler/{user,oauth}.go`, `repository/postgres/{user,refresh_token,oauth_provider}.go`, `repository/redis/user.go`, `pkg/hasher`, `pkg/oauth`, and `pkg/storage/object/s3` for avatars. `internal/oauth/config.go` is already copied from `pkg/oauth`. `internal/domain/` already holds `User` (with the avatar fields), `Session`, `UserRole` with its parser, `UserID`, and the user and avatar errors.

## HTTP API

`api/openapi.yaml` is the contract; `task generate` and `task api-lint` work as described in `../CLAUDE.md`. Differences from the monolith's routes:

- Everything the user does to their own account is under `/v1/users/me`, and the user id comes from the access token. The monolith's `PATCH /users/:id/name` and `PATCH /users/:id/role` never compared `:id` with the token, so any signed-in user could rename anyone or change their role.
- `GET /v1/users/{user_id}` returns `UserProfile` (no email). The full `User` (with email) is only for `GET /v1/users/me` and the admin list. `stripe_customer_id` is in neither.
- `User` and `UserProfile` say whether there is an avatar with `has_avatar`, instead of the monolith's `photo_id`. Clients fetch the image through the avatar endpoints; storage keys never leave the service.
- Name changes are `PATCH /v1/users/me` with optional `firstname`/`lastname`, and it returns the updated `User`.
- Google sign-in moved from `/oauth/google` to `/v1/auth/google`. `GET /users/:id/avatar/file` became `GET /v1/users/me/avatar`.
- The role is a JWT claim, so after `PUT /v1/users/me/role` the app must call `/v1/auth/refresh` to get a token with the new role.

## Crossing service boundaries

- Account deletion currently runs `UserRepository.DeleteCascade`, which removes the user's parkings and bookings in one SQL transaction and then clears the parking and booking caches. Split up, this becomes a "user deleted" event that parking-operation, booking-payment, chatting and notification handle on their own. parking-operation deletes all of the user's listings, whoever deleted the account, and its "parking deleted" events take them out of find-parking's search. None of this is optional (decided): for a self-delete and an admin delete alike, the monolith deletes the user's listings and all bookings they made or that are on those listings, and first cancels and refunds the ones that aren't over yet (`UserService.DeleteUser`).
- `users.stripe_customer_id` moved to booking-payment's `stripe_customers` table (`UserPaymentRepository.UpdateStripeID`). Don't carry it into this service's schema.
- booking-payment (`BookingUserReader`) and chatting (whether a recipient exists, caller display names) read users. Expose these lookups over gRPC.

## State

`cmd/main.go` just logs. The domain types and the generated API code (`internal/transport/http/oapi`) exist; there is no handler, service or repository yet.
