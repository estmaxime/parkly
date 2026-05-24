type NativeModuleState = {
  constants?: {
    easConfig?: { projectId?: string } | null;
    executionEnvironment?: string;
    expoConfig?: {
      extra?: {
        eas?: { projectId?: string } | null;
      };
      version?: string;
    };
  };
  device?: { isDevice: boolean };
  deviceThrows?: boolean;
  readStoredPushTokenAsync?: jest.Mock;
  notificationsAvailable?: boolean;
  notificationsThrows?: boolean;
  os?: 'android' | 'ios';
  optionalModuleThrows?: boolean;
  writeStoredPushTokenAsync?: jest.Mock;
};

const mockLogger = {
  info: jest.fn(),
  warn: jest.fn(),
};

async function importNativeService(state: NativeModuleState = {}) {
  jest.resetModules();
  jest.doMock('@/utils/logger', () => ({
    logger: mockLogger,
  }));
  jest.doMock('react-native', () => ({
    Platform: {
      OS: state.os ?? 'ios',
    },
  }));
  jest.doMock('expo-constants', () => ({
    __esModule: true,
    default: {
      easConfig: {
        projectId: 'test-project-id',
      },
      expoConfig: {
        extra: {
          eas: {
            projectId: 'fallback-project-id',
          },
        },
      },
      ...state.constants,
    },
  }));
  jest.doMock('expo-modules-core', () => ({
    requireOptionalNativeModule: jest.fn((name: string) => {
      if (state.optionalModuleThrows) {
        throw new Error('probe failed');
      }
      if (name === 'ExpoDevice') {
        return state.device ? {} : null;
      }
      if (name === 'ExpoPushTokenManager') {
        return state.notificationsAvailable === false ? null : {};
      }
      return {};
    }),
  }));
  jest.doMock('expo-device', () => {
    if (state.deviceThrows) {
      throw new Error('device module failed');
    }
    return state.device ?? { isDevice: true };
  });
  jest.doMock('@/services/notifications/storage', () => ({
    readStoredPushTokenAsync: state.readStoredPushTokenAsync ?? jest.fn(async () => null),
    writeStoredPushTokenAsync: state.writeStoredPushTokenAsync ?? jest.fn(async () => undefined),
  }));
  jest.doMock('expo-notifications', () => {
    if (state.notificationsThrows) {
      throw new Error('notifications missing');
    }

    return {
      AndroidImportance: {
        HIGH: 4,
      },
      AndroidNotificationVisibility: {
        PUBLIC: 1,
      },
      addNotificationResponseReceivedListener: jest.fn(() => ({
        remove: jest.fn(),
      })),
      getExpoPushTokenAsync: jest.fn(async () => ({ data: 'ExponentPushToken[test]' })),
      getLastNotificationResponseAsync: jest.fn(async () => null),
      getPermissionsAsync: jest.fn(async () => ({ status: 'granted' })),
      requestPermissionsAsync: jest.fn(async () => ({ status: 'granted' })),
      scheduleNotificationAsync: jest.fn(async () => 'notification-id'),
      setNotificationChannelAsync: jest.fn(async () => undefined),
      setNotificationHandler: jest.fn(),
    };
  });

  return jest.requireActual(
    '@/services/notifications/native',
  ) as typeof import('@/services/notifications/native');
}

