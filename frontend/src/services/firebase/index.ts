import { NativeModules, Platform, TurboModuleRegistry } from 'react-native';

import { config } from '@/config/env';
import { logger } from '@/utils/logger';

type AnalyticsEventParams = Record<string, unknown> | undefined;

type FirebaseAnalyticsClient = {
  logEvent: (eventName: string, eventParams?: AnalyticsEventParams) => Promise<void> | void;
  logScreenView: (screenName: string) => Promise<void> | void;
};

type FirebaseCrashlyticsClient = {
  recordError: (error: Error, jsErrorName?: string) => void;
  setCollectionEnabled: (enabled: boolean) => Promise<void> | void;
  setUserId: (userId: string) => Promise<void> | void;
};

type NativeAppSdk = {
  getApp: () => unknown;
};

type NativeAnalyticsSdk = {
  getAnalytics: (app?: unknown) => unknown;
  logEvent: (
    analytics: unknown,
    eventName: string,
    eventParams?: AnalyticsEventParams,
  ) => Promise<void>;
};

type NativeCrashlyticsSdk = {
  getCrashlytics: () => unknown;
  recordError: (crashlytics: unknown, error: Error, jsErrorName?: string) => void;
  setCrashlyticsCollectionEnabled: (
    crashlytics: unknown,
    enabled: boolean,
  ) => Promise<void> | Promise<null>;
  setUserId: (crashlytics: unknown, userId: string) => Promise<void> | Promise<null>;
};

type WebAppSdk = {
  getApps: () => unknown[];
  getApp: () => unknown;
  initializeApp: (firebaseConfig: Record<string, string>) => unknown;
};

type WebAnalyticsSdk = {
  getAnalytics: (app: unknown) => unknown;
  logEvent: (analytics: unknown, eventName: string, eventParams?: AnalyticsEventParams) => void;
};

type WebFirebaseConfig = Record<
  | 'apiKey'
  | 'authDomain'
  | 'projectId'
  | 'storageBucket'
  | 'messagingSenderId'
  | 'appId'
  | 'measurementId',
  string
>;

const webFirebaseConfig = {
  apiKey: config.EXPO_PUBLIC_FIREBASE_API_KEY,
  authDomain: config.EXPO_PUBLIC_FIREBASE_AUTH_DOMAIN,
  projectId: config.EXPO_PUBLIC_FIREBASE_PROJECT_ID,
  storageBucket: config.EXPO_PUBLIC_FIREBASE_STORAGE_BUCKET,
  messagingSenderId: config.EXPO_PUBLIC_FIREBASE_MESSAGING_SENDER_ID,
  appId: config.EXPO_PUBLIC_FIREBASE_APP_ID,
  measurementId: config.EXPO_PUBLIC_FIREBASE_MEASUREMENT_ID,
};

function isNonEmpty(value: string | undefined): value is string {
  return typeof value === 'string' && value.trim().length > 0;
}

function isNativePlatform(): boolean {
  return Platform.OS === 'ios' || Platform.OS === 'android';
}

function hasWebFirebaseConfig(
  firebaseConfig: typeof webFirebaseConfig,
): firebaseConfig is WebFirebaseConfig {
  return (
    isNonEmpty(firebaseConfig.apiKey) &&
    isNonEmpty(firebaseConfig.authDomain) &&
    isNonEmpty(firebaseConfig.projectId) &&
    isNonEmpty(firebaseConfig.storageBucket) &&
    isNonEmpty(firebaseConfig.messagingSenderId) &&
    isNonEmpty(firebaseConfig.appId) &&
    isNonEmpty(firebaseConfig.measurementId)
  );
}

let app: unknown | null = null;
let analytics: FirebaseAnalyticsClient | null = null;
let crashlytics: FirebaseCrashlyticsClient | null = null;
let nativeModuleWarningLogged = false;
let nativeConfigWarningLogged = false;
let analyticsWarningLogged = false;
let crashlyticsModuleWarningLogged = false;
let crashlyticsWarningLogged = false;
let webConfigWarningLogged = false;
let webAppIdWarningLogged = false;

