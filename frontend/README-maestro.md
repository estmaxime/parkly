# Maestro E2E Testing - Parkly Frontend

This document describes how E2E tests work for the frontend using [Maestro](https://maestro.mobile.dev/), both locally and in CI.

## Current Setup

- Flows are stored in `.maestro/flows/`.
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

## CI Behavior

Workflow: `.github/workflows/frontend-ci.yml`

- On `push` and `pull_request` affecting `frontend/**`:
  - ESLint
  - Prettier

Workflows:

- `frontend/.eas/workflows/e2e-test-android.yml`
- `frontend/.eas/workflows/e2e-test-ios.yml`

Both EAS workflows run on `push` to `main` and execute:

1. `type: build` with profile `e2e-test`
2. `type: maestro` using the generated `build_id`

Current limitation:

- The checked-in EAS workflows run `app-launch`, `explore-screen`, `detail-screen`, `navigation`, and `profile-screen`.
- They do not currently include `auth-google.yaml`.

## Plan Note

`type: maestro` jobs in EAS Workflows require an Expo plan that includes Maestro jobs.

## Project Structure

```text
.maestro/
├── config.yaml
├── flows/
│   ├── auth-register.yaml
│   ├── auth-google.yaml
│   ├── auth.yaml
│   ├── app-launch.yaml
│   ├── detail-screen.yaml
│   ├── explore-screen.yaml
│   ├── navigation.yaml
│   └── profile-screen.yaml
└── helpers/
    ├── launch-app.yaml
    └── navigate-to-tab.yaml
```

## Troubleshooting

- Error: `Running maestro_test jobs requires a paid plan`
  - Cause: trying to use EAS workflow with `type: maestro`.
  - Fix: use a plan with Maestro support, or temporarily keep only build jobs.

- Error: app id not found
  - Verify `MAESTRO_APP_ID` for your target app.
  - Expo Go defaults: `host.exp.Exponent` (iOS), `host.exp.exponent` (Android).

- Error: `auth-google.yaml` failed after tapping the Google button
  - In mock mode, the flow should navigate straight to `home-screen`.
  - In `http` mode, this flow is not a real OAuth automation. The app opens the browser and will not reach `home-screen` unless Google auth is stubbed or a dedicated test path exists.
  - Real mobile Google OAuth also requires `EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS` or `EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_ANDROID`; the backend must accept the same client ID as a Google token audience.

- EAS Maestro failure
  - Open the failed job in the Expo dashboard and inspect the Maestro logs/recording.
