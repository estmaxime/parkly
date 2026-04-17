import type { AuthSession, LoginInput, RefreshInput, RegisterInput } from '@/services/auth/types';

import { baseApi } from './base-api';

export const authApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    signUp: build.mutation<AuthSession, RegisterInput>({
      query: (body) => ({ url: '/auth/register', method: 'POST', body }),
    }),
    signIn: build.mutation<AuthSession, LoginInput>({
      query: (body) => ({ url: '/auth/login', method: 'POST', body }),
    }),
    refresh: build.mutation<AuthSession, RefreshInput>({
      query: (body) => ({ url: '/auth/refresh', method: 'POST', body }),
    }),
    signOut: build.mutation<void, void>({
      query: () => ({ url: '/auth/logout', method: 'POST' }),
    }),
  }),
});
