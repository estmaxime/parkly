import * as SecureStore from 'expo-secure-store';

const AUTH_DEVICE_ID_KEY = 'parkly_auth_device_id';
const AUTH_DEVICE_STORE_OPTIONS: SecureStore.SecureStoreOptions = {
  keychainService: 'parkly.device',
  keychainAccessible: SecureStore.WHEN_UNLOCKED_THIS_DEVICE_ONLY,
};

let cachedDeviceId: string | null = null;

function isStoredDeviceId(value: string | null): value is string {
  return typeof value === 'string' && value.trim().length > 0;
}

function createDeviceId(): string {
  const randomUUID = globalThis.crypto?.randomUUID;
  if (typeof randomUUID === 'function') {
    return `parkly-${randomUUID.call(globalThis.crypto)}`;
  }

  return `parkly-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 12)}`;
}

export async function getAuthDeviceId(): Promise<string> {
  if (cachedDeviceId) {
    return cachedDeviceId;
  }

  try {
    const storedDeviceId = await SecureStore.getItemAsync(
      AUTH_DEVICE_ID_KEY,
      AUTH_DEVICE_STORE_OPTIONS,
    );

    if (isStoredDeviceId(storedDeviceId)) {
      cachedDeviceId = storedDeviceId;
      return storedDeviceId;
    }
  } catch {
    // If secure storage is unavailable, keep the device id stable for this app session.
  }

  const deviceId = createDeviceId();
  cachedDeviceId = deviceId;

  try {
    await SecureStore.setItemAsync(AUTH_DEVICE_ID_KEY, deviceId, AUTH_DEVICE_STORE_OPTIONS);
  } catch {
    // The generated in-memory id still satisfies backend validation for the active session.
  }

  return deviceId;
}
