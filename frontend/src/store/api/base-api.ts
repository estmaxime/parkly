import { createApi, fetchBaseQuery } from '@reduxjs/toolkit/query/react';

import { config } from '@/config/env';

const API_PATH_PREFIX = '/api';

function isAbsoluteUrl(url: string): boolean {
  return /^[a-z][a-z\d+\-.]*:\/\//i.test(url);
}

function baseUrlIncludesApiPrefix(baseUrl: string): boolean {
  try {
    const pathname = new URL(baseUrl).pathname.replace(/\/+$/, '');
    return pathname === API_PATH_PREFIX || pathname.startsWith(`${API_PATH_PREFIX}/`);
  } catch {
    return false;
  }
}

export function prefixApiUrl(
  url: string,
  baseUrl: string = config.EXPO_PUBLIC_API_URL ?? '',
): string {
  if (isAbsoluteUrl(url) || baseUrlIncludesApiPrefix(baseUrl)) {
    return url;
  }

  const path = url.startsWith('/') ? url : `/${url}`;
  return path === API_PATH_PREFIX || path.startsWith(`${API_PATH_PREFIX}/`)
    ? path
    : `${API_PATH_PREFIX}${path}`;
}

const rawBaseQuery = fetchBaseQuery({
  baseUrl: config.EXPO_PUBLIC_API_URL ?? '',
  prepareHeaders: (headers, { getState }) => {
    const state = getState() as { auth?: { accessToken?: string | null } };
    const accessToken = state.auth?.accessToken;

    if (accessToken) {
      headers.set('authorization', `Bearer ${accessToken}`);
    }

    return headers;
  },
});

export const baseApi = createApi({
  reducerPath: 'api',
  baseQuery: (args, api, extraOptions) => {
    const baseUrl = config.EXPO_PUBLIC_API_URL ?? '';

    if (typeof args === 'string') {
      return rawBaseQuery(prefixApiUrl(args, baseUrl), api, extraOptions);
    }

    return rawBaseQuery({ ...args, url: prefixApiUrl(args.url, baseUrl) }, api, extraOptions);
  },
  endpoints: () => ({}),
});
