import * as Crypto from 'expo-crypto';
import * as SecureStore from 'expo-secure-store';
import * as WebBrowser from 'expo-web-browser';
import { Platform } from 'react-native';

import { startGoogleOAuthIdTokenFlow } from '@/services/auth/google-oauth';

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS: 'ios-client-id',
    EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_ANDROID: 'android-client-id',
    EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI: 'com.dimondev.parkly:/oauth/google/callback',
  },
}));

jest.mock('expo-crypto', () => ({
  CryptoDigestAlgorithm: {
    SHA256: 'SHA-256',
  },
  getRandomBytes: jest.fn((byteCount: number) =>
    Uint8Array.from({ length: byteCount }, (_, index) => (index + 17) % 256),
  ),
  digest: jest.fn(async (_algorithm: string, data: Uint8Array) => {
    const digest = new Uint8Array(32);
    for (let index = 0; index < digest.length; index += 1) {
      digest[index] = data[index % data.length] ?? 0;
    }
    return digest.buffer;
  }),
}));

jest.mock('expo-web-browser', () => ({
  maybeCompleteAuthSession: jest.fn(),
  openAuthSessionAsync: jest.fn(),
}));

jest.mock('expo-secure-store', () => ({
  setItemAsync: jest.fn(),
  getItemAsync: jest.fn(),
  deleteItemAsync: jest.fn(),
}));

