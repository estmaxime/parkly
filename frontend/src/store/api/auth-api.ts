import { parseAuthSession } from '@/services/auth/parsers';
import type {
  AuthSession,
  LoginInput,
  LoginRequest,
  LogoutRequest,
  RefreshInput,
  RefreshRequest,
  RegisterInput,
  RegisterRequest,
} from '@/services/auth/types';

import { baseApi } from './base-api';

function transformAuthSession(
  payload: unknown,
  fallbackUser: Partial<AuthSession['user']> = {},
): AuthSession {
  const session = parseAuthSession(payload, fallbackUser);
  if (!session) {
    throw new Error('Authentication failed: invalid backend response.');
  }

  return session;
}

export function buildLoginRequestBody(input: LoginInput, deviceId: string): LoginRequest {
  return {
    ...input,
    device_id: deviceId,
  };
}

export function buildRegisterRequestBody(input: RegisterInput, deviceId: string): RegisterRequest {
  return {
    ...input,
    device_id: deviceId,
  };
}

export function buildRefreshRequestBody(input: RefreshInput, deviceId: string): RefreshRequest {
  return {
    device_id: deviceId,
    refresh_token: input.refreshToken,
  };
}

export function buildLogoutRequestBody(refreshToken: string, deviceId: string): LogoutRequest {
  return {
    device_id: deviceId,
    refresh_token: refreshToken,
  };
}

export const authApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    signUp: build.mutation<AuthSession, RegisterRequest>({
      query: (body) => ({ url: '/auth/register', method: 'POST', body }),
      transformResponse: (payload: unknown, _meta, body) =>
        transformAuthSession(payload, {
          email: body.email,
          firstname: body.firstname,
          lastname: body.lastname,
        }),
    }),
    signIn: build.mutation<AuthSession, LoginRequest>({
      query: (body) => ({ url: '/auth/login', method: 'POST', body }),
      transformResponse: (payload: unknown, _meta, body) =>
        transformAuthSession(payload, { email: body.email }),
    }),
    refresh: build.mutation<AuthSession, RefreshRequest>({
      query: (body) => ({ url: '/auth/refresh', method: 'POST', body }),
      transformResponse: (payload: unknown) => transformAuthSession(payload),
    }),
    signOut: build.mutation<void, LogoutRequest>({
      query: (body) => ({ url: '/auth/logout', method: 'POST', body }),
    }),
  }),
});
