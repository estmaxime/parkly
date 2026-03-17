# Maestro E2E Testing - Parkly Frontend

This document describes how E2E tests work for the frontend using [Maestro](https://maestro.mobile.dev/), both locally and in CI.

## Current Setup

- Flows are stored in `.maestro/flows/`.
- Helper flows are in `.maestro/helpers/`.
- Tests target Expo Go by default:
  - iOS app id: `host.exp.Exponent`
  - Android app id: `host.exp.exponent`
- Default deep link is `exp://127.0.0.1:8081`.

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

4. Start Expo on the same platform:

```bash
# iOS
npx expo start --ios

# Android
npx expo start --android
```

## Run Tests Locally

Run all flows:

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

Override deep link (if you are not on `127.0.0.1:8081`):

```bash
npm run maestro -- --env EXPO_DEEPLINK=exp://<host>:<port>
```

Override app id (for custom dev client / non-Expo Go):

```bash
npm run maestro -- --env MAESTRO_APP_ID=com.yourcompany.parkly
```

## CI Behavior (GitHub Actions)

Workflow: `.github/workflows/frontend-ci.yml`

- On every `push` affecting `frontend/**`:
  - ESLint
  - Prettier
  - Maestro Android E2E (`maestro test .maestro/flows/`) on emulator
- On `pull_request`:
  - ESLint
  - Prettier
  - Maestro job is not executed

The Maestro CI job is emulator-based and does not use EAS Maestro jobs.

## EAS and Free Plan Note

`type: maestro` jobs in EAS Workflows require a paid Expo plan.

Because of this, CI uses local emulator Maestro tests in GitHub Actions instead of EAS `maestro` jobs.

`frontend/.eas/workflows/e2e-test-android.yml` and `frontend/.eas/workflows/e2e-test-ios.yml` now contain build jobs only.

## Project Structure

```text
.maestro/
├── config.yaml
├── flows/
│   ├── app-launch.yaml
│   ├── explore-screen.yaml
│   └── navigation.yaml
└── helpers/
    ├── launch-app.yaml
    └── navigate-to-tab.yaml
```

## Troubleshooting

- Error: `Running maestro_test jobs requires a paid plan`
  - Cause: trying to use EAS workflow with `type: maestro`.
  - Fix: run local/CI emulator Maestro tests instead.

- Error: app id not found
  - Verify `MAESTRO_APP_ID` for your target app.
  - Expo Go defaults: `host.exp.Exponent` (iOS), `host.exp.exponent` (Android).

- CI Maestro failure
  - Download `expo-log-*` artifact from the failed workflow run.
