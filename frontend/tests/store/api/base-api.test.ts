import type { UnknownAction } from '@reduxjs/toolkit';
import type { BaseQueryApi } from '@reduxjs/toolkit/query';

import { config } from '@/config/env';
import type { AuthUser } from '@/services/auth/types';
import { baseQueryWithReauth, prefixApiUrl } from '@/store/api/base-api';
import { authReducer, type AuthState } from '@/store/slices/auth-slice';

const mockGetAuthDeviceId = jest.fn(async () => 'device-1');

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_URL: 'http://localhost:8080',
  },
}));

jest.mock('@/services/auth/device-id', () => ({
  getAuthDeviceId: () => mockGetAuthDeviceId(),
}));

const AUTH_USER: AuthUser = {
  id: 'user-1',
  email: 'test@parkly.app',
  firstname: 'Test',
  lastname: 'User',
  role: 'parking_owner',
};

const AUTH_STATE: AuthState = {
  status: 'authenticated',
  user: AUTH_USER,
  accessToken: 'expired-access-token',
  refreshToken: 'refresh-token',
  profileModePreferences: {},
  error: null,
  isHydrated: true,
};

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    status,
    headers: {
      'Content-Type': 'application/json',
    },
  });
}

function getFetchUrl(input: RequestInfo | URL): string {
  if (typeof input === 'string') {
    return input;
  }

  if (input instanceof URL) {
    return input.toString();
  }

  return input.url;
}

function getFetchHeader(input: RequestInfo | URL, name: string): string | null {
  if (typeof input === 'string' || input instanceof URL) {
    return null;
  }

  return input.headers.get(name);
}

async function readFetchBody(input: RequestInfo | URL): Promise<unknown> {
  if (typeof input === 'string' || input instanceof URL) {
    return null;
  }

  return input.clone().json();
}

function makeBaseQueryApi(authState: AuthState = AUTH_STATE): {
  api: BaseQueryApi;
  getAuthState: () => AuthState;
} {
  let currentAuthState = authState;
  const abortController = new AbortController();
  const getState = () => ({
    auth: currentAuthState,
  });
  const dispatch = ((action: unknown) => {
    if (typeof action === 'function') {
      return action(dispatch, getState, undefined);
    }

    currentAuthState = authReducer(currentAuthState, action as UnknownAction);
    return action;
  }) as BaseQueryApi['dispatch'];

  return {
    api: {
      abort: abortController.abort.bind(abortController),
      dispatch,
      endpoint: 'testEndpoint',
      extra: undefined,
      forced: false,
      getState,
      signal: abortController.signal,
      type: 'query',
    },
    getAuthState: () => currentAuthState,
  };
}

describe('base API path prefixing', () => {
  it('prefixes relative backend paths with the live /api namespace', () => {
    expect(prefixApiUrl('/auth/register')).toBe('/api/auth/register');
    expect(prefixApiUrl('/auth/register', 'http://localhost:8080')).toBe('/api/auth/register');
    expect(prefixApiUrl('parkings', 'http://localhost:8080')).toBe('/api/parkings');
  });

  it('treats malformed base URLs as missing the API prefix', () => {
    expect(prefixApiUrl('/auth/register', 'not a url')).toBe('/api/auth/register');
  });

  it('does not duplicate the prefix when it is already present', () => {
    expect(prefixApiUrl('/api/auth/register', 'http://localhost:8080')).toBe('/api/auth/register');
  });

  it('does not add the path prefix when the base URL already includes it', () => {
    expect(prefixApiUrl('/auth/register', 'http://localhost:8080/api')).toBe('/auth/register');
  });

  it('leaves absolute URLs unchanged', () => {
    expect(prefixApiUrl('https://example.com/auth/register', 'http://localhost:8080')).toBe(
      'https://example.com/auth/register',
    );
  });
});