function hasNativeRuntimeModule(moduleName: string): boolean {
  const nativeModules = (NativeModules ?? {}) as Record<string, unknown>;
  if (nativeModules[moduleName] != null) {
    return true;
  }

  try {
    return TurboModuleRegistry?.get(moduleName) != null;
  } catch {
    return false;
  }
}

function warnOnce(message: string, wasLogged: boolean, markLogged: () => void): void {
  if (wasLogged) {
    return;
  }

  markLogged();
  logger.warn(message);
}

function loadNativeAppSdk(): NativeAppSdk | null {
  if (!hasNativeRuntimeModule('RNFBAppModule')) {
    return null;
  }

  try {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    return require('@react-native-firebase/app') as NativeAppSdk;
  } catch {
    return null;
  }
}

function loadNativeAnalyticsSdk(): NativeAnalyticsSdk | null {
  if (!hasNativeRuntimeModule('RNFBAnalyticsModule')) {
    return null;
  }

  try {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    return require('@react-native-firebase/analytics') as NativeAnalyticsSdk;
  } catch {
    return null;
  }
}

function loadNativeCrashlyticsSdk(): NativeCrashlyticsSdk | null {
  if (!hasNativeRuntimeModule('RNFBCrashlyticsModule')) {
    return null;
  }

  try {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    return require('@react-native-firebase/crashlytics') as NativeCrashlyticsSdk;
  } catch {
    return null;
  }
}

function loadWebAppSdk(): WebAppSdk | null {
  try {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    return require('firebase/app') as WebAppSdk;
  } catch {
    return null;
  }
}

function loadWebAnalyticsSdk(): WebAnalyticsSdk | null {
  try {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    return require('firebase/analytics') as WebAnalyticsSdk;
  } catch {
    return null;
  }
}

function initializeNativeFirebase(): unknown | null {
  if (app) {
    return app;
  }

  const sdk = loadNativeAppSdk();
  if (!sdk) {
    warnOnce(
      'Native Firebase App module is unavailable. Rebuild and reinstall the native app/dev client after adding @react-native-firebase/app, then open that build.',
      nativeModuleWarningLogged,
      () => {
        nativeModuleWarningLogged = true;
      },
    );
    return null;
  }

  try {
    app = sdk.getApp();
    return app;
  } catch (error) {
    warnOnce(
      'Failed to initialize the native Firebase app. Add google-services.json and GoogleService-Info.plist, then rebuild the native app.',
      nativeConfigWarningLogged,
      () => {
        nativeConfigWarningLogged = true;
      },
    );
    logger.warn('Native Firebase app initialization error.', error);
    return null;
  }
}

function initializeWebFirebase(): unknown | null {
  if (app) {
    return app;
  }

  if (!hasWebFirebaseConfig(webFirebaseConfig)) {
    warnOnce(
      'Firebase web analytics config is incomplete. Set the EXPO_PUBLIC_FIREBASE_* web app values if you want analytics on web.',
      webConfigWarningLogged,
      () => {
        webConfigWarningLogged = true;
      },
    );
    return null;
  }

  if (!webFirebaseConfig.appId.includes(':web:')) {
    warnOnce(
      'EXPO_PUBLIC_FIREBASE_APP_ID does not look like a Firebase web app ID. Expo web analytics requires the config from a registered Firebase web app.',
      webAppIdWarningLogged,
      () => {
        webAppIdWarningLogged = true;
      },
    );
    return null;
  }

  const sdk = loadWebAppSdk();
  if (!sdk) {
    return null;
  }

  app = sdk.getApps().length > 0 ? sdk.getApp() : sdk.initializeApp(webFirebaseConfig);
  return app;
}

export function initializeFirebase(): unknown | null {
  return isNativePlatform() ? initializeNativeFirebase() : initializeWebFirebase();
}

export function getFirebaseApp(): unknown | null {
  return initializeFirebase();
}

