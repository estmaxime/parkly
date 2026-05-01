import { createApi, fetchBaseQuery } from '@reduxjs/toolkit/query/react';

import { config } from '@/config/env';
import type { RootState } from '@/store/store';

export const baseApi = createApi({
  reducerPath: 'api',
  baseQuery: fetchBaseQuery({
    baseUrl: config.EXPO_PUBLIC_API_URL ?? '',
    prepareHeaders: (headers, { getState }) => {
      const state = getState() as Partial<RootState>;
      const accessToken = state.auth?.accessToken;

      if (accessToken) {
        headers.set('authorization', `Bearer ${accessToken}`);
      }

      return headers;
    },
  }),
  endpoints: () => ({}),
});
