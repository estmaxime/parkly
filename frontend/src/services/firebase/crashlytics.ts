import { getFirebaseCrashlytics } from './index';

function isDevRuntime(): boolean {
  return process.env.NODE_ENV === 'development';
}

type CrashlyticsErrorOptions = {
  code?: string;
};

export function enableCrashlyticsCollection() {
  const crashlytics = getFirebaseCrashlytics();
  if (!crashlytics) {
    return;
  }

  void Promise.resolve(crashlytics.setCollectionEnabled(true)).catch((error) => {
    if (isDevRuntime()) {
      console.warn('Failed to enable Firebase Crashlytics collection:', error);
    }
  });
}

export function recordCrashlyticsError(error: Error, options?: CrashlyticsErrorOptions) {
  const crashlytics = getFirebaseCrashlytics();
  if (!crashlytics) {
    if (isDevRuntime()) {
      console.warn('[Crashlytics] Error:', error.message);
    }
    return;
  }

  try {
    crashlytics.recordError(error, options?.code ?? error.name);
  } catch (crashlyticsError) {
    if (isDevRuntime()) {
      console.warn('Failed to record Firebase Crashlytics error:', crashlyticsError);
    }
  }
}

export function setCrashlyticsUserId(userId: string | null | undefined) {
  const crashlytics = getFirebaseCrashlytics();
  if (!crashlytics) {
    return;
  }

  void Promise.resolve(crashlytics.setUserId(userId?.trim() ?? '')).catch((error) => {
    if (isDevRuntime()) {
      console.warn('Failed to set Firebase Crashlytics user id:', error);
    }
  });
}
