import type { Analytics } from 'firebase/analytics';
import type { FirebaseApp } from 'firebase/app';

import { config } from '@/config/env';
import { logger } from '@/utils/logger';

const firebaseConfig = {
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

function hasFirebaseConfig(): boolean {
  return (
    isNonEmpty(firebaseConfig.apiKey) &&
    isNonEmpty(firebaseConfig.authDomain) &&
    isNonEmpty(firebaseConfig.projectId) &&
    isNonEmpty(firebaseConfig.storageBucket) &&
    isNonEmpty(firebaseConfig.messagingSenderId) &&
    isNonEmpty(firebaseConfig.appId)
  );
}

let app: FirebaseApp | null = null;
let analytics: Analytics | null = null;
let analyticsWarningLogged = false;

function loadAppSdk(): typeof import('firebase/app') | null {
  try {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    return require('firebase/app') as typeof import('firebase/app');
  } catch {
    return null;
  }
}

function loadAnalyticsSdk(): typeof import('firebase/analytics') | null {
  try {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    return require('firebase/analytics') as typeof import('firebase/analytics');
  } catch {
    return null;
  }
}

export function initializeFirebase(): FirebaseApp | null {
  if (app) {
    return app;
  }

  if (!hasFirebaseConfig()) {
    return null;
  }

  const sdk = loadAppSdk();
  if (!sdk) {
    return null;
  }

  app = sdk.getApps().length > 0 ? sdk.getApp() : sdk.initializeApp(firebaseConfig);
  return app;
}

export function getFirebaseApp(): FirebaseApp | null {
  return initializeFirebase();
}

export function getFirebaseAnalytics(): Analytics | null {
  if (config.EXPO_PUBLIC_APP_ENV !== 'production') {
    return null;
  }

  if (analytics) {
    return analytics;
  }

  const currentApp = getFirebaseApp();
  if (!currentApp) {
    return null;
  }

  const sdk = loadAnalyticsSdk();
  if (!sdk) {
    return null;
  }

  try {
    analytics = sdk.getAnalytics(currentApp);
    return analytics;
  } catch (error) {
    if (!analyticsWarningLogged) {
      analyticsWarningLogged = true;
      logger.warn('Failed to initialize Firebase Analytics.', error);
    }
    return null;
  }
}
