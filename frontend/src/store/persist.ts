import * as SecureStore from 'expo-secure-store';
import type { Storage } from 'redux-persist';
import { createTransform } from 'redux-persist';

import type { AuthState } from './slices/auth-slice';

// SecureStore v15+ only allows alphanumeric, ".", "-", "_" in keys.
// redux-persist generates keys like "persist:auth" — sanitize by replacing ":" with "_".
function sanitizeKey(key: string): string {
  return key.replace(/[^a-zA-Z0-9._-]/g, '_');
}

export const secureStorage: Storage = {
  getItem: (key: string) => SecureStore.getItemAsync(sanitizeKey(key)),
  setItem: (key: string, value: string) => SecureStore.setItemAsync(sanitizeKey(key), value),
  removeItem: (key: string) => SecureStore.deleteItemAsync(sanitizeKey(key)),
};

type StoredAuthState = Pick<AuthState, 'user' | 'accessToken' | 'refreshToken'>;

/**
 * On rehydration: derive `status` from token presence so we never
 * persist an 'error' or 'loading' state across restarts.
 */
export const authTransform = createTransform<AuthState, StoredAuthState>(
  (inbound) => ({
    user: inbound.user,
    accessToken: inbound.accessToken,
    refreshToken: inbound.refreshToken,
  }),
  (outbound) => ({
    ...outbound,
    status: outbound.accessToken ? 'authenticated' : 'idle',
    error: null,
    isHydrated: false,
  }),
  { whitelist: ['auth'] },
);