describe('base API token refresh', () => {
  const originalFetch = global.fetch;
  let mockFetch: jest.MockedFunction<typeof fetch>;

  beforeEach(() => {
    mockGetAuthDeviceId.mockClear();
    mockFetch = jest.fn() as jest.MockedFunction<typeof fetch>;
    global.fetch = mockFetch;
  });

  afterEach(() => {
    (config as { EXPO_PUBLIC_API_URL?: string }).EXPO_PUBLIC_API_URL = 'http://localhost:8080';
    global.fetch = originalFetch;
  });

  it('refreshes the access token and retries a request after a 401', async () => {
    let protectedCalls = 0;

    mockFetch.mockImplementation(async (input) => {
      const url = getFetchUrl(input);

      if (url.endsWith('/api/protected')) {
        protectedCalls += 1;

        if (protectedCalls === 1) {
          expect(getFetchHeader(input, 'authorization')).toBe('Bearer expired-access-token');
          return jsonResponse({ message: 'invalid or expired token' }, 401);
        }

        expect(getFetchHeader(input, 'authorization')).toBe('Bearer refreshed-access-token');
        return jsonResponse({ ok: true });
      }

      if (url.endsWith('/api/auth/refresh')) {
        expect(getFetchHeader(input, 'authorization')).toBeNull();
        await expect(readFetchBody(input)).resolves.toEqual({
          device_id: 'device-1',
          refresh_token: 'refresh-token',
        });

        return jsonResponse({
          attached: {
            access_token: 'refreshed-access-token',
            refresh_token: 'refreshed-refresh-token',
            user: AUTH_USER,
          },
        });
      }

      return jsonResponse({ message: 'not found' }, 404);
    });

    const { api, getAuthState } = makeBaseQueryApi();
    const result = await baseQueryWithReauth('/protected', api, {});

    expect(result.data).toEqual({ ok: true });
    expect(protectedCalls).toBe(2);
    expect(mockGetAuthDeviceId).toHaveBeenCalledTimes(1);
    expect(getAuthState().accessToken).toBe('refreshed-access-token');
    expect(getAuthState().refreshToken).toBe('refreshed-refresh-token');
  });

  it('clears auth state when token refresh fails', async () => {
    mockFetch.mockImplementation(async (input) => {
      const url = getFetchUrl(input);

      if (url.endsWith('/api/protected')) {
        return jsonResponse({ message: 'invalid or expired token' }, 401);
      }

      if (url.endsWith('/api/auth/refresh')) {
        return jsonResponse({ message: 'invalid refresh token' }, 401);
      }

      return jsonResponse({ message: 'not found' }, 404);
    });

    const { api, getAuthState } = makeBaseQueryApi();
    const result = await baseQueryWithReauth('/protected', api, {});

    expect(result.error).toEqual(expect.objectContaining({ status: 401 }));
    expect(getAuthState().status).toBe('idle');
    expect(getAuthState().accessToken).toBeNull();
    expect(getAuthState().refreshToken).toBeNull();
  });

  it('returns successful requests without refreshing the token', async () => {
    mockFetch.mockResolvedValueOnce(jsonResponse({ ok: true }));

    const { api, getAuthState } = makeBaseQueryApi();
    const result = await baseQueryWithReauth({ url: '/protected', method: 'GET' }, api, {});

    expect(result.data).toEqual({ ok: true });
    expect(mockGetAuthDeviceId).not.toHaveBeenCalled();
    expect(getAuthState().accessToken).toBe('expired-access-token');
  });

  it('does not refresh when the failing request is itself a refresh request', async () => {
    mockFetch.mockResolvedValueOnce(jsonResponse({ message: 'invalid refresh token' }, 401));

    const { api, getAuthState } = makeBaseQueryApi();
    const result = await baseQueryWithReauth('/auth/refresh', api, {});

    expect(result.error).toEqual(expect.objectContaining({ status: 401 }));
    expect(mockFetch).toHaveBeenCalledTimes(1);
    expect(mockGetAuthDeviceId).not.toHaveBeenCalled();
    expect(getAuthState().refreshToken).toBe('refresh-token');
  });

  it('does not attach authorization to absolute refresh requests', async () => {
    mockFetch.mockResolvedValueOnce(jsonResponse({ message: 'invalid refresh token' }, 401));

    const { api } = makeBaseQueryApi();
    await baseQueryWithReauth('https://api.example.test/auth/refresh', api, {});

    expect(getFetchHeader(mockFetch.mock.calls[0][0], 'authorization')).toBeNull();
  });

  it('handles malformed absolute URLs while checking refresh paths', async () => {
    const { api } = makeBaseQueryApi();

    await expect(baseQueryWithReauth('http://[', api, {})).rejects.toThrow('Failed to parse URL');
  });

  it('clears auth state when there is no refresh token', async () => {
    mockFetch.mockResolvedValueOnce(jsonResponse({ message: 'invalid or expired token' }, 401));

    const { api, getAuthState } = makeBaseQueryApi({
      ...AUTH_STATE,
      refreshToken: null,
    });
    const result = await baseQueryWithReauth('/protected', api, {});

    expect(result.error).toEqual(expect.objectContaining({ status: 401 }));
    expect(mockFetch).toHaveBeenCalledTimes(1);
    expect(getAuthState().status).toBe('idle');
  });

  it('clears auth state when refresh returns an invalid session payload', async () => {
    mockFetch.mockImplementation(async (input) => {
      const url = getFetchUrl(input);

      if (url.endsWith('/api/protected')) {
        return jsonResponse({ message: 'invalid or expired token' }, 401);
      }

      if (url.endsWith('/api/auth/refresh')) {
        return jsonResponse({});
      }

      return jsonResponse({ message: 'not found' }, 404);
    });

    const { api, getAuthState } = makeBaseQueryApi();
    const result = await baseQueryWithReauth('/protected', api, {});

    expect(result.error).toEqual(expect.objectContaining({ status: 401 }));
    expect(getAuthState().status).toBe('idle');
  });

  it('uses empty URL and empty user fallbacks during refresh', async () => {
    (config as { EXPO_PUBLIC_API_URL?: string }).EXPO_PUBLIC_API_URL = undefined;
    mockFetch.mockImplementation(async (input) => {
      const url = getFetchUrl(input);

      if (url.endsWith('/api/protected')) {
        return jsonResponse({ message: 'invalid or expired token' }, 401);
      }

      if (url.endsWith('/api/auth/refresh')) {
        return jsonResponse({
          attached: {
            access_token: 'refreshed-access-token',
            refresh_token: 'refreshed-refresh-token',
            user_id: 'fallback-user',
          },
        });
      }

      return jsonResponse({ message: 'not found' }, 404);
    });

    expect(prefixApiUrl('/auth/register')).toBe('/api/auth/register');

    const { api, getAuthState } = makeBaseQueryApi({
      ...AUTH_STATE,
      user: null,
    });
    const result = await baseQueryWithReauth('/protected', api, {});

    expect(result.error).toEqual(expect.objectContaining({ status: 401 }));
    expect(getAuthState().user?.id).toBe('fallback-user');
  });

  it('initializes the base query when the API URL is absent', () => {
    jest.isolateModules(() => {
      jest.doMock('@/config/env', () => ({
        config: {
          EXPO_PUBLIC_API_URL: undefined,
        },
      }));
      jest.doMock('@/services/auth/device-id', () => ({
        getAuthDeviceId: () => mockGetAuthDeviceId(),
      }));

      const isolated =
        jest.requireActual<typeof import('@/store/api/base-api')>('@/store/api/base-api');

      expect(isolated.baseApi.reducerPath).toBe('api');
    });
  });

  it('keeps the session when refresh setup throws', async () => {
    mockGetAuthDeviceId.mockRejectedValueOnce(new Error('device unavailable'));
    mockFetch.mockResolvedValueOnce(jsonResponse({ message: 'invalid or expired token' }, 401));

    const { api, getAuthState } = makeBaseQueryApi();
    const result = await baseQueryWithReauth('/protected', api, {});

    expect(result.error).toEqual({ status: 'CUSTOM_ERROR', error: 'Error: device unavailable' });
    expect(getAuthState()).toEqual(AUTH_STATE);
  });

  it.each([400, 401, 403, 404])(
    'signs the user out when the refresh token is rejected with %i',
    async (status) => {
      mockFetch.mockImplementation(async (input) =>
        getFetchUrl(input).endsWith('/api/auth/refresh')
          ? jsonResponse({ message: 'invalid or expired refresh token' }, status)
          : jsonResponse({ message: 'invalid or expired token' }, 401),
      );

      const { api, getAuthState } = makeBaseQueryApi();
      const result = await baseQueryWithReauth('/protected', api, {});

      expect(result.error).toEqual(expect.objectContaining({ status: 401 }));
      expect(getAuthState().refreshToken).toBeNull();
    },
  );

  it.each<[string, () => Response, unknown]>([
    [
      'the connection is lost',
      () => {
        throw new TypeError('Network request failed');
      },
      'FETCH_ERROR',
    ],
    ['the server fails', () => jsonResponse({ message: 'internal error' }, 500), 500],
    ['the server is restarting', () => jsonResponse({ message: 'unavailable' }, 503), 503],
    ['there are too many requests', () => jsonResponse({ message: 'slow down' }, 429), 429],
    [
      'a gateway answers with a page',
      () => new Response('<html></html>', { status: 502 }),
      'PARSING_ERROR',
    ],
    [
      'a Wi-Fi sign-in page answers',
      () => new Response('<html></html>', { status: 200 }),
      'PARSING_ERROR',
    ],
  ])('keeps the session when %s during a refresh', async (_name, answerRefresh, expectedStatus) => {
    let refreshCalls = 0;
    let protectedCalls = 0;

    mockFetch.mockImplementation(async (input) => {
      if (getFetchUrl(input).endsWith('/api/auth/refresh')) {
        refreshCalls += 1;

        return refreshCalls === 1
          ? answerRefresh()
          : jsonResponse({
              attached: {
                access_token: 'refreshed-access-token',
                refresh_token: 'refreshed-refresh-token',
                user: AUTH_USER,
              },
            });
      }

      protectedCalls += 1;
      return getFetchHeader(input, 'authorization') === 'Bearer refreshed-access-token'
        ? jsonResponse({ ok: true })
        : jsonResponse({ message: 'invalid or expired token' }, 401);
    });

    const { api, getAuthState } = makeBaseQueryApi();
    const failed = await baseQueryWithReauth('/protected', api, {});

    // It reports why the refresh failed, not the 401 that would ask the user to sign in again.
    expect(failed.error).toEqual(expect.objectContaining({ status: expectedStatus }));
    expect(getAuthState()).toEqual(AUTH_STATE);
    // The refresh token works once, so a refresh is never sent again on its own.
    expect(refreshCalls).toBe(1);
    expect(protectedCalls).toBe(1);

    const next = await baseQueryWithReauth('/protected', api, {});

    expect(next.data).toEqual({ ok: true });
    expect(getAuthState().accessToken).toBe('refreshed-access-token');
  });

  it('refreshes after a parsing error with an original 401 status', async () => {
    let protectedCalls = 0;

    mockFetch.mockImplementation(async (input) => {
      const url = getFetchUrl(input);

      if (url.endsWith('/api/protected')) {
        protectedCalls += 1;
        if (protectedCalls === 1) {
          return new Response('not json', {
            headers: { 'Content-Type': 'application/json' },
            status: 401,
          });
        }
        return jsonResponse({ ok: true });
      }

      if (url.endsWith('/api/auth/refresh')) {
        return jsonResponse({
          attached: {
            access_token: 'refreshed-access-token',
            refresh_token: 'refreshed-refresh-token',
            user: AUTH_USER,
          },
        });
      }

      return jsonResponse({ message: 'not found' }, 404);
    });

    const { api, getAuthState } = makeBaseQueryApi();
    const result = await baseQueryWithReauth('/protected', api, {});

    expect(result.data).toEqual({ ok: true });
    expect(protectedCalls).toBe(2);
    expect(getAuthState().accessToken).toBe('refreshed-access-token');
  });

  it('reuses an in-flight refresh request for concurrent 401 responses', async () => {
    let protectedCalls = 0;
    let releaseRefresh: (() => void) | undefined;
    const refreshStarted = new Promise<void>((resolve) => {
      releaseRefresh = resolve;
    });

    mockFetch.mockImplementation(async (input) => {
      const url = getFetchUrl(input);

      if (url.endsWith('/api/protected')) {
        protectedCalls += 1;
        if (protectedCalls <= 2) {
          return jsonResponse({ message: 'invalid or expired token' }, 401);
        }
        return jsonResponse({ ok: true });
      }

      if (url.endsWith('/api/auth/refresh')) {
        await refreshStarted;
        return jsonResponse({
          attached: {
            access_token: 'refreshed-access-token',
            refresh_token: 'refreshed-refresh-token',
            user: AUTH_USER,
          },
        });
      }

      return jsonResponse({ message: 'not found' }, 404);
    });

    const { api } = makeBaseQueryApi();
    const first = baseQueryWithReauth('/protected', api, {});
    const second = baseQueryWithReauth('/protected', api, {});
    await Promise.resolve();
    releaseRefresh?.();

    const results = await Promise.all([first, second]);

    expect(results.map((result) => result.data)).toEqual([{ ok: true }, { ok: true }]);
    expect(mockGetAuthDeviceId).toHaveBeenCalledTimes(1);
  });
});

