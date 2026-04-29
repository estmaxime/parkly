describe('firebase service bootstrap', () => {
  beforeEach(() => {
    jest.resetModules();
    jest.clearAllMocks();
  });

  it('returns null when Firebase env config is incomplete', () => {
    jest.doMock('@/config/env', () => ({
      config: {
        EXPO_PUBLIC_APP_ENV: 'production',
        EXPO_PUBLIC_FIREBASE_API_KEY: '',
        EXPO_PUBLIC_FIREBASE_AUTH_DOMAIN: '',
        EXPO_PUBLIC_FIREBASE_PROJECT_ID: '',
        EXPO_PUBLIC_FIREBASE_STORAGE_BUCKET: '',
        EXPO_PUBLIC_FIREBASE_MESSAGING_SENDER_ID: '',
        EXPO_PUBLIC_FIREBASE_APP_ID: '',
        EXPO_PUBLIC_FIREBASE_MEASUREMENT_ID: '',
      },
    }));

    const { getFirebaseApp, getFirebaseAnalytics } = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(getFirebaseApp()).toBeNull();
    expect(getFirebaseAnalytics()).toBeNull();
  });

  it('initializes the Firebase app once when config is present', () => {
    const mockApp = { name: 'parkly-app' };
    const initializeApp = jest.fn(() => mockApp);
    const getApps = jest.fn(() => []);

    jest.doMock('@/config/env', () => ({
      config: {
        EXPO_PUBLIC_APP_ENV: 'production',
        EXPO_PUBLIC_FIREBASE_API_KEY: 'api-key',
        EXPO_PUBLIC_FIREBASE_AUTH_DOMAIN: 'parkly.firebaseapp.com',
        EXPO_PUBLIC_FIREBASE_PROJECT_ID: 'parkly',
        EXPO_PUBLIC_FIREBASE_STORAGE_BUCKET: 'parkly.appspot.com',
        EXPO_PUBLIC_FIREBASE_MESSAGING_SENDER_ID: '123456',
        EXPO_PUBLIC_FIREBASE_APP_ID: '1:123456:web:abcdef',
        EXPO_PUBLIC_FIREBASE_MEASUREMENT_ID: 'G-123456',
      },
    }));
    jest.doMock('firebase/app', () => ({
      getApps,
      getApp: jest.fn(),
      initializeApp,
    }));

    const { getFirebaseApp } = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(getFirebaseApp()).toBe(mockApp);
    expect(getFirebaseApp()).toBe(mockApp);
    expect(initializeApp).toHaveBeenCalledTimes(1);
    expect(initializeApp).toHaveBeenCalledWith({
      apiKey: 'api-key',
      authDomain: 'parkly.firebaseapp.com',
      projectId: 'parkly',
      storageBucket: 'parkly.appspot.com',
      messagingSenderId: '123456',
      appId: '1:123456:web:abcdef',
      measurementId: 'G-123456',
    });
  });

  it('does not initialize analytics outside production', () => {
    const getAnalytics = jest.fn();

    jest.doMock('@/config/env', () => ({
      config: {
        EXPO_PUBLIC_APP_ENV: 'development',
        EXPO_PUBLIC_FIREBASE_API_KEY: 'api-key',
        EXPO_PUBLIC_FIREBASE_AUTH_DOMAIN: 'parkly.firebaseapp.com',
        EXPO_PUBLIC_FIREBASE_PROJECT_ID: 'parkly',
        EXPO_PUBLIC_FIREBASE_STORAGE_BUCKET: 'parkly.appspot.com',
        EXPO_PUBLIC_FIREBASE_MESSAGING_SENDER_ID: '123456',
        EXPO_PUBLIC_FIREBASE_APP_ID: '1:123456:web:abcdef',
        EXPO_PUBLIC_FIREBASE_MEASUREMENT_ID: 'G-123456',
      },
    }));
    jest.doMock('firebase/app', () => ({
      getApps: jest.fn(() => [{ name: 'parkly-app' }]),
      getApp: jest.fn(() => ({ name: 'parkly-app' })),
      initializeApp: jest.fn(),
    }));
    jest.doMock('firebase/analytics', () => ({
      getAnalytics,
    }));

    const { getFirebaseAnalytics } = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(getFirebaseAnalytics()).toBeNull();
    expect(getAnalytics).not.toHaveBeenCalled();
  });
});

describe('firebase analytics helpers', () => {
  beforeEach(() => {
    jest.resetModules();
    jest.clearAllMocks();
  });

  it('logs an analytics event when analytics is available', () => {
    const logEvent = jest.fn();

    jest.doMock('@/services/firebase/index', () => ({
      getFirebaseAnalytics: jest.fn(() => ({ app: 'analytics' })),
    }));
    jest.doMock('firebase/analytics', () => ({
      logEvent,
      setCurrentScreen: jest.fn(),
    }));

    const { logCustomEvent } = jest.requireActual(
      '@/services/firebase/analytics',
    ) as typeof import('@/services/firebase/analytics');

    logCustomEvent('parking_search', { result_count: 3 });

    expect(logEvent).toHaveBeenCalledWith({ app: 'analytics' }, 'parking_search', {
      result_count: 3,
    });
  });

  it('reports app errors through analytics payloads', () => {
    const logEvent = jest.fn();

    jest.doMock('@/services/firebase/index', () => ({
      getFirebaseAnalytics: jest.fn(() => ({ app: 'analytics' })),
    }));
    jest.doMock('firebase/analytics', () => ({
      logEvent,
      setCurrentScreen: jest.fn(),
    }));

    const { trackAppError } = jest.requireActual(
      '@/services/firebase/analytics',
    ) as typeof import('@/services/firebase/analytics');

    trackAppError('auth/signIn', {
      code: 'invalid_credentials',
      message: 'Invalid credentials',
      status: 401,
    });

    expect(logEvent).toHaveBeenCalledWith({ app: 'analytics' }, 'app_error', {
      code: 'invalid_credentials',
      context: 'auth/signIn',
      message: 'Invalid credentials',
      status: 401,
    });
  });

  it('normalizes reported app errors before tracking them', () => {
    const trackAppError = jest.fn();

    jest.doMock('@/services/firebase/analytics', () => ({
      trackAppError,
    }));

    const { reportError } = jest.requireActual(
      '@/services/firebase/utils',
    ) as typeof import('@/services/firebase/utils');

    reportError('auth/signIn', {
      data: { message: 'Invalid credentials' },
      status: 401,
    });

    expect(trackAppError).toHaveBeenCalledWith('auth/signIn', {
      code: undefined,
      message: 'Invalid credentials',
      status: 401,
    });
  });
});
