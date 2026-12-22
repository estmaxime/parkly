# Parkly Frontend

Expo/React Native client for Parkly. The app supports two local modes:

- `mock`: runs against local in-app repositories for fast UI development
- `http`: talks to the real Parkly backend API

For the full repository setup, see the root [README.md](../README.md).

## Prerequisites

- Node.js 24
- `npm`
- Xcode if you want to run iOS locally
- Android Studio if you want to run Android locally

## Setup

Install dependencies and create a local env file:

```bash
npm ci
cp .env.example .env
```

## Environment

### Mock mode

Use this for frontend-only work:

```env
EXPO_PUBLIC_API_MODE=mock
EXPO_PUBLIC_APP_ENV=development
```

### Real backend mode

Use this when the backend is running on your machine:

```env
EXPO_PUBLIC_API_MODE=http
EXPO_PUBLIC_API_URL=http://localhost:8080/api
EXPO_PUBLIC_APP_ENV=development
```

If you test on a physical device, replace `localhost` with your computer's reachable IP address.
If that reachable IP is plain HTTP instead of HTTPS, also set `EXPO_PUBLIC_ALLOW_INSECURE_API_URL=true` for development.

## Running the app

Start the Expo server:

```bash
npx expo start
```

Useful commands:

```bash
npm run ios
npm run android
npm run web
npm run start:dev-client
```

## Native Features

This app uses native modules including Firebase, notifications, maps, and WebRTC. For full functionality, use a development build when testing native flows.

Optional native Firebase files:

- `google-services.json`
- `GoogleService-Info.plist`

Add them to the `frontend/` directory before rebuilding the native app.

## Quality Checks

```bash
npm run lint
npm run format:check
npm test -- --ci
npm run security:scan
```

## Notes

- `EXPO_PUBLIC_API_URL` is required when `EXPO_PUBLIC_API_MODE=http`.
- `EXPO_PUBLIC_ALLOW_INSECURE_API_URL=true` is only for development against a non-HTTPS backend IP.
- Development builds are especially useful for notifications, Firebase integration, and voice/video calling.
- The frontend CI workflow uses Node.js 24.