describe('google-oauth', () => {
  const originalFetch = global.fetch;
  const originalPlatformOS = Platform.OS;
  const configMock = jest.requireMock('@/config/env').config as Record<string, string | undefined>;
  const originalConfig = { ...configMock };
  const mockFetch = jest.fn();

  beforeAll(() => {
    global.fetch = mockFetch as typeof fetch;
  });

  beforeEach(() => {
    jest.clearAllMocks();
    Object.assign(configMock, originalConfig);
    Object.defineProperty(Platform, 'OS', {
      configurable: true,
      get: () => originalPlatformOS,
    });
    mockFetch.mockResolvedValue({
      ok: true,
      json: async () => ({ id_token: 'google-id-token' }),
    });
  });

  afterAll(() => {
    global.fetch = originalFetch;
    Object.defineProperty(Platform, 'OS', {
      configurable: true,
      get: () => originalPlatformOS,
    });
  });

  function mockPlatformOS(os: typeof Platform.OS) {
    Object.defineProperty(Platform, 'OS', {
      configurable: true,
      get: () => os,
    });
  }

  function persistPkceState(transform: (raw: string) => string = (raw) => raw): {
    getPersistedValue: () => string;
  } {
    let persistedValue = '';

    (SecureStore.setItemAsync as jest.Mock).mockImplementation(
      async (_key: string, value: string) => {
        persistedValue = transform(value);
      },
    );
    (SecureStore.getItemAsync as jest.Mock).mockImplementation(async () => persistedValue);

    return { getPersistedValue: () => persistedValue };
  }

  function mockSuccessfulOAuthCallback(query = 'code=auth-code') {
    (WebBrowser.openAuthSessionAsync as jest.Mock).mockImplementation(async (url: string) => {
      const parsed = new URL(url);
      const state = parsed.searchParams.get('state');
      return {
        type: 'success',
        url: `com.dimondev.parkly:/oauth/google/callback?${query}&state=${state}`,
      };
    });
  }

  it('exchanges an OAuth code for a Google ID token with PKCE S256', async () => {
    persistPkceState();
    mockSuccessfulOAuthCallback();

    const result = await startGoogleOAuthIdTokenFlow();

    expect(result.idToken).toBe('google-id-token');

    const startUrl = (WebBrowser.openAuthSessionAsync as jest.Mock).mock.calls[0][0] as string;
    const parsedStartUrl = new URL(startUrl);

    expect(parsedStartUrl.searchParams.get('code_challenge_method')).toBe('S256');
    expect(parsedStartUrl.searchParams.get('scope')).toBe('openid email profile');
    expect(parsedStartUrl.searchParams.get('response_type')).toBe('code');
    expect(parsedStartUrl.searchParams.get('code_challenge')).toBeTruthy();
    expect(parsedStartUrl.searchParams.get('state')).toBeTruthy();
    expect(Crypto.getRandomBytes).toHaveBeenCalledTimes(2);
    expect(Crypto.digest).toHaveBeenCalledTimes(1);

    const [tokenUrl, tokenRequest] = mockFetch.mock.calls[0] as [string, RequestInit];
    expect(tokenUrl).toBe('https://oauth2.googleapis.com/token');
    expect(tokenRequest.method).toBe('POST');
    expect(tokenRequest.headers).toEqual({ 'Content-Type': 'application/x-www-form-urlencoded' });

    const tokenBody = new URLSearchParams(tokenRequest.body as string);
    expect(tokenBody.get('client_id')).toBe('ios-client-id');
    expect(tokenBody.get('code')).toBe('auth-code');
    expect(tokenBody.get('code_verifier')?.length).toBeGreaterThanOrEqual(43);
    expect(tokenBody.get('grant_type')).toBe('authorization_code');
    expect(tokenBody.get('redirect_uri')).toBe('com.dimondev.parkly:/oauth/google/callback');
  });

  it('rejects callback when OAuth state mismatches', async () => {
    persistPkceState();
    (WebBrowser.openAuthSessionAsync as jest.Mock).mockResolvedValue({
      type: 'success',
      url: 'com.dimondev.parkly:/oauth/google/callback?code=auth-code&state=wrong-state',
    });

    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow('state mismatch');
    expect(mockFetch).not.toHaveBeenCalled();
    expect(SecureStore.deleteItemAsync).toHaveBeenCalledTimes(1);
  });

  it('uses the Android OAuth client id on Android', async () => {
    mockPlatformOS('android');
    persistPkceState();
    mockSuccessfulOAuthCallback();

    await startGoogleOAuthIdTokenFlow();

    const tokenBody = new URLSearchParams(
      (mockFetch.mock.calls[0][1] as RequestInit).body as string,
    );
    expect(tokenBody.get('client_id')).toBe('android-client-id');
  });

  it('rejects unsupported platforms and missing client ids', async () => {
    mockPlatformOS('web');
    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow(
      'Google sign in is supported only on iOS and Android.',
    );

    mockPlatformOS('ios');
    configMock.EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS = '';
    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow(
      'missing OAuth client id for this platform',
    );

    configMock.EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS = undefined;
    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow(
      'missing OAuth client id for this platform',
    );
  });

  it('validates the configured redirect URI before opening the browser', async () => {
    configMock.EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI = 'not a url';
    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow('redirect URI is invalid');

    configMock.EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI = 'https://evil.test/oauth/google/callback';

    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow(
      'redirect URI must use com.dimondev.parkly:/oauth/google/callback',
    );
    expect(WebBrowser.openAuthSessionAsync).not.toHaveBeenCalled();
  });

  it.each([
    [{ type: 'cancel' }, 'Google sign in was cancelled.'],
    [{ type: 'dismiss' }, 'Google sign in was cancelled.'],
    [{ type: 'locked' }, 'Google sign in did not complete.'],
    [{ type: 'success' }, 'Google sign in did not complete.'],
  ])('rejects incomplete browser result %#', async (browserResult, message) => {
    persistPkceState();
    (WebBrowser.openAuthSessionAsync as jest.Mock).mockResolvedValue(browserResult);

    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow(message);
    expect(SecureStore.deleteItemAsync).toHaveBeenCalledTimes(1);
  });

  it('rejects malformed and mismatched callback URLs', async () => {
    persistPkceState();
    (WebBrowser.openAuthSessionAsync as jest.Mock).mockResolvedValueOnce({
      type: 'success',
      url: 'not a url',
    });

    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow('callback URL is invalid');

    jest.clearAllMocks();
    persistPkceState();
    (WebBrowser.openAuthSessionAsync as jest.Mock).mockImplementation(async (url: string) => {
      const state = new URL(url).searchParams.get('state');
      return {
        type: 'success',
        url: `com.dimondev.parkly:/oauth/other?code=auth-code&state=${state}`,
      };
    });

    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow('callback target mismatch');
  });

  it('surfaces OAuth errors returned on the callback URL', async () => {
    persistPkceState();
    mockSuccessfulOAuthCallback('error=access_denied&error_description=Denied');

    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow('Denied');
    expect(mockFetch).not.toHaveBeenCalled();

    jest.clearAllMocks();
    persistPkceState();
    mockSuccessfulOAuthCallback('error=access_denied');

    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow('access_denied');
  });

  it('rejects missing, malformed, expired, and mismatched PKCE state', async () => {
    (SecureStore.setItemAsync as jest.Mock).mockResolvedValue(undefined);
    (SecureStore.getItemAsync as jest.Mock).mockResolvedValue(null);
    mockSuccessfulOAuthCallback();

    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow('PKCE state was not found');

    jest.clearAllMocks();
    persistPkceState(() => '{bad json');
    mockSuccessfulOAuthCallback();
    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow('PKCE state is malformed');

    jest.clearAllMocks();
    persistPkceState(() => 'null');
    mockSuccessfulOAuthCallback();
    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow('PKCE state is malformed');

    jest.clearAllMocks();
    persistPkceState(() => JSON.stringify({ state: 'only-state' }));
    mockSuccessfulOAuthCallback();
    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow('PKCE state is malformed');

    jest.clearAllMocks();
    persistPkceState((raw) =>
      JSON.stringify({
        ...JSON.parse(raw),
        redirectUri: 'https://evil.test/oauth/google/callback',
      }),
    );
    mockSuccessfulOAuthCallback();
    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow(
      'redirect URI must use com.dimondev.parkly:/oauth/google/callback',
    );

    jest.clearAllMocks();
    persistPkceState((raw) =>
      JSON.stringify({
        ...JSON.parse(raw),
        redirectUri: 'com.dimondev.parkly:/oauth/google/callback?variant=1',
      }),
    );
    mockSuccessfulOAuthCallback();
    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow('redirect URI mismatch');

    jest.clearAllMocks();
    persistPkceState((raw) =>
      JSON.stringify({
        ...JSON.parse(raw),
        expiresAt: Date.now() - 1,
      }),
    );
    mockSuccessfulOAuthCallback();
    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow('PKCE state expired');
  });

  it('rejects callbacks without an authorization code', async () => {
    persistPkceState();
    mockSuccessfulOAuthCallback('scope=openid');

    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow(
      'authorization code was not returned',
    );
  });

  it.each([
    [{ error_description: 'Token denied' }, 'Token denied'],
    [{ error: 'invalid_grant' }, 'invalid_grant'],
    [{ error_description: '   ', error: '   ' }, 'Google token exchange failed'],
    [null, 'Google token exchange failed'],
  ])('surfaces token endpoint failures %#', async (payload, message) => {
    persistPkceState();
    mockSuccessfulOAuthCallback();
    mockFetch.mockResolvedValueOnce({
      ok: false,
      json: async () => payload,
    });

    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow(
      `Google sign in failed: ${message}`,
    );
  });

  it('uses a fallback token error when the error response is not JSON', async () => {
    persistPkceState();
    mockSuccessfulOAuthCallback();
    mockFetch.mockResolvedValueOnce({
      ok: false,
      json: async () => {
        throw new Error('bad json');
      },
    });

    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow(
      'Google sign in failed: Google token exchange failed',
    );
  });

  it('rejects token responses that cannot be parsed or do not contain an id token', async () => {
    persistPkceState();
    mockSuccessfulOAuthCallback();
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => {
        throw new Error('bad json');
      },
    });

    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow(
      'Google token response did not include an ID token',
    );

    jest.clearAllMocks();
    persistPkceState();
    mockSuccessfulOAuthCallback();
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ id_token: '   ' }),
    });

    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow(
      'Google token response did not include an ID token',
    );
  });

  it('handles short PKCE byte arrays that require base64 padding', async () => {
    (Crypto.getRandomBytes as jest.Mock)
      .mockReturnValueOnce(Uint8Array.of(251))
      .mockReturnValueOnce(Uint8Array.of(252, 253));
    (Crypto.digest as jest.Mock).mockResolvedValueOnce(Uint8Array.of(254).buffer);
    persistPkceState();
    mockSuccessfulOAuthCallback();

    await expect(startGoogleOAuthIdTokenFlow()).resolves.toEqual({ idToken: 'google-id-token' });

    const authUrl = (WebBrowser.openAuthSessionAsync as jest.Mock).mock.calls[0][0] as string;
    const params = new URL(authUrl).searchParams;
    expect(params.get('state')).toBe('-w');
    expect(params.get('code_challenge')).toBe('_g');
  });

  it('uses the default redirect URI when no override is configured', async () => {
    configMock.EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI = undefined;
    persistPkceState();
    mockSuccessfulOAuthCallback();

    await expect(startGoogleOAuthIdTokenFlow()).resolves.toEqual({ idToken: 'google-id-token' });
    expect(WebBrowser.openAuthSessionAsync).toHaveBeenCalledWith(
      expect.any(String),
      'com.dimondev.parkly:/oauth/google/callback',
    );
  });
});