describe('base API timeouts and retries', () => {
  const originalFetch = global.fetch;
  let mockFetch: jest.MockedFunction<typeof fetch>;

  /** A server that never answers. */
  const hang = (input: RequestInfo | URL) =>
    new Promise<Response>((_resolve, reject) => {
      const { signal } = input as Request;
      signal.addEventListener('abort', () => {
        reject(Object.assign(new Error('Aborted'), { name: 'AbortError' }));
      });
    });

  beforeEach(() => {
    jest.useFakeTimers();
    mockFetch = jest.fn() as jest.MockedFunction<typeof fetch>;
    global.fetch = mockFetch;
  });

  afterEach(() => {
    global.fetch = originalFetch;
    jest.useRealTimers();
  });

  it.each<[string, () => Response]>([
    [
      'a lost connection',
      () => {
        throw new TypeError('Network request failed');
      },
    ],
    ['a 503', () => jsonResponse({ message: 'unavailable' }, 503)],
    ['a gateway page', () => new Response('<html></html>', { status: 504 })],
  ])('tries a read again after %s', async (_name, fail) => {
    mockFetch.mockImplementationOnce(async () => fail());
    mockFetch.mockImplementationOnce(async () => fail());
    mockFetch.mockImplementationOnce(async () => jsonResponse({ ok: true }));

    const request = baseQueryWithReauth('/parkings', makeBaseQueryApi().api, {});
    await jest.advanceTimersByTimeAsync(2_000);

    await expect(request).resolves.toEqual(expect.objectContaining({ data: { ok: true } }));
    expect(mockFetch).toHaveBeenCalledTimes(3);
  });

  it('gives up on a read after three tries', async () => {
    mockFetch.mockImplementation(async () => jsonResponse({ message: 'unavailable' }, 503));

    const request = baseQueryWithReauth(
      { url: '/parkings', method: 'GET' },
      makeBaseQueryApi().api,
      {},
    );
    await jest.advanceTimersByTimeAsync(60_000);

    expect((await request).error).toEqual(expect.objectContaining({ status: 503 }));
    expect(mockFetch).toHaveBeenCalledTimes(3);
  });

  it.each(['POST', 'PATCH', 'PUT', 'DELETE'])('sends a %s only once', async (method) => {
    mockFetch.mockRejectedValue(new TypeError('Network request failed'));

    const request = baseQueryWithReauth({ url: '/bookings', method }, makeBaseQueryApi().api, {});
    await jest.advanceTimersByTimeAsync(60_000);

    expect((await request).error).toEqual(expect.objectContaining({ status: 'FETCH_ERROR' }));
    expect(mockFetch).toHaveBeenCalledTimes(1);
  });

  it.each([404, 429, 500])('does not try a read again after a %i', async (status) => {
    mockFetch.mockImplementation(async () => jsonResponse({ message: 'no' }, status));

    const request = baseQueryWithReauth('/parkings', makeBaseQueryApi().api, {});
    await jest.advanceTimersByTimeAsync(60_000);

    expect((await request).error).toEqual(expect.objectContaining({ status }));
    expect(mockFetch).toHaveBeenCalledTimes(1);
  });

  it('gives up on a server that never answers after 20 seconds, without another try', async () => {
    mockFetch.mockImplementation(hang);
    const onSettled = jest.fn();

    void Promise.resolve(baseQueryWithReauth('/parkings', makeBaseQueryApi().api, {})).then(
      onSettled,
    );

    await jest.advanceTimersByTimeAsync(19_999);
    expect(onSettled).not.toHaveBeenCalled();

    await jest.advanceTimersByTimeAsync(1);
    expect(onSettled).toHaveBeenCalledWith(
      expect.objectContaining({ error: expect.objectContaining({ status: 'FETCH_ERROR' }) }),
    );

    await jest.advanceTimersByTimeAsync(60_000);
    expect(mockFetch).toHaveBeenCalledTimes(1);
  });

  it('gives an upload 60 seconds', async () => {
    mockFetch.mockImplementation(hang);
    const onSettled = jest.fn();

    const upload = { url: '/parkings/1/photos', method: 'POST', body: new FormData() };
    void Promise.resolve(baseQueryWithReauth(upload, makeBaseQueryApi().api, {})).then(onSettled);

    await jest.advanceTimersByTimeAsync(59_999);
    expect(onSettled).not.toHaveBeenCalled();

    await jest.advanceTimersByTimeAsync(1);
    expect(onSettled).toHaveBeenCalled();
  });

  it('stops trying when the request is cancelled', async () => {
    mockFetch.mockRejectedValue(new TypeError('Network request failed'));
    const { api } = makeBaseQueryApi();

    const request = baseQueryWithReauth('/parkings', api, {});
    await jest.advanceTimersByTimeAsync(0);
    api.abort();
    await jest.advanceTimersByTimeAsync(60_000);

    expect((await request).error).toBeDefined();
    expect(mockFetch).toHaveBeenCalledTimes(1);
  });

  it('leaves no timer behind', async () => {
    mockFetch.mockResolvedValue(jsonResponse({ ok: true }));

    await baseQueryWithReauth('/parkings', makeBaseQueryApi().api, {});

    expect(jest.getTimerCount()).toBe(0);
  });
});
