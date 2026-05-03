import Constants from 'expo-constants';
import { NativeModules, Platform } from 'react-native';

import { logger } from '@/utils/logger';

import { CHAT_NOTIFICATION_CHANNEL_ID } from './constants';
import { readStoredPushTokenAsync, writeStoredPushTokenAsync } from './storage';
import type { NotificationsModule } from './types';

let didConfigureNotifications = false;
let notificationsModule: NotificationsModule | null | undefined;
let didWarnUnsupportedNotifications = false;

// expo-device is a native module — lazy-load it so a missing native binary
// (simulator rebuild, Expo Go, bare workflow before pod install) doesn't crash
// the entire module graph at import time.
let deviceModule: { isDevice: boolean } | null | undefined;

function getDeviceModule(): { isDevice: boolean } | null {
  if (deviceModule !== undefined) {
    return deviceModule;
  }
  // Guard: expo-device requires ExpoDevice native module.
  // Probe NativeModules before require() to avoid a console-level native error.
  try {
    if (!NativeModules.ExpoDevice) {
      deviceModule = null;
      return null;
    }
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    deviceModule = require('expo-device') as { isDevice: boolean };
  } catch {
    deviceModule = null;
  }
  return deviceModule;
}

function getProjectId() {
  return (
    Constants.easConfig?.projectId ??
    (Constants.expoConfig?.extra?.eas &&
    typeof Constants.expoConfig.extra.eas === 'object' &&
    'projectId' in Constants.expoConfig.extra.eas
      ? String(Constants.expoConfig.extra.eas.projectId)
      : null)
  );
}

function isExpoGoAndroid() {
  return Platform.OS === 'android' && Constants.executionEnvironment === 'storeClient';
}

// Check native module availability without touching expo-notifications at all.
// expo-notifications requires ExpoPushTokenManager; if it isn't linked (Expo Go,
// simulator without a native rebuild, bare workflow before pod install) then
// require('expo-notifications') will throw a native-bridge error that React Native
// reports at the console level even when the JS try-catch catches it.
// Probing NativeModules first is a silent, zero-throw guard.
function isNotificationNativeModuleAvailable(): boolean {
  try {
    return Boolean(NativeModules.ExpoPushTokenManager);
  } catch {
    return false;
  }
}

export function getNotificationsModule() {
  if (notificationsModule !== undefined) {
    return notificationsModule;
  }

  if (isExpoGoAndroid() || !isNotificationNativeModuleAvailable()) {
    notificationsModule = null;
    if (!didWarnUnsupportedNotifications) {
      didWarnUnsupportedNotifications = true;
      logger.warn(
        'Notifications are unavailable in this runtime (native module not linked). ' +
          'Push notifications and in-app alerts will be silently skipped.',
      );
    }
    return notificationsModule;
  }

  try {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    notificationsModule = require('expo-notifications') as NotificationsModule;
  } catch (error) {
    notificationsModule = null;
    if (!didWarnUnsupportedNotifications) {
      didWarnUnsupportedNotifications = true;
      logger.warn('Notifications are unavailable in this runtime.', error);
    }
  }

  return notificationsModule;
}

function configureNotificationHandler(notifications: NotificationsModule) {
  notifications.setNotificationHandler({
    handleNotification: async () => ({
      shouldPlaySound: true,
      shouldSetBadge: false,
      shouldShowBanner: true,
      shouldShowList: true,
    }),
  });
}

export async function initializeNotificationsAsync() {
  if (didConfigureNotifications) {
    return;
  }

  didConfigureNotifications = true;
  const notifications = getNotificationsModule();
  if (!notifications) {
    return;
  }

  configureNotificationHandler(notifications);

  if (Platform.OS !== 'android') {
    return;
  }

  await notifications.setNotificationChannelAsync(CHAT_NOTIFICATION_CHANNEL_ID, {
    name: 'Chat messages',
    description: 'Realtime chat message notifications.',
    importance: notifications.AndroidImportance.HIGH,
    vibrationPattern: [0, 250, 250, 250],
    lockscreenVisibility: notifications.AndroidNotificationVisibility.PUBLIC,
    sound: 'default',
  });
}

export async function registerForPushNotificationsAsync() {
  await initializeNotificationsAsync();

  const device = getDeviceModule();
  if (!device?.isDevice) {
    logger.info('Skipping push token registration on simulator/emulator.');
    return null;
  }

  try {
    const notifications = getNotificationsModule();
    if (!notifications) {
      return null;
    }

    const currentPermissions = await notifications.getPermissionsAsync();
    let status = currentPermissions.status;

    if (status !== 'granted') {
      const requestedPermissions = await notifications.requestPermissionsAsync({
        ios: {
          allowAlert: true,
          allowBadge: true,
          allowSound: true,
        },
      });
      status = requestedPermissions.status;
    }

    if (status !== 'granted') {
      logger.info('Push notification permission was not granted.');
      return null;
    }

    const projectId = getProjectId();
    if (!projectId) {
      logger.warn('Missing Expo projectId. Push token registration skipped.');
      return null;
    }

    const pushToken = (await notifications.getExpoPushTokenAsync({ projectId })).data;
    const storedPushToken = await readStoredPushTokenAsync();

    if (storedPushToken !== pushToken) {
      await writeStoredPushTokenAsync(pushToken);
    }

    return pushToken;
  } catch (error) {
    logger.warn('Push token registration failed.', error);
    return null;
  }
}