function createNativeAnalyticsClient(): FirebaseAnalyticsClient | null {
  const currentApp = initializeNativeFirebase();
  if (!currentApp) {
    return null;
  }

  const sdk = loadNativeAnalyticsSdk();
  if (!sdk) {
    warnOnce(
      'Native Firebase Analytics module is unavailable. Rebuild and reinstall the native app/dev client after adding @react-native-firebase/analytics, then open that build.',
      nativeModuleWarningLogged,
      () => {
        nativeModuleWarningLogged = true;
      },
    );
    return null;
  }

  try {
    const currentAnalytics = sdk.getAnalytics(currentApp);

    return {
      logEvent: (eventName, eventParams) => sdk.logEvent(currentAnalytics, eventName, eventParams),
      logScreenView: (screenName) =>
        sdk.logEvent(currentAnalytics, 'screen_view', {
          screen_class: screenName,
          screen_name: screenName,
        }),
    };
  } catch (error) {
    if (!analyticsWarningLogged) {
      analyticsWarningLogged = true;
      logger.warn('Failed to initialize native Firebase Analytics.', error);
    }
    return null;
  }
}

function createWebAnalyticsClient(): FirebaseAnalyticsClient | null {
  const currentApp = initializeWebFirebase();
  if (!currentApp) {
    return null;
  }

  const sdk = loadWebAnalyticsSdk();
  if (!sdk) {
    return null;
  }

  try {
    const currentAnalytics = sdk.getAnalytics(currentApp);

    return {
      logEvent: (eventName, eventParams) => sdk.logEvent(currentAnalytics, eventName, eventParams),
      logScreenView: (screenName) =>
        sdk.logEvent(currentAnalytics, 'screen_view', {
          screen_name: screenName,
        }),
    };
  } catch (error) {
    if (!analyticsWarningLogged) {
      analyticsWarningLogged = true;
      logger.warn('Failed to initialize Firebase web Analytics.', error);
    }
    return null;
  }
}

export function getFirebaseAnalytics(): FirebaseAnalyticsClient | null {
  if (analytics) {
    return analytics;
  }

  analytics = isNativePlatform() ? createNativeAnalyticsClient() : createWebAnalyticsClient();
  return analytics;
}

function createNativeCrashlyticsClient(): FirebaseCrashlyticsClient | null {
  const currentApp = initializeNativeFirebase();
  if (!currentApp) {
    return null;
  }

  const sdk = loadNativeCrashlyticsSdk();
  if (!sdk) {
    warnOnce(
      'Native Firebase Crashlytics module is unavailable. Rebuild and reinstall the native app/dev client after adding @react-native-firebase/crashlytics, then open that build.',
      crashlyticsModuleWarningLogged,
      () => {
        crashlyticsModuleWarningLogged = true;
      },
    );
    return null;
  }

  try {
    const currentCrashlytics = sdk.getCrashlytics();
    const wrapNativeCrashlyticsCall = (operation: Promise<void> | Promise<null>) =>
      Promise.resolve(operation).then(() => undefined);

    return {
      recordError: (error, jsErrorName) => {
        sdk.recordError(currentCrashlytics, error, jsErrorName);
      },
      setCollectionEnabled: (enabled) =>
        wrapNativeCrashlyticsCall(sdk.setCrashlyticsCollectionEnabled(currentCrashlytics, enabled)),
      setUserId: (userId) => wrapNativeCrashlyticsCall(sdk.setUserId(currentCrashlytics, userId)),
    };
  } catch (error) {
    if (!crashlyticsWarningLogged) {
      crashlyticsWarningLogged = true;
      logger.warn('Failed to initialize native Firebase Crashlytics.', error);
    }
    return null;
  }
}

export function getFirebaseCrashlytics(): FirebaseCrashlyticsClient | null {
  if (!isNativePlatform()) {
    return null;
  }

  if (crashlytics) {
    return crashlytics;
  }

  crashlytics = createNativeCrashlyticsClient();
  return crashlytics;
}
