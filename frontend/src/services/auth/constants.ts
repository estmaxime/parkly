import type { AuthSession, AuthUser } from './types';

export const MOCK_USER = {
  id: 'mock-user-1',
  email: 'test@parkly.app',
  firstname: 'Test',
  lastname: 'User',
  role: 'normal_user' as const,
};

export const MOCK_ADMIN_USER = {
  id: 'mock-admin-1',
  email: 'admin@parkly.app',
  firstname: 'Admin',
  lastname: 'User',
  role: 'admin' as const,
};

export const MOCK_USER_PASSWORD = 'password123';
export const MOCK_ADMIN_PASSWORD = 'admin12345';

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
