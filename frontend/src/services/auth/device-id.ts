import * as Crypto from 'expo-crypto';
import * as SecureStore from 'expo-secure-store';

const AUTH_DEVICE_ID_KEY = 'parkly_auth_device_id';
const AUTH_DEVICE_STORE_OPTIONS: SecureStore.SecureStoreOptions = {
  keychainService: 'parkly.auth.device',
  keychainAccessible: SecureStore.WHEN_UNLOCKED_THIS_DEVICE_ONLY,
};

let cachedDeviceId: string | null = null;

function createAuthDeviceId(): string {
  return `parkly-${Crypto.randomUUID()}`;
}

export async function getAuthDeviceId(): Promise<string> {
  if (cachedDeviceId) {
    return cachedDeviceId;
  }

  const storedDeviceId = await SecureStore.getItemAsync(
    AUTH_DEVICE_ID_KEY,
    AUTH_DEVICE_STORE_OPTIONS,
  );

  if (storedDeviceId) {
    cachedDeviceId = storedDeviceId;
    return storedDeviceId;
  }

  const nextDeviceId = createAuthDeviceId();
  await SecureStore.setItemAsync(AUTH_DEVICE_ID_KEY, nextDeviceId, AUTH_DEVICE_STORE_OPTIONS);
  cachedDeviceId = nextDeviceId;
  return nextDeviceId;
}
