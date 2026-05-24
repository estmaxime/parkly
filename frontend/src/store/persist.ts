import AsyncStorage from '@react-native-async-storage/async-storage';
import * as SecureStore from 'expo-secure-store';
import type { Storage } from 'redux-persist';
import { createTransform } from 'redux-persist';

import { config } from '@/config/env';
import { isAuthUserRole } from '@/services/auth/types';

import type { AuthState } from './slices/auth-slice';

// SecureStore v15+ only allows alphanumeric, ".", "-", "_" in keys.
// redux-persist generates keys like "persist:auth" — sanitize by replacing ":" with "_".
function sanitizeKey(key: string): string {
  return key.replace(/[^a-zA-Z0-9._-]/g, '_');
}

const secureStoreOptions: SecureStore.SecureStoreOptions = {
  keychainService: 'parkly.auth',
  keychainAccessible: SecureStore.WHEN_UNLOCKED_THIS_DEVICE_ONLY,
};

export const secureStorage: Storage = {
  getItem: (key: string) => SecureStore.getItemAsync(sanitizeKey(key), secureStoreOptions),
  setItem: (key: string, value: string) =>
    SecureStore.setItemAsync(sanitizeKey(key), value, secureStoreOptions),
  removeItem: (key: string) => SecureStore.deleteItemAsync(sanitizeKey(key), secureStoreOptions),
};

// Mock-mode sessions are deterministic test fixtures, not real credentials. Keeping them
// in AsyncStorage lets Maestro's clearState reset auth without resetting the iOS Keychain.
export const persistedStorage: Storage =
  config.EXPO_PUBLIC_AUTH_MODE === 'mock' ? AsyncStorage : secureStorage;

type StoredAuthState = Pick<
  AuthState,
  'user' | 'accessToken' | 'refreshToken' | 'profileModePreferences'
>;

/**
 * On rehydration: derive `status` from token presence so we never
 * persist an 'error' or 'loading' state across restarts.
 */
export const authTransform = createTransform<AuthState, StoredAuthState>(
  (inbound) => ({
    user: inbound.user,
    accessToken: inbound.accessToken,
    refreshToken: inbound.refreshToken,
    profileModePreferences: inbound.profileModePreferences,
  }),
  (outbound) => {
    const normalizedUser = outbound.user
      ? {
          ...outbound.user,
          role: isAuthUserRole(outbound.user.role) ? outbound.user.role : 'normal_user',
        }
      : null;

    return {
      ...outbound,
      user: normalizedUser,
      status: outbound.accessToken ? 'authenticated' : 'idle',
      error: null,
      isHydrated: false,
      profileModePreferences: outbound.profileModePreferences ?? {},
    };
  },
  { whitelist: ['auth'] },
);
