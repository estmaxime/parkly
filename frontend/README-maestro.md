# Maestro E2E Testing - Parkly Frontend

This document describes how E2E tests work for the frontend using [Maestro](https://maestro.mobile.dev/), both locally and in CI.

## Current Setup

- Flows are stored in `.maestro/flows/`.
- Comprehensive local-only journeys are stored in `.maestro/comprehensive/`.
- HTTP backend smoke flows are stored in `.maestro/http/`.
- Parameterized HTTP backend comprehensive flows are stored in `.maestro/http-comprehensive/`.
- Helper flows are in `.maestro/helpers/`.
- Default test target is the built app id: `com.dimondev.parkly`.
- Expo Go is still supported locally through env overrides:
  - iOS app id: `host.exp.Exponent`
  - Android app id: `host.exp.exponent`
  - deep link: `exp://127.0.0.1:8081`
- EAS E2E workflows run only on `push` to `main` and use `build -> maestro`.

## Local Prerequisites

1. Install dependencies:

```bash
npm install
```

2. Install Maestro CLI:

```bash
curl -Ls "https://get.maestro.mobile.dev" | bash
maestro --version
```

3. Start a simulator/emulator:

- iOS: Xcode Simulator
- Android: Android Emulator

4. If you want to run against Expo Go, start Expo on the same platform:

```bash
# iOS
npx expo start --ios

# Android
npx expo start --android
```

## Run Tests Locally

Run all flows against an installed app build (default app id `com.dimondev.parkly`):

```bash
npm run maestro
```

Run the comprehensive local mock-mode journey suite:

```bash
npm run maestro:comprehensive
```

Run the HTTP backend smoke suite against an app build that was built with `EXPO_PUBLIC_API_MODE=http`:

```bash
npm run maestro:http -- \
  --env MAESTRO_HTTP_USER_EMAIL=user@example.com \
  --env MAESTRO_HTTP_USER_PASSWORD='user-password'
```

Run the HTTP comprehensive suite against a seeded backend:

```bash
npm run maestro:http:comprehensive -- \
  --env MAESTRO_HTTP_USER_EMAIL=user@example.com \
  --env MAESTRO_HTTP_USER_PASSWORD='user-password' \
  --env MAESTRO_HTTP_PARKING_ID='<parking-id>'
```

Seed deterministic HTTP E2E data, then print the exact Maestro env values:

```bash
npm run maestro:http:seed
```

Seed deterministic HTTP E2E data and run the HTTP comprehensive suite in one command:

```bash
npm run maestro:http:seeded
```

Optional owner/admin HTTP smoke coverage runs only when credentials are supplied:

```bash
npm run maestro:http -- \
  --env MAESTRO_HTTP_USER_EMAIL=user@example.com \
  --env MAESTRO_HTTP_USER_PASSWORD='user-password' \
  --env MAESTRO_HTTP_OWNER_EMAIL=seed.owner001@parkly.test \
  --env MAESTRO_HTTP_OWNER_PASSWORD='owner-password' \
  --env MAESTRO_HTTP_ADMIN_EMAIL=admin@example.com \
  --env MAESTRO_HTTP_ADMIN_PASSWORD='admin-password'
```

Add owner/admin seeded IDs for fuller HTTP comprehensive coverage:

```bash
npm run maestro:http:comprehensive -- \
  --env MAESTRO_HTTP_USER_EMAIL=user@example.com \
  --env MAESTRO_HTTP_USER_PASSWORD='user-password' \
  --env MAESTRO_HTTP_PARKING_ID='<parking-id>' \
  --env MAESTRO_HTTP_OWNER_EMAIL=seed.owner001@parkly.test \
  --env MAESTRO_HTTP_OWNER_PASSWORD='owner-password' \
  --env MAESTRO_HTTP_OWNER_PARKING_ID='<owner-parking-id>' \
  --env MAESTRO_HTTP_ADMIN_EMAIL=admin@example.com \
  --env MAESTRO_HTTP_ADMIN_PASSWORD='admin-password' \
  --env MAESTRO_HTTP_ADMIN_PARKING_ID='<parking-id>' \
  --env MAESTRO_HTTP_ADMIN_USER_ID='<user-id>'
```

Run a single flow:

```bash
npm run maestro:flow -- .maestro/flows/app-launch.yaml
```

Open Maestro Studio:

```bash
npm run maestro:studio
```

About `auth-google.yaml`:

- It is a smoke test for the Google sign-in buttons on login/register.
- It only behaves like a successful sign-in when the app is running with `EXPO_PUBLIC_API_MODE=mock`.
- It does not complete a real Google browser login. In `http` mode, the app opens `expo-web-browser` and also requires the mobile OAuth backend exchange endpoint to exist.

Run against Expo Go (iOS example):

```bash
npm run maestro -- --env MAESTRO_APP_ID=host.exp.Exponent --env EXPO_DEEPLINK=exp://127.0.0.1:8081
```

Run against Expo Go (Android example):

```bash
npm run maestro -- --env MAESTRO_APP_ID=host.exp.exponent --env EXPO_DEEPLINK=exp://127.0.0.1:8081
```

Override deep link host/port if needed:

```bash
npm run maestro -- --env MAESTRO_APP_ID=host.exp.Exponent --env EXPO_DEEPLINK=exp://<host>:<port>
```

Run the comprehensive suite against Expo Go:

```bash
npm run maestro:comprehensive -- --env MAESTRO_APP_ID=host.exp.Exponent --env EXPO_DEEPLINK=exp://127.0.0.1:8081
```

Run the HTTP suite against Expo Go:

```bash
npm run maestro:http -- --env MAESTRO_APP_ID=host.exp.Exponent --env EXPO_DEEPLINK=exp://127.0.0.1:8081 --env MAESTRO_HTTP_USER_EMAIL=user@example.com --env MAESTRO_HTTP_USER_PASSWORD='user-password'
```

Run the HTTP comprehensive suite against Expo Go:

```bash
npm run maestro:http:comprehensive -- --env MAESTRO_APP_ID=host.exp.Exponent --env EXPO_DEEPLINK=exp://127.0.0.1:8081 --env MAESTRO_HTTP_USER_EMAIL=user@example.com --env MAESTRO_HTTP_USER_PASSWORD='user-password' --env MAESTRO_HTTP_PARKING_ID='<parking-id>'
```

## HTTP Mode Notes

The HTTP smoke suite is intentionally small. The HTTP comprehensive suite is longer but still parameterized because real backend datasets vary.

For local comprehensive HTTP runs, prefer `npm run maestro:http:seeded`. It applies `backend/db/seeds/seed_maestro_e2e.sql`, which creates:

- `maestro.driver@parkly.test` / `password123`
- `maestro.owner@parkly.test` / `password123`
- `maestro.admin@parkly.test` / `password123`
- A fixed Maestro parking, active/upcoming/past bookings, one pending approval booking, one review, and one conversation

The seed script uses `MAESTRO_E2E_DB_URL`, `DB_URL`, or `DATABASE_URL` with host `psql` when one is set. Otherwise it runs the `maestro-e2e-seed` Docker Compose service from `backend/docker-compose.yaml`.

Before running it:

1. Build or start the app with `EXPO_PUBLIC_API_MODE=http` and `EXPO_PUBLIC_API_URL` pointing at the backend.
2. Provide a real normal-user account through `MAESTRO_HTTP_USER_EMAIL` and `MAESTRO_HTTP_USER_PASSWORD`.
3. Provide `MAESTRO_HTTP_PARKING_ID` for detail, reviews, messaging, and book-now coverage.
4. Optionally provide `MAESTRO_HTTP_BOOKING_ID`, `MAESTRO_HTTP_ACTIVE_BOOKING_ID`, `MAESTRO_HTTP_UPCOMING_BOOKING_ID`, `MAESTRO_HTTP_APPROVAL_BOOKING_ID`, `MAESTRO_HTTP_PAST_BOOKING_ID`, `MAESTRO_HTTP_REVIEW_ID`, and `MAESTRO_HTTP_CONVERSATION_ID` for seeded booking, approval, review, and chat assertions.
5. Optionally provide parking-owner credentials plus `MAESTRO_HTTP_OWNER_PARKING_ID` and `MAESTRO_HTTP_OWNER_BOOKING_ID` for `.maestro/http-comprehensive/owner-journey.yaml`.
6. Optionally provide admin credentials plus `MAESTRO_HTTP_ADMIN_PARKING_ID` and `MAESTRO_HTTP_ADMIN_USER_ID` for admin delete-modal cancel coverage.
7. Optionally provide a unique `MAESTRO_HTTP_REGISTER_EMAIL` for the auth journey to create a real backend user.
8. If you use the backend seed profile, run the backend seed job first. Seeded owner emails follow `seed.owner001@parkly.test`, but the password must match the backend seed/config you are using.

The HTTP comprehensive flows avoid real payment checkout, real OAuth, image picker selection, destructive deletes, and owner listing saves by default. Optional registration is the only flow that intentionally creates backend data.

Do not use the mock comprehensive suite for HTTP mode; it asserts deterministic mock records such as parking, booking, chat, owner, and admin IDs.

## CI Behavior

Workflow: `.github/workflows/frontend-ci.yml`

- On every pull request, and every push to `dev`, `staging` or `main`:
  - ESLint
  - Prettier
  - TypeScript
  - Jest

Workflows:

- `frontend/.eas/workflows/e2e-test-android.yml`
- `frontend/.eas/workflows/e2e-test-ios.yml`

Both EAS workflows run on `push` to `main` and execute:

1. `type: build` with profile `e2e-test`
2. `type: maestro` using the generated `build_id`

Current limitation:

- The checked-in EAS workflows run `app-launch`, `explore-screen`, `detail-screen`, `booking-e2e`, `navigation`, and `profile-screen`.
- They do not currently include `auth-google.yaml`, `.maestro/comprehensive/`, `.maestro/http/`, or `.maestro/http-comprehensive/`.
- The comprehensive suites are intentionally local-only for now. The mock suite expects mock-mode defaults; the HTTP suite expects a seeded backend and explicit `MAESTRO_HTTP_*` values.

## Plan Note

`type: maestro` jobs in EAS Workflows require an Expo plan that includes Maestro jobs.

## Project Structure

```text
.maestro/
├── comprehensive/
│   ├── admin-journey.yaml
│   ├── auth-journey.yaml
│   ├── driver-booking-journey.yaml
│   ├── messaging-call-journey.yaml
│   ├── owner-journey.yaml
│   └── profile-settings-journey.yaml
├── config.yaml
├── flows/
│   ├── admin-dashboard.yaml
│   ├── auth-register.yaml
│   ├── auth-register-success.yaml
│   ├── auth-google.yaml
│   ├── auth.yaml
│   ├── app-launch.yaml
│   ├── booking-e2e.yaml
│   ├── detail-screen.yaml
│   ├── explore-screen.yaml
│   ├── navigation.yaml
│   └── profile-screen.yaml
├── http/
│   ├── admin-optional.yaml
│   ├── auth-navigation.yaml
│   ├── discovery.yaml
│   └── owner-optional.yaml
├── http-comprehensive/
│   ├── admin-journey.yaml
│   ├── auth-journey.yaml
│   ├── driver-journey.yaml
│   ├── messaging-call-journey.yaml
│   ├── owner-journey.yaml
│   └── profile-settings-journey.yaml
└── helpers/
    ├── dismiss-location-permission.yaml
    ├── enable-owner-mode.yaml
    ├── login-http-admin.yaml
    ├── login-http-owner.yaml
    ├── login-http-user.yaml
    ├── launch-app.yaml
    ├── login-admin-user.yaml
    ├── login-normal-user.yaml
    ├── navigate-to-tab.yaml
    ├── open-app-link.yaml
    └── reset-launch-app.yaml
```

## Troubleshooting

- Error: `Running maestro_test jobs requires a paid plan`
  - Cause: trying to use EAS workflow with `type: maestro`.
  - Fix: use a plan with Maestro support, or temporarily keep only build jobs.

- Error: app id not found
  - Verify `MAESTRO_APP_ID` for your target app.
  - Expo Go defaults: `host.exp.Exponent` (iOS), `host.exp.exponent` (Android).

- Error: `auth-google.yaml` failed after tapping the Google button
  - In mock mode, the flow should navigate straight to `explore-screen`.
  - In `http` mode, this flow is not a real OAuth automation. The app opens the browser and will not reach `explore-screen` unless Google auth is stubbed or a dedicated test path exists.
  - Real mobile Google OAuth also requires `EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS` or `EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_ANDROID`; the backend must accept the same client ID as a Google token audience.

- EAS Maestro failure
  - Open the failed job in the Expo dashboard and inspect the Maestro logs/recording.
