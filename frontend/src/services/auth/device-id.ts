import * as SecureStore from 'expo-secure-store';

const DEVICE_ID_KEY = 'parkly.device_id';

let cachedDeviceId: string | null = null;

function createDeviceId() {
  return `device-${Date.now()}-${Math.random().toString(16).slice(2)}-${Math.random()
    .toString(16)
    .slice(2)}`;
}

export async function getAuthDeviceId(): Promise<string> {
  if (cachedDeviceId) {
    return cachedDeviceId;
  }

  const storedDeviceId = await SecureStore.getItemAsync(DEVICE_ID_KEY);
  if (storedDeviceId) {
    cachedDeviceId = storedDeviceId;
    return storedDeviceId;
  }

  const nextDeviceId = createDeviceId();
  await SecureStore.setItemAsync(DEVICE_ID_KEY, nextDeviceId);
  cachedDeviceId = nextDeviceId;
  return nextDeviceId;
}
