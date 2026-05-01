import { parseAuthTokens } from '@/services/auth/parsers';
import type { AuthTokens, LoginInput, RegisterInput } from '@/services/auth/types';

import { baseApi } from './base-api';

type LoginRequest = LoginInput & { device_id: string };
type RegisterRequest = RegisterInput & { device_id: string };

interface RefreshRequest {
  refresh_token: string;
  device_id: string;
}

interface LogoutRequest {
  refresh_token: string;
  device_id: string;
}

function transformAuthTokens(payload: unknown): AuthTokens {
  const tokens = parseAuthTokens(payload);
  if (!tokens) {
    throw new Error('Authentication failed: invalid backend response.');
  }

  return tokens;
}

export const authApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    signUp: build.mutation<AuthTokens, RegisterRequest>({
      query: (body) => ({ url: '/auth/register', method: 'POST', body }),
      transformResponse: transformAuthTokens,
    }),
    signIn: build.mutation<AuthTokens, LoginRequest>({
      query: (body) => ({ url: '/auth/login', method: 'POST', body }),
      transformResponse: transformAuthTokens,
    }),
    refresh: build.mutation<AuthTokens, RefreshRequest>({
      query: (body) => ({ url: '/auth/refresh', method: 'POST', body }),
      transformResponse: transformAuthTokens,
    }),
    signOut: build.mutation<void, LogoutRequest>({
      query: (body) => ({ url: '/auth/logout', method: 'POST', body }),
    }),
  }),
});
