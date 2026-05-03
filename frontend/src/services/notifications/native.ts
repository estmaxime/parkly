import Constants from 'expo-constants';
import * as Device from 'expo-device';
import { Platform } from 'react-native';

import { logger } from '@/utils/logger';

import { CHAT_NOTIFICATION_CHANNEL_ID } from './constants';
import { readStoredPushTokenAsync, writeStoredPushTokenAsync } from './storage';
import type { NotificationsModule } from './types';

let didConfigureNotifications = false;
let notificationsModule: NotificationsModule | null | undefined;
let didWarnUnsupportedNotifications = false;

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

export function getNotificationsModule() {
  if (notificationsModule !== undefined) {
    return notificationsModule;
  }

  if (isExpoGoAndroid()) {
    notificationsModule = null;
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

  if (!Device.isDevice) {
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
