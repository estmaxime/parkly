import AsyncStorage from '@react-native-async-storage/async-storage';
import * as SecureStore from 'expo-secure-store';

import { authTransform, persistedStorage, secureStorage } from '@/store/persist';
import type { AuthState } from '@/store/slices/auth-slice';

jest.mock('expo-secure-store', () => ({
  WHEN_UNLOCKED_THIS_DEVICE_ONLY: 'when-unlocked',
  deleteItemAsync: jest.fn(async () => undefined),
  getItemAsync: jest.fn(async () => 'stored-value'),
  setItemAsync: jest.fn(async () => undefined),
}));

const AUTH_STATE: AuthState = {
  accessToken: 'access-token',
  error: { message: 'old error' },
  isHydrated: true,
  profileModePreferences: {
    'user-1': 'owner',
  },
  refreshToken: 'refresh-token',
  status: 'error',
  user: {
    avatarUrl: null,
    email: 'user@parkly.app',
    firstname: 'Test',
    id: 'user-1',
    lastname: 'User',
    role: 'parking_owner',
  },
};

type PersistTransform = {
  in: (state: AuthState, key: string, fullState: unknown) => Partial<AuthState>;
  out: (state: Partial<AuthState>, key: string, fullState: unknown) => AuthState;
};

describe('store persistence helpers', () => {
  beforeEach(() => {
    jest.clearAllMocks();
  });

  it('sanitizes redux-persist keys before using secure storage', async () => {
    await expect(secureStorage.getItem('persist:auth')).resolves.toBe('stored-value');
    await expect(secureStorage.setItem('persist:auth', 'next-value')).resolves.toBeUndefined();
    await expect(secureStorage.removeItem('persist:auth')).resolves.toBeUndefined();

    const options = {
      keychainAccessible: 'when-unlocked',
      keychainService: 'parkly.auth',
    };
    expect(SecureStore.getItemAsync).toHaveBeenCalledWith('persist_auth', options);
    expect(SecureStore.setItemAsync).toHaveBeenCalledWith('persist_auth', 'next-value', options);
    expect(SecureStore.deleteItemAsync).toHaveBeenCalledWith('persist_auth', options);
  });

  it('uses resettable AsyncStorage for mock-mode app persistence', () => {
    expect(persistedStorage).toBe(AsyncStorage);
  });

  it('persists only durable auth fields', () => {
    const inbound = (authTransform as unknown as PersistTransform).in(AUTH_STATE, 'auth', {});

    expect(inbound).toEqual({
      accessToken: 'access-token',
      profileModePreferences: {
        'user-1': 'owner',
      },
      refreshToken: 'refresh-token',
      user: AUTH_STATE.user,
    });
  });

  it('rehydrates auth state with normalized runtime fields and roles', () => {
    const outbound = (authTransform as unknown as PersistTransform).out(
      {
        accessToken: 'access-token',
        refreshToken: 'refresh-token',
        user: {
          ...AUTH_STATE.user!,
          role: 'unexpected-role' as never,
        },
      },
      'auth',
      {},
    );

    expect(outbound).toMatchObject({
      accessToken: 'access-token',
      error: null,
      isHydrated: false,
      profileModePreferences: {},
      refreshToken: 'refresh-token',
      status: 'authenticated',
      user: expect.objectContaining({
        role: 'normal_user',
      }),
    });

    expect(
      (authTransform as unknown as PersistTransform).out(
        {
          accessToken: null,
          refreshToken: null,
          user: null,
        },
        'auth',
        {},
      ),
    ).toMatchObject({
      profileModePreferences: {},
      status: 'idle',
      user: null,
    });

    expect(
      (authTransform as unknown as PersistTransform).out(
        {
          accessToken: 'access-token',
          refreshToken: 'refresh-token',
          user: AUTH_STATE.user,
        },
        'auth',
        {},
      ),
    ).toMatchObject({
      user: expect.objectContaining({
        role: 'parking_owner',
      }),
    });
  });
});
