import { config } from '@/config/env';

import type { AuthSession, AuthUser } from './types';

export const MOCK_USER = {
  id: config.EXPO_PUBLIC_MOCK_USER_ID,
  email: config.EXPO_PUBLIC_MOCK_USER_EMAIL,
  firstname: config.EXPO_PUBLIC_MOCK_USER_FIRSTNAME,
  lastname: config.EXPO_PUBLIC_MOCK_USER_LASTNAME,
  role: config.EXPO_PUBLIC_MOCK_USER_ROLE,
};

export const MOCK_ADMIN_USER = {
  id: config.EXPO_PUBLIC_MOCK_ADMIN_ID,
  email: config.EXPO_PUBLIC_MOCK_ADMIN_EMAIL,
  firstname: config.EXPO_PUBLIC_MOCK_ADMIN_FIRSTNAME,
  lastname: config.EXPO_PUBLIC_MOCK_ADMIN_LASTNAME,
  role: config.EXPO_PUBLIC_MOCK_ADMIN_ROLE,
};

export const MOCK_OWNER_USER = {
  id: config.EXPO_PUBLIC_MOCK_OWNER_ID,
  email: config.EXPO_PUBLIC_MOCK_OWNER_EMAIL,
  firstname: config.EXPO_PUBLIC_MOCK_OWNER_FIRSTNAME,
  lastname: config.EXPO_PUBLIC_MOCK_OWNER_LASTNAME,
  role: config.EXPO_PUBLIC_MOCK_OWNER_ROLE,
};

export const MOCK_USER_PASSWORD = config.EXPO_PUBLIC_MOCK_USER_PASSWORD;
export const MOCK_ADMIN_PASSWORD = config.EXPO_PUBLIC_MOCK_ADMIN_PASSWORD;
export const MOCK_OWNER_PASSWORD = config.EXPO_PUBLIC_MOCK_OWNER_PASSWORD;

export const MOCK_DELAY_MS = 800;

export interface MockAuthAccount {
  password: string;
  session: AuthSession;
}

export const MOCK_AUTH_ACCOUNTS: MockAuthAccount[] = [
  {
    password: MOCK_USER_PASSWORD,
    session: {
      user: MOCK_USER,
      accessToken: 'mock-access-token',
      refreshToken: 'mock-refresh-token',
    },
  },
  {
    password: MOCK_ADMIN_PASSWORD,
    session: {
      user: MOCK_ADMIN_USER,
      accessToken: 'mock-admin-access-token',
      refreshToken: 'mock-admin-refresh-token',
    },
  },
  {
    password: MOCK_OWNER_PASSWORD,
    session: {
      user: MOCK_OWNER_USER,
      accessToken: 'mock-owner-access-token',
      refreshToken: 'mock-owner-refresh-token',
    },
  },
];

export function buildMockSession(
  user: AuthUser,
  accessToken: string,
  refreshToken: string,
): AuthSession {
  return {
    user,
    accessToken,
    refreshToken,
  };
}
