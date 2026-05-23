function setNodeEnv(nodeEnv: string | undefined) {
  Object.assign(process.env, { NODE_ENV: nodeEnv });
}

describe('firebase service bootstrap', () => {
  beforeEach(() => {
    jest.resetModules();
    jest.clearAllMocks();
    jest.dontMock('@/services/firebase/index');
    jest.dontMock('@/services/firebase/analytics');
    jest.dontMock('@/services/firebase/crashlytics');
    jest.dontMock('@/services/firebase/utils');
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

  it('warns when native module probing throws', () => {
    const warn = jest.fn();

    jest.doMock('react-native', () => ({
      NativeModules: {},
      Platform: { OS: 'ios' },
      TurboModuleRegistry: {
        get: jest.fn(() => {
          throw new Error('probe failed');
        }),
      },
    }));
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
  });

  it('handles missing NativeModules while probing native modules', () => {
    const warn = jest.fn();

    jest.doMock('react-native', () => ({
      NativeModules: null,
      Platform: { OS: 'ios' },
      TurboModuleRegistry: {
        get: jest.fn(() => null),
      },
    }));
    jest.doMock('@/utils/logger', () => ({
      logger: {
        warn,
      },
    }));

    const { getFirebaseApp } = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(getFirebaseApp()).toBeNull();
  });

  it('warns when the native Firebase app package cannot be loaded', () => {
    const warn = jest.fn();

    mockReactNative('ios', { RNFBAppModule: {} });
    jest.doMock('@/utils/logger', () => ({
      logger: {
        warn,
      },
    }));
    jest.doMock('@react-native-firebase/app', () => {
      throw new Error('missing native package');
    });

    const { getFirebaseApp } = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(getFirebaseApp()).toBeNull();
    expect(warn).toHaveBeenCalledWith(
      'Native Firebase App module is unavailable. Rebuild and reinstall the native app/dev client after adding @react-native-firebase/app, then open that build.',
    );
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

  it('returns null when the Firebase web app SDK cannot be loaded', () => {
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
    jest.doMock('firebase/app', () => {
      throw new Error('missing web app sdk');
    });

    const { getFirebaseApp } = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(getFirebaseApp()).toBeNull();
  });

  it('uses an existing Firebase web app when one is already initialized', () => {
    const webApp = { name: 'existing-web-app' };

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
      getApps: jest.fn(() => [webApp]),
      getApp: jest.fn(() => webApp),
      initializeApp: jest.fn(),
    }));

    const { getFirebaseApp } = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(getFirebaseApp()).toBe(webApp);
  });
});

describe('firebase analytics helpers', () => {
  beforeEach(() => {
    jest.resetModules();
    jest.clearAllMocks();
    jest.dontMock('@/services/firebase/index');
    jest.dontMock('@/services/firebase/analytics');
    jest.dontMock('@/services/firebase/crashlytics');
    jest.dontMock('@/services/firebase/utils');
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

  it('logs auth lifecycle analytics helpers', async () => {
    const analyticsClient = {
      logEvent: jest.fn(async () => undefined),
      logScreenView: jest.fn(async () => undefined),
    };

    jest.doMock('@/services/firebase/index', () => ({
      getFirebaseAnalytics: jest.fn(() => analyticsClient),
    }));

    const { trackLogin, trackLogout, trackSignup } = jest.requireActual(
      '@/services/firebase/analytics',
    ) as typeof import('@/services/firebase/analytics');

    trackLogin();
    trackSignup();
    trackLogout();
    await Promise.resolve();

    expect(analyticsClient.logEvent).toHaveBeenCalledWith('user_login', undefined);
    expect(analyticsClient.logEvent).toHaveBeenCalledWith('user_signup', undefined);
    expect(analyticsClient.logEvent).toHaveBeenCalledWith('user_logout', undefined);
  });

  it('warns analytics calls in development when analytics is unavailable or rejects', async () => {
    const originalNodeEnv = process.env.NODE_ENV;
    const warn = jest.spyOn(console, 'warn').mockImplementation(() => undefined);

    setNodeEnv('development');
    jest.doMock('@/services/firebase/index', () => ({
      getFirebaseAnalytics: jest.fn(() => null),
    }));

    const unavailableAnalytics = jest.requireActual(
      '@/services/firebase/analytics',
    ) as typeof import('@/services/firebase/analytics');

    unavailableAnalytics.logCustomEvent('offline_event', { value: 1 });
    unavailableAnalytics.setCurrentScreenName('/offline');

    expect(warn).toHaveBeenCalledWith('[Analytics] Event: offline_event', { value: 1 });
    expect(warn).toHaveBeenCalledWith('[Analytics] Screen: /offline');

    jest.resetModules();
    const rejectingAnalytics = {
      logEvent: jest.fn(async () => {
        throw new Error('event failed');
      }),
      logScreenView: jest.fn(async () => {
        throw new Error('screen failed');
      }),
    };
    jest.doMock('@/services/firebase/index', () => ({
      getFirebaseAnalytics: jest.fn(() => rejectingAnalytics),
    }));

    const rejectingHelpers = jest.requireActual(
      '@/services/firebase/analytics',
    ) as typeof import('@/services/firebase/analytics');

    rejectingHelpers.logCustomEvent('rejecting_event');
    rejectingHelpers.setCurrentScreenName('/rejecting');
    await Promise.resolve();
    await Promise.resolve();

    expect(warn).toHaveBeenCalledWith(
      'Failed to log custom event to Firebase Analytics:',
      expect.any(Error),
    );
    expect(warn).toHaveBeenCalledWith(
      'Failed to set current screen in Firebase Analytics:',
      expect.any(Error),
    );

    setNodeEnv(originalNodeEnv);
    warn.mockRestore();
  });

  it('does not warn analytics calls outside development', async () => {
    const originalNodeEnv = process.env.NODE_ENV;
    const warn = jest.spyOn(console, 'warn').mockImplementation(() => undefined);

    setNodeEnv('test');
    jest.doMock('@/services/firebase/index', () => ({
      getFirebaseAnalytics: jest.fn(() => null),
    }));

    const unavailableAnalytics = jest.requireActual(
      '@/services/firebase/analytics',
    ) as typeof import('@/services/firebase/analytics');

    unavailableAnalytics.logCustomEvent('offline_event');
    unavailableAnalytics.setCurrentScreenName('/offline');

    jest.resetModules();
    jest.doMock('@/services/firebase/index', () => ({
      getFirebaseAnalytics: jest.fn(() => ({
        logEvent: jest.fn(async () => {
          throw new Error('event failed');
        }),
        logScreenView: jest.fn(async () => {
          throw new Error('screen failed');
        }),
      })),
    }));

    const rejectingHelpers = jest.requireActual(
      '@/services/firebase/analytics',
    ) as typeof import('@/services/firebase/analytics');

    rejectingHelpers.logCustomEvent('rejecting_event');
    rejectingHelpers.setCurrentScreenName('/rejecting');
    await Promise.resolve();
    await Promise.resolve();

    expect(warn).not.toHaveBeenCalled();
    setNodeEnv(originalNodeEnv);
    warn.mockRestore();
  });

  it('initializes web analytics clients and reports initialization failures', () => {
    const warn = jest.fn();
    const webApp = { name: 'parkly-web-app' };
    const webAnalytics = { name: 'web-analytics' };
    const logEvent = jest.fn();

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
    jest.doMock('@/utils/logger', () => ({
      logger: {
        warn,
      },
    }));
    jest.doMock('firebase/app', () => ({
      getApps: jest.fn(() => []),
      getApp: jest.fn(),
      initializeApp: jest.fn(() => webApp),
    }));
    jest.doMock('firebase/analytics', () => ({
      getAnalytics: jest.fn(() => webAnalytics),
      logEvent,
    }));

    const { getFirebaseAnalytics } = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    const analytics = getFirebaseAnalytics();
    analytics?.logEvent('web_event', { value: 1 });
    analytics?.logScreenView('/web');

    expect(logEvent).toHaveBeenCalledWith(webAnalytics, 'web_event', { value: 1 });
    expect(logEvent).toHaveBeenCalledWith(webAnalytics, 'screen_view', {
      screen_name: '/web',
    });

    jest.resetModules();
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
    jest.doMock('@/utils/logger', () => ({
      logger: {
        warn,
      },
    }));
    jest.doMock('firebase/app', () => ({
      getApps: jest.fn(() => []),
      getApp: jest.fn(),
      initializeApp: jest.fn(() => webApp),
    }));
    jest.doMock('firebase/analytics', () => ({
      getAnalytics: jest.fn(() => {
        throw new Error('analytics init failed');
      }),
      logEvent,
    }));

    const failingModule = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(failingModule.getFirebaseAnalytics()).toBeNull();
    expect(failingModule.getFirebaseAnalytics()).toBeNull();
    expect(warn).toHaveBeenCalledWith(
      'Failed to initialize Firebase web Analytics.',
      expect.any(Error),
    );

    jest.resetModules();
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
      getApps: jest.fn(() => []),
      getApp: jest.fn(),
      initializeApp: jest.fn(() => webApp),
    }));
    jest.doMock('firebase/analytics', () => {
      throw new Error('missing web analytics sdk');
    });

    const missingAnalyticsSdk = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(missingAnalyticsSdk.getFirebaseAnalytics()).toBeNull();
  });

  it('warns when native analytics is unavailable or fails to initialize', () => {
    const warn = jest.fn();

    mockReactNative('ios', { RNFBAppModule: {} });
    jest.doMock('@/utils/logger', () => ({
      logger: {
        warn,
      },
    }));
    jest.doMock('@react-native-firebase/app', () => ({
      getApp: jest.fn(() => ({ name: 'native-app' })),
    }));

    const missingAnalytics = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(missingAnalytics.getFirebaseAnalytics()).toBeNull();
    expect(warn).toHaveBeenCalledWith(
      'Native Firebase Analytics module is unavailable. Rebuild and reinstall the native app/dev client after adding @react-native-firebase/analytics, then open that build.',
    );

    jest.resetModules();
    mockReactNative('ios', { RNFBAppModule: {}, RNFBAnalyticsModule: {} });
    jest.doMock('@/utils/logger', () => ({
      logger: {
        warn,
      },
    }));
    jest.doMock('@react-native-firebase/app', () => ({
      getApp: jest.fn(() => ({ name: 'native-app' })),
    }));
    jest.doMock('@react-native-firebase/analytics', () => ({
      getAnalytics: jest.fn(() => {
        throw new Error('analytics init failed');
      }),
      logEvent: jest.fn(),
    }));

    const failingAnalytics = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(failingAnalytics.getFirebaseAnalytics()).toBeNull();
    expect(failingAnalytics.getFirebaseAnalytics()).toBeNull();
    expect(warn).toHaveBeenCalledWith(
      'Failed to initialize native Firebase Analytics.',
      expect.any(Error),
    );

    jest.resetModules();
    mockReactNative('ios', { RNFBAppModule: {}, RNFBAnalyticsModule: {} });
    jest.doMock('@react-native-firebase/app', () => ({
      getApp: jest.fn(() => ({ name: 'native-app' })),
    }));
    jest.doMock('@react-native-firebase/analytics', () => {
      throw new Error('analytics package missing');
    });

    const missingAnalyticsPackage = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(missingAnalyticsPackage.getFirebaseAnalytics()).toBeNull();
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

  it('handles unavailable and failing crashlytics clients', async () => {
    const originalNodeEnv = process.env.NODE_ENV;
    const warn = jest.spyOn(console, 'warn').mockImplementation(() => undefined);

    setNodeEnv('development');
    jest.doMock('@/services/firebase/index', () => ({
      getFirebaseCrashlytics: jest.fn(() => null),
    }));

    const unavailableCrashlytics = jest.requireActual(
      '@/services/firebase/crashlytics',
    ) as typeof import('@/services/firebase/crashlytics');

    unavailableCrashlytics.enableCrashlyticsCollection();
    unavailableCrashlytics.setCrashlyticsUserId('user-1');
    unavailableCrashlytics.recordCrashlyticsError(new Error('Offline'));

    expect(warn).toHaveBeenCalledWith('[Crashlytics] Error:', 'Offline');

    jest.resetModules();
    const crashlyticsClient = {
      recordError: jest.fn(() => {
        throw new Error('record failed');
      }),
      setCollectionEnabled: jest.fn(async () => {
        throw new Error('collection failed');
      }),
      setUserId: jest.fn(async () => {
        throw new Error('user failed');
      }),
    };
    jest.doMock('@/services/firebase/index', () => ({
      getFirebaseCrashlytics: jest.fn(() => crashlyticsClient),
    }));

    const failingCrashlytics = jest.requireActual(
      '@/services/firebase/crashlytics',
    ) as typeof import('@/services/firebase/crashlytics');

    failingCrashlytics.enableCrashlyticsCollection();
    failingCrashlytics.setCrashlyticsUserId(null);
    failingCrashlytics.recordCrashlyticsError(new Error('Boom'));
    await Promise.resolve();
    await Promise.resolve();

    expect(crashlyticsClient.setUserId).toHaveBeenCalledWith('');
    expect(warn).toHaveBeenCalledWith(
      'Failed to enable Firebase Crashlytics collection:',
      expect.any(Error),
    );
    expect(warn).toHaveBeenCalledWith(
      'Failed to set Firebase Crashlytics user id:',
      expect.any(Error),
    );
    expect(warn).toHaveBeenCalledWith(
      'Failed to record Firebase Crashlytics error:',
      expect.any(Error),
    );

    setNodeEnv(originalNodeEnv);
    warn.mockRestore();
  });

  it('does not warn crashlytics failures outside development', async () => {
    const originalNodeEnv = process.env.NODE_ENV;
    const warn = jest.spyOn(console, 'warn').mockImplementation(() => undefined);

    setNodeEnv('test');
    jest.doMock('@/services/firebase/index', () => ({
      getFirebaseCrashlytics: jest.fn(() => null),
    }));

    const unavailableCrashlytics = jest.requireActual(
      '@/services/firebase/crashlytics',
    ) as typeof import('@/services/firebase/crashlytics');

    unavailableCrashlytics.recordCrashlyticsError(new Error('Offline'));

    jest.resetModules();
    jest.doMock('@/services/firebase/index', () => ({
      getFirebaseCrashlytics: jest.fn(() => ({
        recordError: jest.fn(() => {
          throw new Error('record failed');
        }),
        setCollectionEnabled: jest.fn(async () => {
          throw new Error('collection failed');
        }),
        setUserId: jest.fn(async () => {
          throw new Error('user failed');
        }),
      })),
    }));

    const failingCrashlytics = jest.requireActual(
      '@/services/firebase/crashlytics',
    ) as typeof import('@/services/firebase/crashlytics');

    failingCrashlytics.enableCrashlyticsCollection();
    failingCrashlytics.setCrashlyticsUserId('user-1');
    failingCrashlytics.recordCrashlyticsError(new Error('Boom'));
    await Promise.resolve();
    await Promise.resolve();

    expect(warn).not.toHaveBeenCalled();
    setNodeEnv(originalNodeEnv);
    warn.mockRestore();
  });

  it('returns null for crashlytics on web and warns for missing or failing native modules', () => {
    const warn = jest.fn();

    mockReactNative('web');
    const webModule = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');
    expect(webModule.getFirebaseCrashlytics()).toBeNull();

    jest.resetModules();
    mockReactNative('ios', { RNFBAppModule: {} });
    jest.doMock('@/utils/logger', () => ({
      logger: {
        warn,
      },
    }));
    jest.doMock('@react-native-firebase/app', () => ({
      getApp: jest.fn(() => ({ name: 'native-app' })),
    }));

    const missingCrashlytics = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(missingCrashlytics.getFirebaseCrashlytics()).toBeNull();
    expect(warn).toHaveBeenCalledWith(
      'Native Firebase Crashlytics module is unavailable. Rebuild and reinstall the native app/dev client after adding @react-native-firebase/crashlytics, then open that build.',
    );

    jest.resetModules();
    mockReactNative('ios', { RNFBAppModule: {}, RNFBCrashlyticsModule: {} });
    jest.doMock('@/utils/logger', () => ({
      logger: {
        warn,
      },
    }));
    jest.doMock('@react-native-firebase/app', () => ({
      getApp: jest.fn(() => ({ name: 'native-app' })),
    }));
    jest.doMock('@react-native-firebase/crashlytics', () => ({
      getCrashlytics: jest.fn(() => {
        throw new Error('crashlytics init failed');
      }),
      recordError: jest.fn(),
      setCrashlyticsCollectionEnabled: jest.fn(),
      setUserId: jest.fn(),
    }));

    const failingCrashlytics = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(failingCrashlytics.getFirebaseCrashlytics()).toBeNull();
    expect(failingCrashlytics.getFirebaseCrashlytics()).toBeNull();
    expect(warn).toHaveBeenCalledWith(
      'Failed to initialize native Firebase Crashlytics.',
      expect.any(Error),
    );

    jest.resetModules();
    mockReactNative('ios', { RNFBAppModule: {} });
    jest.doMock('@react-native-firebase/app', () => ({
      getApp: jest.fn(() => {
        throw new Error('no app');
      }),
    }));

    const missingAppCrashlytics = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(missingAppCrashlytics.getFirebaseCrashlytics()).toBeNull();

    jest.resetModules();
    mockReactNative('ios', { RNFBAppModule: {}, RNFBCrashlyticsModule: {} });
    jest.doMock('@react-native-firebase/app', () => ({
      getApp: jest.fn(() => ({ name: 'native-app' })),
    }));
    jest.doMock('@react-native-firebase/crashlytics', () => {
      throw new Error('crashlytics package missing');
    });

    const missingCrashlyticsPackage = jest.requireActual(
      '@/services/firebase/index',
    ) as typeof import('@/services/firebase/index');

    expect(missingCrashlyticsPackage.getFirebaseCrashlytics()).toBeNull();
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

  it('preserves original error names and stacks in crashlytics reports', () => {
    const trackAppError = jest.fn();
    const recordCrashlyticsError = jest.fn();
    const error = new TypeError('Broken input');
    error.stack = 'TypeError: Broken input\n    at test';

    jest.doMock('@/services/firebase/analytics', () => ({
      trackAppError,
    }));
    jest.doMock('@/services/firebase/crashlytics', () => ({
      recordCrashlyticsError,
    }));

    const { reportError } = jest.requireActual(
      '@/services/firebase/utils',
    ) as typeof import('@/services/firebase/utils');

    reportError(error, 'profile/update');

    expect(recordCrashlyticsError).toHaveBeenCalledWith(
      expect.objectContaining({
        message: 'profile/update | Broken input',
        name: 'TypeError',
        stack: error.stack,
      }),
      { code: undefined },
    );
  });

  it('uses null analytics payload fallbacks for missing optional app error fields', () => {
    const logEvent = jest.fn();

    jest.doMock('@/services/firebase/index', () => ({
      getFirebaseAnalytics: jest.fn(() => ({
        logEvent,
        logScreenView: jest.fn(),
      })),
    }));

    const { trackAppError } = jest.requireActual(
      '@/services/firebase/analytics',
    ) as typeof import('@/services/firebase/analytics');

    trackAppError(undefined, {
      message: 'Boom',
    });

    expect(logEvent).toHaveBeenCalledWith('app_error', {
      code: null,
      context: null,
      message: 'Boom',
      status: null,
    });
  });

  it('reports errors without an explicit context', () => {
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

    reportError(new Error('No context'));

    expect(trackAppError).toHaveBeenCalledWith(undefined, {
      code: undefined,
      message: 'No context',
      status: undefined,
    });
    expect(recordCrashlyticsError).toHaveBeenCalledWith(
      expect.objectContaining({
        message: 'No context',
      }),
      { code: undefined },
    );
  });

  it('swallows failures while reporting errors', () => {
    jest.doMock('@/services/firebase/analytics', () => ({
      trackAppError: jest.fn(() => {
        throw new Error('analytics failed');
      }),
    }));
    jest.doMock('@/services/firebase/crashlytics', () => ({
      recordCrashlyticsError: jest.fn(),
    }));

    const { reportError } = jest.requireActual(
      '@/services/firebase/utils',
    ) as typeof import('@/services/firebase/utils');

    expect(() => reportError('context', new Error('Boom'))).not.toThrow();
  });
});
