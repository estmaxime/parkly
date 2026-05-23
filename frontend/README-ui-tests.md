# Parkly Mobile UI Tests

This frontend now has two mobile test layers:

- **UI tests:** Appium 3 + WebdriverIO, stored in `e2e/appium/`.
- **E2E flows:** Maestro, stored in `.maestro/flows/`.

Use Appium for screen-level UI coverage across iOS and Android. Keep Maestro for complex end-to-end user journeys and EAS workflow integration.

## Prerequisites

Install Java, Android Studio/SDK, Xcode, and project dependencies:

```bash
npm install
```

Install Appium drivers once on each developer or CI machine:

```bash
npm run appium:drivers
```

The default app id is `com.dimondev.parkly`. The iOS test script builds a simulator `.app` into `ios/build/appium` automatically when `APPIUM_IOS_APP` is not provided. Android still requires either an installed app or an APK path:

```bash
APPIUM_ANDROID_APP=/path/to/app.apk npm run test:ui:android
APPIUM_IOS_APP=/path/to/app.app npm run test:ui:ios
```

## Run UI Tests

Android:

```bash
npm run test:ui:android
```

iOS:

```bash
npm run test:ui:ios
```

To target an app that is already installed on a specific iOS simulator, skip the local build and pass the simulator UDID:

```bash
APPIUM_IOS_SKIP_BUILD=1 APPIUM_IOS_UDID=<simulator-udid> npm run test:ui:ios
```

Both platforms:

```bash
npm run test:ui
```

Useful overrides:

```bash
APPIUM_DEVICE_NAME="iPhone 15" npm run test:ui:ios
APPIUM_DEVICE_NAME="Pixel_8_API_35" npm run test:ui:android
APPIUM_PLATFORM_VERSION=18.0 npm run test:ui:ios
APPIUM_APP_ID=com.dimondev.parkly npm run test:ui:android
APPIUM_IOS_CONFIGURATION=Debug npm run test:ui:ios
APPIUM_IOS_CODE_SIGNING_ALLOWED=YES npm run test:ui:ios
APPIUM_WDA_DERIVED_DATA_PATH=/private/tmp/parkly-appium-wda npm run test:ui:ios
APPIUM_SHOW_XCODE_LOG=1 npm run test:ui:ios
```

## Coverage

The Appium suite validates the render state and primary controls for auth, tabs, admin, owner parking, parking detail/manage/review, booking, chat, call, profile/settings, and modal routes.

The complex Maestro E2E scenario is `.maestro/flows/booking-e2e.yaml`:

```bash
npm run maestro:flow -- .maestro/flows/booking-e2e.yaml
```

It covers login, explore list, parking detail, book-now, finish booking, and booking details. The finish route uses a deterministic mock booking id because booking creation still goes through the HTTP-backed RTK API layer.
