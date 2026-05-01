import type {
  LoginRequestBody,
  LogoutRequestBody,
  RefreshRequestBody,
  RegisterRequestBody,
} from '@/services/auth/types';

import { baseApi } from './base-api';

export const authApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    signUp: build.mutation<unknown, RegisterRequestBody>({
      query: (body) => ({ url: '/auth/register', method: 'POST', body }),
    }),
    signIn: build.mutation<unknown, LoginRequestBody>({
      query: (body) => ({ url: '/auth/login', method: 'POST', body }),
    }),
    refresh: build.mutation<unknown, RefreshRequestBody>({
      query: (body) => ({ url: '/auth/refresh', method: 'POST', body }),
    }),
    signOut: build.mutation<void, LogoutRequestBody>({
      query: (body) => ({ url: '/auth/logout', method: 'POST', body }),
    }),
  }),
});
