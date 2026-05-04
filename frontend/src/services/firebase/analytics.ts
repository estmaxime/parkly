import { getFirebaseAnalytics } from './index';

type AppErrorAnalyticsPayload = {
  code?: string;
  message: string;
  status?: number;
};

function isDevRuntime(): boolean {
  return process.env.NODE_ENV === 'development';
}

/**
 * Log a custom event to Firebase Analytics.
 */
export function logCustomEvent(eventName: string, eventParams?: Record<string, unknown>) {
  const analytics = getFirebaseAnalytics();
  if (!analytics) {
    if (isDevRuntime()) {
      console.warn(`[Analytics] Event: ${eventName}`, eventParams);
    }
    return;
  }

  void Promise.resolve(analytics.logEvent(eventName, eventParams)).catch((error) => {
    if (isDevRuntime()) {
      console.warn('Failed to log custom event to Firebase Analytics:', error);
    }
  });
}

/**
 * Set the current screen name for analytics.
 */
export function setCurrentScreenName(screenName: string) {
  const analytics = getFirebaseAnalytics();
  if (!analytics) {
    if (isDevRuntime()) {
      console.warn(`[Analytics] Screen: ${screenName}`);
    }
    return;
  }

  void Promise.resolve(analytics.logScreenView(screenName)).catch((error) => {
    if (isDevRuntime()) {
      console.warn('Failed to set current screen in Firebase Analytics:', error);
    }
  });
}

export function trackLogin() {
  logCustomEvent('user_login');
}

export function trackSignup() {
  logCustomEvent('user_signup');
}

export function trackLogout() {
  logCustomEvent('user_logout');
}

export function trackAppError(context: string | undefined, error: AppErrorAnalyticsPayload) {
  logCustomEvent('app_error', {
    code: error.code ?? null,
    context: context ?? null,
    message: error.message,
    status: error.status ?? null,
  });
}
