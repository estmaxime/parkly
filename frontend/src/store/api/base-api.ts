import {
  type BaseQueryApi,
  type BaseQueryFn,
  createApi,
  type FetchArgs,
  fetchBaseQuery,
  type FetchBaseQueryError,
} from '@reduxjs/toolkit/query/react';

import { config } from '@/config/env';
import { getAuthDeviceId } from '@/services/auth/device-id';
import { parseAuthSession } from '@/services/auth/parsers';
import type { AuthSession } from '@/services/auth/types';
import { sessionExpired, sessionRefreshed } from '@/store/actions/auth-session-actions';

const API_PATH_PREFIX = '/api';
const REFRESH_PATH = '/auth/refresh';

type AuthStateForBaseQuery = {
  auth?: {
    accessToken?: string | null;
    refreshToken?: string | null;
    user?: AuthSession['user'] | null;
  };
};

type ParklyBaseQuery = BaseQueryFn<string | FetchArgs, unknown, FetchBaseQueryError>;

let refreshSessionPromise: Promise<AuthSession | null> | null = null;

function getConfiguredApiUrl(): string {
  return config.EXPO_PUBLIC_API_URL ?? '';
}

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

export function prefixApiUrl(url: string, baseUrl: string = getConfiguredApiUrl()): string {
  if (isAbsoluteUrl(url) || baseUrlIncludesApiPrefix(baseUrl)) {
    return url;
  }

  const path = url.startsWith('/') ? url : `/${url}`;
  return path === API_PATH_PREFIX || path.startsWith(`${API_PATH_PREFIX}/`)
    ? path
    : `${API_PATH_PREFIX}${path}`;
}

function getRequestUrl(args: string | FetchArgs): string {
  return typeof args === 'string' ? args : args.url;
}

function isRefreshRequest(args: string | FetchArgs): boolean {
  const url = getRequestUrl(args);
  if (isAbsoluteUrl(url)) {
    try {
      return new URL(url).pathname.endsWith(REFRESH_PATH);
    } catch {
      return false;
    }
  }

  return url === REFRESH_PATH || url.endsWith(REFRESH_PATH);
}

function shouldRefresh(error: FetchBaseQueryError | undefined): boolean {
  if (!error) {
    return false;
  }

  return error.status === 401 || (error.status === 'PARSING_ERROR' && error.originalStatus === 401);
}

function withApiPrefix(args: string | FetchArgs, baseUrl: string): string | FetchArgs {
  if (typeof args === 'string') {
    return prefixApiUrl(args, baseUrl);
  }

  return { ...args, url: prefixApiUrl(args.url, baseUrl) };
}

const rawBaseQuery = fetchBaseQuery({
  baseUrl: getConfiguredApiUrl(),
  prepareHeaders: (headers, { arg, getState }) => {
    const state = getState() as AuthStateForBaseQuery;
    const accessToken = state.auth?.accessToken;

    if (accessToken && !isRefreshRequest(arg)) {
      headers.set('authorization', `Bearer ${accessToken}`);
    }

    return headers;
  },
});

async function refreshAuthSession(
  api: BaseQueryApi,
  extraOptions: Parameters<ParklyBaseQuery>[2],
): Promise<AuthSession | null> {
  if (refreshSessionPromise) {
    return refreshSessionPromise;
  }

  refreshSessionPromise = (async () => {
    const state = api.getState() as AuthStateForBaseQuery;
    const refreshToken = state.auth?.refreshToken;

    if (!refreshToken) {
      api.dispatch(sessionExpired());
      return null;
    }

    try {
      const baseUrl = getConfiguredApiUrl();
      const refreshResult = await rawBaseQuery(
        {
          url: prefixApiUrl(REFRESH_PATH, baseUrl),
          method: 'POST',
          body: {
            device_id: await getAuthDeviceId(),
            refresh_token: refreshToken,
          },
        },
        api,
        extraOptions,
      );

      if (refreshResult.error) {
        api.dispatch(sessionExpired());
        return null;
      }

      const refreshedSession = parseAuthSession(refreshResult.data, state.auth?.user ?? {});
      if (!refreshedSession) {
        api.dispatch(sessionExpired());
        return null;
      }

      api.dispatch(sessionRefreshed(refreshedSession));
      return refreshedSession;
    } catch {
      api.dispatch(sessionExpired());
      return null;
    }
  })().finally(() => {
    refreshSessionPromise = null;
  });

  return refreshSessionPromise;
}

export const baseQueryWithReauth: ParklyBaseQuery = async (args, api, extraOptions) => {
  const baseUrl = getConfiguredApiUrl();
  const requestArgs = withApiPrefix(args, baseUrl);
  let result = await rawBaseQuery(requestArgs, api, extraOptions);

  if (!shouldRefresh(result.error) || isRefreshRequest(args)) {
    return result;
  }

  const session = await refreshAuthSession(api, extraOptions);
  if (!session) {
    return result;
  }

  result = await rawBaseQuery(requestArgs, api, extraOptions);
  return result;
};

export const baseApi = createApi({
  reducerPath: 'api',
  baseQuery: baseQueryWithReauth,
  endpoints: () => ({}),
});
