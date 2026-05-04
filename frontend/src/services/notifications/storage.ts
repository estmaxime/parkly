import * as SecureStore from 'expo-secure-store';

import { PUSH_REGISTRATION_STORAGE_KEY } from './constants';

const notificationStoreOptions: SecureStore.SecureStoreOptions = {
  keychainService: 'parkly.notifications',
  keychainAccessible: SecureStore.WHEN_UNLOCKED_THIS_DEVICE_ONLY,
};

export async function readStoredPushTokenAsync() {
  return SecureStore.getItemAsync(PUSH_REGISTRATION_STORAGE_KEY, notificationStoreOptions);
}

export async function writeStoredPushTokenAsync(pushToken: string) {
  await SecureStore.setItemAsync(
    PUSH_REGISTRATION_STORAGE_KEY,
    pushToken,
    notificationStoreOptions,
  );
}

export async function deleteStoredPushTokenAsync() {
  await SecureStore.deleteItemAsync(PUSH_REGISTRATION_STORAGE_KEY, notificationStoreOptions);
}
