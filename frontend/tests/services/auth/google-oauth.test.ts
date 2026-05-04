import * as Crypto from 'expo-crypto';
import * as SecureStore from 'expo-secure-store';
import * as WebBrowser from 'expo-web-browser';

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
  const mockFetch = jest.fn();

  beforeAll(() => {
    global.fetch = mockFetch as typeof fetch;
  });

  beforeEach(() => {
    jest.clearAllMocks();
    mockFetch.mockResolvedValue({
      ok: true,
      json: async () => ({ id_token: 'google-id-token' }),
    });
  });

  afterAll(() => {
    global.fetch = originalFetch;
  });

  it('exchanges an OAuth code for a Google ID token with PKCE S256', async () => {
    let persistedValue = '';

    (SecureStore.setItemAsync as jest.Mock).mockImplementation(
      async (_key: string, value: string) => {
        persistedValue = value;
      },
    );
    (SecureStore.getItemAsync as jest.Mock).mockImplementation(async () => persistedValue);
    (WebBrowser.openAuthSessionAsync as jest.Mock).mockImplementation(async (url: string) => {
      const parsed = new URL(url);
      const state = parsed.searchParams.get('state');
      return {
        type: 'success',
        url: `com.dimondev.parkly:/oauth/google/callback?code=auth-code&state=${state}`,
      };
    });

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
    let persistedValue = '';

    (SecureStore.setItemAsync as jest.Mock).mockImplementation(
      async (_key: string, value: string) => {
        persistedValue = value;
      },
    );
    (SecureStore.getItemAsync as jest.Mock).mockImplementation(async () => persistedValue);
    (WebBrowser.openAuthSessionAsync as jest.Mock).mockResolvedValue({
      type: 'success',
      url: 'com.dimondev.parkly:/oauth/google/callback?code=auth-code&state=wrong-state',
    });

    await expect(startGoogleOAuthIdTokenFlow()).rejects.toThrow('state mismatch');
    expect(mockFetch).not.toHaveBeenCalled();
    expect(SecureStore.deleteItemAsync).toHaveBeenCalledTimes(1);
  });
});
