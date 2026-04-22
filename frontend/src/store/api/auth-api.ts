import { parseAuthSession } from '@/services/auth/parsers';
import type { AuthSession, LoginInput, RefreshInput, RegisterInput } from '@/services/auth/types';

import { baseApi } from './base-api';

function transformAuthSession(payload: unknown): AuthSession {
  const session = parseAuthSession(payload);
  if (!session) {
    throw new Error('Authentication failed: invalid backend response.');
  }

  return session;
}

export const authApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    signUp: build.mutation<AuthSession, RegisterInput>({
      query: (body) => ({ url: '/auth/register', method: 'POST', body }),
      transformResponse: transformAuthSession,
    }),
    signIn: build.mutation<AuthSession, LoginInput>({
      query: (body) => ({ url: '/auth/login', method: 'POST', body }),
      transformResponse: transformAuthSession,
    }),
    refresh: build.mutation<AuthSession, RefreshInput>({
      query: (body) => ({ url: '/auth/refresh', method: 'POST', body }),
      transformResponse: transformAuthSession,
    }),
    signOut: build.mutation<void, void>({
      query: () => ({ url: '/auth/logout', method: 'POST' }),
    }),
  }),
});
