describe('firebase service bootstrap', () => {
  beforeEach(() => {
    jest.resetModules();
    jest.clearAllMocks();
  });

  function mockReactNative(
    os: 'ios' | 'android' | 'web',
    nativeModules: Record<string, unknown> = {},
  ) {
    jest.doMock('react-native', () => ({
      NativeModules: nativeModules,
      Platform: { OS: os },
      TurboModuleRegistry: {
        get: jest.fn((moduleName: string) => nativeModules[moduleName] ?? null),
      },
    }));
  }

  it('returns the native Firebase app on iOS and Android', () => {
    const nativeApp = { name: 'parkly-native-app' };

    mockReactNative('ios', { RNFBAppModule: {} });
    jest.doMock('@react-native-firebase/app', () => ({
      getApp: jest.fn(() => nativeApp),
    }));

    const { getFirebaseApp } = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(getFirebaseApp()).toBe(nativeApp);
    expect(getFirebaseApp()).toBe(nativeApp);
  });

  it('warns when the native Firebase app module is unavailable', () => {
    const warn = jest.fn();
    const nativeAppPackage = jest.fn(() => ({ getApp: jest.fn() }));

    mockReactNative('android');
    jest.doMock('@react-native-firebase/app', nativeAppPackage);
    jest.doMock('@/utils/logger', () => ({
      logger: {
        warn,
      },
    }));

    const { getFirebaseApp } = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(getFirebaseApp()).toBeNull();
    expect(warn).toHaveBeenCalledWith(
      'Native Firebase App module is unavailable. Rebuild and reinstall the native app/dev client after adding @react-native-firebase/app, then open that build.',
    );
    expect(nativeAppPackage).not.toHaveBeenCalled();
  });

  it('warns when the native Firebase app is missing service files', () => {
    const warn = jest.fn();

    mockReactNative('ios', { RNFBAppModule: {} });
    jest.doMock('@/utils/logger', () => ({
      logger: {
        warn,
      },
    }));
    jest.doMock('@react-native-firebase/app', () => ({
      getApp: jest.fn(() => {
        throw new Error('No Firebase app');
      }),
    }));

    const { getFirebaseApp, getFirebaseAnalytics } = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(getFirebaseApp()).toBeNull();
    expect(getFirebaseAnalytics()).toBeNull();
    expect(warn).toHaveBeenNthCalledWith(
      1,
      'Failed to initialize the native Firebase app. Add google-services.json and GoogleService-Info.plist, then rebuild the native app.',
    );
    expect(warn).toHaveBeenNthCalledWith(
      2,
      'Native Firebase app initialization error.',
      expect.any(Error),
    );
  });

  it('initializes the web Firebase app once when web config is present', () => {
    const webApp = { name: 'parkly-web-app' };
    const initializeApp = jest.fn(() => webApp);
    const getApps = jest.fn(() => []);

    mockReactNative('web');
    jest.doMock('@/config/env', () => ({
      config: {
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

    expect(getFirebaseApp()).toBe(webApp);
    expect(getFirebaseApp()).toBe(webApp);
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

  it('warns when web analytics config is incomplete', () => {
    const warn = jest.fn();

    mockReactNative('web');
    jest.doMock('@/config/env', () => ({
      config: {
        EXPO_PUBLIC_FIREBASE_API_KEY: '',
        EXPO_PUBLIC_FIREBASE_AUTH_DOMAIN: '',
        EXPO_PUBLIC_FIREBASE_PROJECT_ID: '',
        EXPO_PUBLIC_FIREBASE_STORAGE_BUCKET: '',
        EXPO_PUBLIC_FIREBASE_MESSAGING_SENDER_ID: '',
        EXPO_PUBLIC_FIREBASE_APP_ID: '',
        EXPO_PUBLIC_FIREBASE_MEASUREMENT_ID: '',
      },
    }));
    jest.doMock('@/utils/logger', () => ({
      logger: {
        warn,
      },
    }));

    const { getFirebaseAnalytics } = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(getFirebaseAnalytics()).toBeNull();
    expect(warn).toHaveBeenCalledWith(
      'Firebase web analytics config is incomplete. Set the EXPO_PUBLIC_FIREBASE_* web app values if you want analytics on web.',
    );
  });

  it('warns when the web app id is not a Firebase web app id', () => {
    const warn = jest.fn();

    mockReactNative('web');
    jest.doMock('@/config/env', () => ({
      config: {
        EXPO_PUBLIC_FIREBASE_API_KEY: 'api-key',
        EXPO_PUBLIC_FIREBASE_AUTH_DOMAIN: 'parkly.firebaseapp.com',
        EXPO_PUBLIC_FIREBASE_PROJECT_ID: 'parkly',
        EXPO_PUBLIC_FIREBASE_STORAGE_BUCKET: 'parkly.appspot.com',
        EXPO_PUBLIC_FIREBASE_MESSAGING_SENDER_ID: '123456',
        EXPO_PUBLIC_FIREBASE_APP_ID: '1:123456:ios:abcdef',
        EXPO_PUBLIC_FIREBASE_MEASUREMENT_ID: 'G-123456',
      },
    }));
    jest.doMock('@/utils/logger', () => ({
      logger: {
        warn,
      },
    }));

    const { getFirebaseAnalytics } = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(getFirebaseAnalytics()).toBeNull();
    expect(warn).toHaveBeenCalledWith(
      'EXPO_PUBLIC_FIREBASE_APP_ID does not look like a Firebase web app ID. Expo web analytics requires the config from a registered Firebase web app.',
    );
  });
});

describe('firebase analytics helpers', () => {
  beforeEach(() => {
    jest.resetModules();
    jest.clearAllMocks();
  });

  function mockReactNative(
    os: 'ios' | 'android' | 'web',
    nativeModules: Record<string, unknown> = {},
  ) {
    jest.doMock('react-native', () => ({
      NativeModules: nativeModules,
      Platform: { OS: os },
      TurboModuleRegistry: {
        get: jest.fn((moduleName: string) => nativeModules[moduleName] ?? null),
      },
    }));
  }

  it('logs native analytics events and screen views when available', async () => {
    const nativeApp = { name: 'parkly-native-app' };
    const nativeAnalytics = { name: 'analytics-module' };
    const logEvent = jest.fn(async () => undefined);

    mockReactNative('android', { RNFBAppModule: {}, RNFBAnalyticsModule: {} });
    jest.doMock('@react-native-firebase/app', () => ({
      getApp: jest.fn(() => nativeApp),
    }));
    jest.doMock('@react-native-firebase/analytics', () => ({
      getAnalytics: jest.fn(() => nativeAnalytics),
      logEvent,
    }));

    const { logCustomEvent, setCurrentScreenName } = jest.requireActual(
      '@/services/firebase/analytics',
    ) as typeof import('@/services/firebase/analytics');

    logCustomEvent('parking_search', { result_count: 3 });
    setCurrentScreenName('/(tabs)/explore');
    await Promise.resolve();

    expect(logEvent).toHaveBeenCalledWith(nativeAnalytics, 'parking_search', {
      result_count: 3,
    });
    expect(logEvent).toHaveBeenCalledWith(nativeAnalytics, 'screen_view', {
      screen_class: '/(tabs)/explore',
      screen_name: '/(tabs)/explore',
    });
  });

  it('reports app errors through analytics payloads', async () => {
    const logEvent = jest.fn(async () => undefined);

    mockReactNative('android', { RNFBAppModule: {}, RNFBAnalyticsModule: {} });
    jest.doMock('@react-native-firebase/app', () => ({
      getApp: jest.fn(() => ({ name: 'parkly-native-app' })),
    }));
    jest.doMock('@react-native-firebase/analytics', () => ({
      getAnalytics: jest.fn(() => ({ name: 'analytics-module' })),
      logEvent,
    }));

    const { trackAppError } = jest.requireActual(
      '@/services/firebase/analytics',
    ) as typeof import('@/services/firebase/analytics');

    trackAppError('auth/signIn', {
      code: 'invalid_credentials',
      message: 'Invalid credentials',
      status: 401,
    });
    await Promise.resolve();

    expect(logEvent).toHaveBeenCalledWith({ name: 'analytics-module' }, 'app_error', {
      code: 'invalid_credentials',
      context: 'auth/signIn',
      message: 'Invalid credentials',
      status: 401,
    });
  });

  it('enables crashlytics collection, records non-fatal errors, and syncs the user id', async () => {
    const nativeCrashlytics = { name: 'crashlytics-module' };
    const recordError = jest.fn();
    const setCrashlyticsCollectionEnabled = jest.fn(async () => undefined);
    const setUserId = jest.fn(async () => undefined);

    mockReactNative('ios', { RNFBAppModule: {}, RNFBCrashlyticsModule: {} });
    jest.doMock('@react-native-firebase/app', () => ({
      getApp: jest.fn(() => ({ name: 'parkly-native-app' })),
    }));
    jest.doMock(
      '@react-native-firebase/crashlytics',
      () => ({
        getCrashlytics: jest.fn(() => nativeCrashlytics),
        recordError,
        setCrashlyticsCollectionEnabled,
        setUserId,
      }),
      { virtual: true },
    );

    const { enableCrashlyticsCollection, recordCrashlyticsError, setCrashlyticsUserId } =
      jest.requireActual(
        '@/services/firebase/crashlytics',
      ) as typeof import('@/services/firebase/crashlytics');

    enableCrashlyticsCollection();
    setCrashlyticsUserId('user-123');
    recordCrashlyticsError(new Error('Boom'), { code: 'boom_code' });
    await Promise.resolve();

    expect(setCrashlyticsCollectionEnabled).toHaveBeenCalledWith(nativeCrashlytics, true);
    expect(setUserId).toHaveBeenCalledWith(nativeCrashlytics, 'user-123');
    expect(recordError).toHaveBeenCalledWith(
      nativeCrashlytics,
      expect.objectContaining({ message: 'Boom' }),
      'boom_code',
    );
  });

  it('normalizes reported app errors before tracking them', () => {
    const trackAppError = jest.fn();
    const recordCrashlyticsError = jest.fn();

    jest.doMock('@/services/firebase/analytics', () => ({
      trackAppError,
    }));
    jest.doMock('@/services/firebase/crashlytics', () => ({
      recordCrashlyticsError,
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
    expect(recordCrashlyticsError).toHaveBeenCalledWith(
      expect.objectContaining({
        message: 'auth/signIn | status=401 | Invalid credentials',
        name: 'AppError',
      }),
      { code: undefined },
    );
  });
});
