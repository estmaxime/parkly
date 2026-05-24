import * as Notifications from 'expo-notifications';
import * as SecureStore from 'expo-secure-store';

import {
  registerDevicePushTokenAsync,
  unregisterDevicePushTokenAsync,
} from '@/services/notifications';
import { logger } from '@/utils/logger';

const mockGetAuthDeviceId = jest.fn().mockResolvedValue('test-device-id');

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_URL: 'https://api.parkly.test/api',
  },
}));

jest.mock('@/services/auth/device-id', () => ({
  getAuthDeviceId: (...args: unknown[]) => mockGetAuthDeviceId(...args),
}));

jest.mock('expo-secure-store', () => ({
  WHEN_UNLOCKED_THIS_DEVICE_ONLY: 'WHEN_UNLOCKED_THIS_DEVICE_ONLY',
  deleteItemAsync: jest.fn(async () => undefined),
  getItemAsync: jest.fn(async () => null),
  setItemAsync: jest.fn(async () => undefined),
}));

function mockJsonResponse(ok = true, payload: unknown = { attached: {} }) {
  return {
    json: jest.fn(async () => payload),
    ok,
  } as unknown as Response;
}

describe('notification push token backend sync', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    global.fetch = jest.fn(async () => mockJsonResponse());
    (SecureStore.getItemAsync as jest.Mock).mockResolvedValue(null);
    (
      globalThis as typeof globalThis & {
        expo?: typeof globalThis.expo;
      }
    ).expo = {
      modules: {
        ExpoDevice: {},
        ExpoPushTokenManager: {},
      },
    } as unknown as typeof globalThis.expo;
  });

  it('registers the Expo push token with the backend when Expo modules are JSI-backed', async () => {
    const isRegistered = await registerDevicePushTokenAsync('access-token');

    expect(isRegistered).toBe(true);
    expect(Notifications.getExpoPushTokenAsync).toHaveBeenCalledWith({
      projectId: 'test-project-id',
    });
    expect(SecureStore.setItemAsync).toHaveBeenCalledWith(
      'parkly.push_token',
      'ExponentPushToken[test]',
      expect.any(Object),
    );
    expect(global.fetch).toHaveBeenCalledWith(
      'https://api.parkly.test/api/notifications/push-tokens',
      expect.objectContaining({
        method: 'POST',
      }),
    );

    const [, requestInit] = (global.fetch as jest.Mock).mock.calls[0] as [string, RequestInit];
    expect(requestInit.headers).toMatchObject({
      Accept: 'application/json',
      Authorization: 'Bearer access-token',
      'Content-Type': 'application/json',
    });

    const body = JSON.parse(String(requestInit.body)) as Record<string, unknown>;
    expect(body).toMatchObject({
      device_id: 'test-device-id',
      provider: 'expo',
      token: 'ExponentPushToken[test]',
    });
    expect(['android', 'ios']).toContain(body.platform);
  });

  it('deletes the stored Expo push token from the backend', async () => {
    (SecureStore.getItemAsync as jest.Mock).mockResolvedValue('ExponentPushToken[test]');

    await unregisterDevicePushTokenAsync('access-token');

    expect(global.fetch).toHaveBeenCalledWith(
      'https://api.parkly.test/api/notifications/push-tokens',
      expect.objectContaining({
        method: 'DELETE',
      }),
    );

    const [, requestInit] = (global.fetch as jest.Mock).mock.calls[0] as [string, RequestInit];
    expect(requestInit.headers).toMatchObject({
      Accept: 'application/json',
      Authorization: 'Bearer access-token',
      'Content-Type': 'application/json',
    });

    expect(JSON.parse(String(requestInit.body))).toMatchObject({
      device_id: 'test-device-id',
      provider: 'expo',
      token: 'ExponentPushToken[test]',
    });
    expect(SecureStore.deleteItemAsync).toHaveBeenCalledWith(
      'parkly.push_token',
      expect.any(Object),
    );
  });

  it('returns false when backend registration fails', async () => {
    const warnSpy = jest.spyOn(logger, 'warn').mockImplementation(() => undefined);
    global.fetch = jest.fn(async () =>
      mockJsonResponse(false, {
        message: 'bad token',
      }),
    );

    await expect(registerDevicePushTokenAsync('access-token')).resolves.toBe(false);
    expect(warnSpy).toHaveBeenCalledWith(
      'Push token backend registration failed.',
      expect.any(Error),
    );
    warnSpy.mockRestore();
  });

  it('returns false when native push token registration yields no token', async () => {
    jest.resetModules();
    jest.doMock('@/services/notifications/native', () => ({
      registerForPushNotificationsAsync: jest.fn(async () => null),
    }));

    const { registerDevicePushTokenAsync } = jest.requireActual(
      '@/services/notifications/push-token-api',
    ) as typeof import('@/services/notifications/push-token-api');

    await expect(registerDevicePushTokenAsync('access-token')).resolves.toBe(false);
    expect(global.fetch).not.toHaveBeenCalled();
  });

  it('skips backend deletion when there is no stored push token', async () => {
    (SecureStore.getItemAsync as jest.Mock).mockResolvedValue(null);

    await unregisterDevicePushTokenAsync('access-token');

    expect(global.fetch).not.toHaveBeenCalled();
    expect(SecureStore.deleteItemAsync).not.toHaveBeenCalled();
  });

  it('warns when backend token deletion fails', async () => {
    const warnSpy = jest.spyOn(logger, 'warn').mockImplementation(() => undefined);
    (SecureStore.getItemAsync as jest.Mock).mockResolvedValue('ExponentPushToken[test]');
    global.fetch = jest.fn(async () =>
      mockJsonResponse(false, {
        message: 'delete failed',
      }),
    );

    await unregisterDevicePushTokenAsync('access-token');

    expect(warnSpy).toHaveBeenCalledWith('Push token backend deletion failed.', expect.any(Error));
    expect(SecureStore.deleteItemAsync).not.toHaveBeenCalled();
    warnSpy.mockRestore();
  });

  it('sends Android as the push token platform on Android', async () => {
    jest.resetModules();
    jest.doMock('react-native', () => ({
      Platform: {
        OS: 'android',
      },
    }));
    jest.doMock('@/services/notifications/native', () => ({
      registerForPushNotificationsAsync: jest.fn(async () => 'ExponentPushToken[android]'),
    }));
    jest.doMock('@/services/notifications/storage', () => ({
      deleteStoredPushTokenAsync: jest.fn(async () => undefined),
      readStoredPushTokenAsync: jest.fn(async () => null),
    }));
    jest.doMock('@/services/auth/device-id', () => ({
      getAuthDeviceId: jest.fn(async () => 'android-device-id'),
    }));

    const { registerDevicePushTokenAsync } = jest.requireActual(
      '@/services/notifications/push-token-api',
    ) as typeof import('@/services/notifications/push-token-api');

    await expect(registerDevicePushTokenAsync('access-token')).resolves.toBe(true);

    const [, requestInit] = (global.fetch as jest.Mock).mock.calls[0] as [string, RequestInit];
    expect(JSON.parse(String(requestInit.body))).toMatchObject({
      platform: 'android',
    });
  });
});
