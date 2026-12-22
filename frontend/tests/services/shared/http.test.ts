type HttpModule = typeof import('@/services/shared/http');

function loadHttp(apiUrl?: string | null): HttpModule {
  jest.resetModules();

  if (apiUrl !== undefined) {
    jest.doMock('@/config/env', () => ({
      config: {
        EXPO_PUBLIC_API_URL: apiUrl,
      },
    }));
  } else {
    jest.dontMock('@/config/env');
  }

  // eslint-disable-next-line @typescript-eslint/no-require-imports
  return require('@/services/shared/http') as HttpModule;
}

afterEach(() => {
  jest.dontMock('@/config/env');
  jest.resetModules();
});

describe('resolveBackendUrl', () => {
  it('keeps /api-prefixed paths stable when the base URL already includes /api', () => {
    const { resolveBackendUrl } = loadHttp();

    expect(resolveBackendUrl('/api/chat/ws', 'http://localhost:8080/api').toString()).toBe(
      'http://localhost:8080/api/chat/ws',
    );
  });

  it('resolves root-style paths under the /api base path when needed', () => {
    const { resolveBackendUrl } = loadHttp();

    expect(resolveBackendUrl('/users/123', 'http://localhost:8080/api').toString()).toBe(
      'http://localhost:8080/api/users/123',
    );
  });

  it('keeps root /api paths working when the base URL is the bare host', () => {
    const { resolveBackendUrl } = loadHttp();

    expect(resolveBackendUrl('/api/users/123', 'http://localhost:8080').toString()).toBe(
      'http://localhost:8080/api/users/123',
    );
  });

  it('resolves relative paths under the /api base path', () => {
    const { resolveBackendUrl } = loadHttp();

    expect(resolveBackendUrl('auth/login', 'http://localhost:8080/api').toString()).toBe(
      'http://localhost:8080/api/auth/login',
    );
  });

  it('keeps a trailing slash base path usable', () => {
    const { resolveBackendUrl } = loadHttp();

    expect(resolveBackendUrl('auth/login', 'http://localhost:8080/api/').toString()).toBe(
      'http://localhost:8080/api/auth/login',
    );
  });
});

describe('shared HTTP helpers', () => {
  it('extracts messages from response envelopes and attached payloads', () => {
    const { extractResponseMessage, extractStringField } = loadHttp();

    expect(extractStringField({ message: ' ', error: 'Invalid input' }, ['message', 'error'])).toBe(
      'Invalid input',
    );
    expect(extractResponseMessage({ message: 'Saved' }, 'Fallback')).toBe('Saved');
    expect(extractResponseMessage({ attached: { error: 'Nested failure' } }, 'Fallback')).toBe(
      'Nested failure',
    );
    expect(extractResponseMessage(null, 'Fallback')).toBe('Fallback');
    expect(extractResponseMessage({ attached: null }, 'Fallback')).toBe('Fallback');
  });

  it('extracts RTK Query error messages when present', () => {
    const { extractRtkQueryErrorMessage } = loadHttp();

    expect(extractRtkQueryErrorMessage({ data: { message: 'Nope' } }, 'Fallback')).toBe('Nope');
    expect(extractRtkQueryErrorMessage({ data: { message: '' } }, 'Fallback')).toBe('Fallback');
    expect(extractRtkQueryErrorMessage({ data: {} }, 'Fallback')).toBe('Fallback');
    expect(extractRtkQueryErrorMessage('bad', 'Fallback')).toBe('Fallback');
  });

  it('requires an API URL for URL builders', () => {
    const { requireApiUrl } = loadHttp(null);

    expect(() => requireApiUrl('Missing API URL')).toThrow('Missing API URL');
  });

  it('builds HTTP and WebSocket URLs from configured API URLs', () => {
    const secureHttp = loadHttp('https://api.parkly.test/api');

    expect(secureHttp.buildApiUrl('/users', 'Missing')).toBe('https://api.parkly.test/api/users');
    expect(secureHttp.buildWebSocketUrl('/chat/ws', 'token value', 'Missing')).toBe(
      'wss://api.parkly.test/api/chat/ws?token=token+value',
    );

    const localHttp = loadHttp('http://localhost:8080');
    expect(localHttp.buildWebSocketUrl('/chat/ws', 'abc', 'Missing')).toBe(
      'ws://localhost:8080/chat/ws?token=abc',
    );
  });

  it('returns null for responses with invalid JSON', async () => {
    const { parseJsonResponse } = loadHttp();

    await expect(
      parseJsonResponse({
        json: jest.fn(async () => {
          throw new Error('invalid');
        }),
      } as unknown as Response),
    ).resolves.toBeNull();

    await expect(
      parseJsonResponse({
        json: jest.fn(async () => ({ ok: true })),
      } as unknown as Response),
    ).resolves.toEqual({ ok: true });
  });
});

describe('fetchWithTimeout', () => {
  const originalFetch = global.fetch;

  const hang = (_url: unknown, init?: RequestInit) =>
    new Promise<Response>((_resolve, reject) => {
      init?.signal?.addEventListener('abort', () => {
        reject(Object.assign(new Error('Aborted'), { name: 'AbortError' }));
      });
    });

  beforeEach(() => {
    jest.useFakeTimers();
  });

  afterEach(() => {
    global.fetch = originalFetch;
    jest.useRealTimers();
  });

  it('passes the request on, returns the response and leaves no timer behind', async () => {
    const { fetchWithTimeout } = loadHttp();
    const response = { ok: true } as Response;
    global.fetch = jest.fn(async () => response);

    await expect(fetchWithTimeout('https://api.parkly.test', { method: 'POST' })).resolves.toBe(
      response,
    );
    expect(global.fetch).toHaveBeenCalledWith('https://api.parkly.test', {
      method: 'POST',
      signal: expect.any(AbortSignal),
    });
    expect(jest.getTimerCount()).toBe(0);
  });

  it('fails like a lost connection when the server never answers', async () => {
    const { fetchWithTimeout, REQUEST_TIMEOUT_MS } = loadHttp();
    global.fetch = jest.fn(hang);

    const request = expect(fetchWithTimeout('https://api.parkly.test')).rejects.toThrow(
      new TypeError('Network request timed out'),
    );
    await jest.advanceTimersByTimeAsync(REQUEST_TIMEOUT_MS);
    await request;
  });

  it('passes other errors on unchanged', async () => {
    const { fetchWithTimeout } = loadHttp();
    const error = new TypeError('Network request failed');
    global.fetch = jest.fn(async () => {
      throw error;
    });

    await expect(fetchWithTimeout('https://api.parkly.test')).rejects.toBe(error);
  });
});

describe('withTimeout', () => {
  it('aborts the request when the outer signal is aborted, before or during it', async () => {
    const { withTimeout } = loadHttp();
    const outer = new AbortController();
    const aborted: boolean[] = [];

    await withTimeout(
      async (signal) => {
        outer.abort();
        aborted.push(signal.aborted);
      },
      1_000,
      outer.signal,
    );
    await withTimeout(
      async (signal) => {
        aborted.push(signal.aborted);
      },
      1_000,
      outer.signal,
    );

    expect(aborted).toEqual([true, true]);
  });
});
