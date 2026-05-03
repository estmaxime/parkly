import type { UnknownAction } from '@reduxjs/toolkit';
import type { BaseQueryApi } from '@reduxjs/toolkit/query';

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
    expect(prefixApiUrl('/auth/register', 'http://localhost:8080')).toBe('/api/auth/register');
    expect(prefixApiUrl('parkings', 'http://localhost:8080')).toBe('/api/parkings');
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
});
