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
import { REQUEST_TIMEOUT_MS, UPLOAD_TIMEOUT_MS, withTimeout } from '@/services/shared/http';
import { sessionExpired, sessionRefreshed } from '@/store/actions/auth-session-actions';

const API_PATH_PREFIX = '/api';
const REFRESH_PATH = '/auth/refresh';

/** The longest wait before each new try of a read, and how long after its start one may still begin. */
const READ_RETRY_WAITS_MS = [500, 1_500];
const READ_RETRY_WINDOW_MS = 5_000;

/** The answers to a refresh that mean the session is over: a bad token (400, 401), or no such user. */
const REFRESH_REJECTED_STATUSES: readonly unknown[] = [400, 401, 403, 404];
/** What a gateway or a restarting server answers for a while. A 500 is a bug, which a retry won't fix. */
const TEMPORARY_FAILURE_STATUSES: readonly unknown[] = ['FETCH_ERROR', 502, 503, 504];

type AuthStateForBaseQuery = {
  auth?: {
    accessToken?: string | null;
    refreshToken?: string | null;
    user?: AuthSession['user'] | null;
  };
};

type ParklyBaseQuery = BaseQueryFn<string | FetchArgs, unknown, FetchBaseQueryError>;

/** Without an error, a refresh that didn't work means that the user is signed out. */
type RefreshResult = { refreshed: true } | { refreshed: false; error?: FetchBaseQueryError };

let refreshSessionPromise: Promise<RefreshResult> | null = null;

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

/** The HTTP status of a failed request, also when its body wasn't JSON, or RTK Query's error code. */
function getFailureStatus(error: FetchBaseQueryError): FetchBaseQueryError['status'] {
  return error.status === 'PARSING_ERROR' ? error.originalStatus : error.status;
}

function shouldRefresh(error: FetchBaseQueryError | undefined): boolean {
  return error != null && getFailureStatus(error) === 401;
}

function isTemporaryFailure(error: FetchBaseQueryError | undefined): boolean {
  return error != null && TEMPORARY_FAILURE_STATUSES.includes(getFailureStatus(error));
}

function isRead(args: string | FetchArgs): boolean {
  return typeof args === 'string' || (args.method ?? 'GET').toUpperCase() === 'GET';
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

/** Sends a request once. One that takes too long fails with FETCH_ERROR, like a lost connection. */
const sendRequest: ParklyBaseQuery = (args, api, extraOptions) => {
  const isUpload = typeof args !== 'string' && args.body instanceof FormData;

  return withTimeout(
    async (signal) => rawBaseQuery(args, { ...api, signal }, extraOptions),
    isUpload ? UPLOAD_TIMEOUT_MS : REQUEST_TIMEOUT_MS,
    api.signal,
  );
};

/**
 * Sends a request, and a read again when it fails for a reason that may pass, after a short random
 * wait. Anything else is sent once: when its answer is lost, the server may have done it already,
 * and a second try could book or upload twice. A read that failed slowly isn't tried again either,
 * because the user has waited long enough.
 */
const queryWithRetry: ParklyBaseQuery = async (args, api, extraOptions) => {
  const retryUntil = Date.now() + READ_RETRY_WINDOW_MS;
  let result = await sendRequest(args, api, extraOptions);

  for (const longestWait of READ_RETRY_WAITS_MS) {
    if (!isRead(args) || !isTemporaryFailure(result.error) || Date.now() >= retryUntil) {
      break;
    }

    const wait = (longestWait / 2) * (1 + Math.random());
    await new Promise((resolve) => setTimeout(resolve, wait));

    if (api.signal.aborted) {
      break;
    }

    result = await sendRequest(args, api, extraOptions);
  }

  return result;
};

/**
 * Gets new tokens, once for all the requests that need them. Only an answer that rejects the
 * refresh token signs the user out. When there was no usable answer, the session stays and the next
 * request tries again.
 */
async function refreshAuthSession(
  api: BaseQueryApi,
  extraOptions: Parameters<ParklyBaseQuery>[2],
): Promise<RefreshResult> {
  if (refreshSessionPromise) {
    return refreshSessionPromise;
  }

  refreshSessionPromise = (async (): Promise<RefreshResult> => {
    const state = api.getState() as AuthStateForBaseQuery;
    const refreshToken = state.auth?.refreshToken;

    if (!refreshToken) {
      api.dispatch(sessionExpired());
      return { refreshed: false };
    }

    try {
      const baseUrl = getConfiguredApiUrl();
      const refreshResult = await sendRequest(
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
        if (!REFRESH_REJECTED_STATUSES.includes(getFailureStatus(refreshResult.error))) {
          return { refreshed: false, error: refreshResult.error };
        }

        api.dispatch(sessionExpired());
        return { refreshed: false };
      }

      const refreshedSession = parseAuthSession(refreshResult.data, state.auth?.user ?? {});
      if (!refreshedSession) {
        api.dispatch(sessionExpired());
        return { refreshed: false };
      }

      api.dispatch(sessionRefreshed(refreshedSession));
      return { refreshed: true };
    } catch (error) {
      return { refreshed: false, error: { status: 'CUSTOM_ERROR', error: String(error) } };
    }
  })().finally(() => {
    refreshSessionPromise = null;
  });

  return refreshSessionPromise;
}

export const baseQueryWithReauth: ParklyBaseQuery = async (args, api, extraOptions) => {
  const baseUrl = getConfiguredApiUrl();
  const requestArgs = withApiPrefix(args, baseUrl);
  const result = await queryWithRetry(requestArgs, api, extraOptions);

  if (!shouldRefresh(result.error) || isRefreshRequest(args)) {
    return result;
  }

  const refresh = await refreshAuthSession(api, extraOptions);
  if (refresh.refreshed) {
    return queryWithRetry(requestArgs, api, extraOptions);
  }

  // The user is still signed in when the refresh itself failed, so report that failure and not the
  // 401, which the screens show as "sign in again".
  return refresh.error ? { error: refresh.error } : result;
};

export const baseApi = createApi({
  reducerPath: 'api',
  baseQuery: baseQueryWithReauth,
  endpoints: () => ({}),
});
