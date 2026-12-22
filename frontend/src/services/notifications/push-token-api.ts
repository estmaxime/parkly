import Constants from 'expo-constants';
import { Platform } from 'react-native';

import { getAuthDeviceId } from '@/services/auth/device-id';
import {
  buildApiUrl,
  extractResponseMessage,
  fetchWithTimeout,
  parseJsonResponse,
} from '@/services/shared/http';
import { logger } from '@/utils/logger';

import { PUSH_REGISTRATION_API_URL_MISSING_MESSAGE, PUSH_REGISTRATION_ENDPOINT } from './constants';
import { registerForPushNotificationsAsync } from './native';
import { deleteStoredPushTokenAsync, readStoredPushTokenAsync } from './storage';
import type { PushTokenPlatform } from './types';

function getPushTokenPlatform(): PushTokenPlatform {
  return Platform.OS === 'android' ? 'android' : 'ios';
}

function getAppVersion() {
  return Constants.expoConfig?.version;
}

export async function registerDevicePushTokenAsync(accessToken: string) {
  const pushToken = await registerForPushNotificationsAsync();
  if (!pushToken) {
    return false;
  }

  try {
    const deviceId = await getAuthDeviceId();
    const response = await fetchWithTimeout(
      buildApiUrl(PUSH_REGISTRATION_ENDPOINT, PUSH_REGISTRATION_API_URL_MISSING_MESSAGE),
      {
        method: 'POST',
        headers: {
          Accept: 'application/json',
          Authorization: `Bearer ${accessToken}`,
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          app_version: getAppVersion(),
          device_id: deviceId,
          platform: getPushTokenPlatform(),
          provider: 'expo',
          token: pushToken,
        }),
      },
    );

    const payload = await parseJsonResponse(response);
    if (!response.ok) {
      throw new Error(extractResponseMessage(payload, 'Push token registration failed.'));
    }

    return true;
  } catch (error) {
    logger.warn('Push token backend registration failed.', error);
    return false;
  }
}

export async function unregisterDevicePushTokenAsync(accessToken: string) {
  try {
    const pushToken = await readStoredPushTokenAsync();
    if (!pushToken) {
      return;
    }

    const deviceId = await getAuthDeviceId();
    const response = await fetchWithTimeout(
      buildApiUrl(PUSH_REGISTRATION_ENDPOINT, PUSH_REGISTRATION_API_URL_MISSING_MESSAGE),
      {
        method: 'DELETE',
        headers: {
          Accept: 'application/json',
          Authorization: `Bearer ${accessToken}`,
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          device_id: deviceId,
          provider: 'expo',
          token: pushToken,
        }),
      },
    );

    const payload = await parseJsonResponse(response);
    if (!response.ok) {
      throw new Error(extractResponseMessage(payload, 'Push token deletion failed.'));
    }

    await deleteStoredPushTokenAsync();
  } catch (error) {
    logger.warn('Push token backend deletion failed.', error);
  }
}