describe('native notifications service', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockLogger.info.mockClear();
    mockLogger.warn.mockClear();
  });

  it('returns null and warns once when notifications are unavailable', async () => {
    const service = await importNativeService({ notificationsAvailable: false });

    expect(service.getNotificationsModule()).toBeNull();
    expect(service.getNotificationsModule()).toBeNull();
    expect(mockLogger.warn).toHaveBeenCalledTimes(1);
  });

  it('returns null when optional native module probing throws', async () => {
    const service = await importNativeService({ optionalModuleThrows: true });

    expect(service.getNotificationsModule()).toBeNull();
  });

  it('returns null when notification module loading throws', async () => {
    const service = await importNativeService({ notificationsThrows: true });

    expect(service.getNotificationsModule()).toBeNull();
    expect(mockLogger.warn).toHaveBeenCalledWith(
      'Notifications are unavailable in this runtime.',
      expect.any(Error),
    );
  });

  it('initializes Android notification handling and channel once', async () => {
    const service = await importNativeService({ os: 'android' });
    const notifications = service.getNotificationsModule()!;

    await service.initializeNotificationsAsync();
    await service.initializeNotificationsAsync();

    expect(notifications.setNotificationHandler).toHaveBeenCalledTimes(1);
    const handler = (notifications.setNotificationHandler as jest.Mock).mock.calls[0][0] as {
      handleNotification: () => Promise<unknown>;
    };
    await expect(handler.handleNotification()).resolves.toEqual({
      shouldPlaySound: true,
      shouldSetBadge: false,
      shouldShowBanner: true,
      shouldShowList: true,
    });
    expect(notifications.setNotificationChannelAsync).toHaveBeenCalledWith(
      'chat-messages',
      expect.objectContaining({
        name: 'Chat messages',
      }),
    );
  });

  it('skips Android channel configuration on iOS', async () => {
    const service = await importNativeService({ os: 'ios' });
    const notifications = service.getNotificationsModule()!;

    await service.initializeNotificationsAsync();

    expect(notifications.setNotificationHandler).toHaveBeenCalled();
    expect(notifications.setNotificationChannelAsync).not.toHaveBeenCalled();
  });

  it('skips push token registration on simulators and when notifications are missing', async () => {
    const simulatorService = await importNativeService({ device: { isDevice: false } });

    await expect(simulatorService.registerForPushNotificationsAsync()).resolves.toBeNull();
    expect(mockLogger.info).toHaveBeenCalledWith(
      'Skipping push token registration on simulator/emulator.',
    );

    const missingNotificationsService = await importNativeService({
      device: { isDevice: true },
      notificationsAvailable: false,
    });

    await expect(
      missingNotificationsService.registerForPushNotificationsAsync(),
    ).resolves.toBeNull();
  });

  it('skips push token registration when the device module is missing', async () => {
    const service = await importNativeService();

    await expect(service.registerForPushNotificationsAsync()).resolves.toBeNull();
    expect(mockLogger.info).toHaveBeenCalledWith(
      'Skipping push token registration on simulator/emulator.',
    );
  });

  it('skips push token registration when loading the device module throws', async () => {
    const service = await importNativeService({ device: { isDevice: true }, deviceThrows: true });

    await expect(service.registerForPushNotificationsAsync()).resolves.toBeNull();
    expect(mockLogger.info).toHaveBeenCalledWith(
      'Skipping push token registration on simulator/emulator.',
    );
  });

  it('requests notification permission and handles denial', async () => {
    const service = await importNativeService({ device: { isDevice: true } });
    const notifications = service.getNotificationsModule()!;

    (notifications.getPermissionsAsync as jest.Mock).mockResolvedValueOnce({
      status: 'undetermined',
    });
    (notifications.requestPermissionsAsync as jest.Mock).mockResolvedValueOnce({
      status: 'denied',
    });

    await expect(service.registerForPushNotificationsAsync()).resolves.toBeNull();
    expect(notifications.requestPermissionsAsync).toHaveBeenCalledWith({
      ios: {
        allowAlert: true,
        allowBadge: true,
        allowSound: true,
      },
    });
    expect(mockLogger.info).toHaveBeenCalledWith('Push notification permission was not granted.');
  });

  it('warns when Expo project id is missing', async () => {
    const service = await importNativeService({
      constants: {
        easConfig: null,
        expoConfig: {
          extra: {
            eas: null,
          },
        },
      },
      device: { isDevice: true },
    });

    await expect(service.registerForPushNotificationsAsync()).resolves.toBeNull();
    expect(mockLogger.warn).toHaveBeenCalledWith(
      'Missing Expo projectId. Push token registration skipped.',
    );
  });

  it('uses fallback project id and avoids rewriting unchanged tokens', async () => {
    const writeStoredPushTokenAsync = jest.fn(async () => undefined);
    const service = await importNativeService({
      constants: {
        easConfig: null,
        expoConfig: {
          extra: {
            eas: {
              projectId: 'fallback-project-id',
            },
          },
        },
      },
      device: { isDevice: true },
      readStoredPushTokenAsync: jest.fn(async () => 'ExponentPushToken[test]'),
      writeStoredPushTokenAsync,
    });
    const notifications = service.getNotificationsModule()!;

    await expect(service.registerForPushNotificationsAsync()).resolves.toBe(
      'ExponentPushToken[test]',
    );
    expect(notifications.getExpoPushTokenAsync).toHaveBeenCalledWith({
      projectId: 'fallback-project-id',
    });
    expect(writeStoredPushTokenAsync).not.toHaveBeenCalled();
  });

  it('stores changed push tokens and catches registration failures', async () => {
    const readStoredPushTokenAsync = jest.fn(async () => 'old-token');
    const writeStoredPushTokenAsync = jest.fn(async () => undefined);

    const service = await importNativeService({
      device: { isDevice: true },
      readStoredPushTokenAsync,
      writeStoredPushTokenAsync,
    });

    await expect(service.registerForPushNotificationsAsync()).resolves.toBe(
      'ExponentPushToken[test]',
    );
    expect(writeStoredPushTokenAsync).toHaveBeenCalledWith('ExponentPushToken[test]');

    const failingService = await importNativeService({ device: { isDevice: true } });
    const notifications = failingService.getNotificationsModule()!;
    (notifications.getExpoPushTokenAsync as jest.Mock).mockRejectedValueOnce(
      new Error('token failed'),
    );

    await expect(failingService.registerForPushNotificationsAsync()).resolves.toBeNull();
    expect(mockLogger.warn).toHaveBeenCalledWith(
      'Push token registration failed.',
      expect.any(Error),
    );
  });
});
