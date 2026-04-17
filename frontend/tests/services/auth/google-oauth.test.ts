import * as Crypto from 'expo-crypto';
import * as SecureStore from 'expo-secure-store';
import * as WebBrowser from 'expo-web-browser';

import { startGoogleOAuthAuthorizationCodeFlow } from '@/services/auth/google-oauth';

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
  beforeEach(() => {
    jest.clearAllMocks();
  });

  it('generates OAuth URL with PKCE S256 and minimal scopes', async () => {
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

    const result = await startGoogleOAuthAuthorizationCodeFlow();

    expect(result.code).toBe('auth-code');
    expect(result.codeVerifier.length).toBeGreaterThanOrEqual(43);

    const startUrl = (WebBrowser.openAuthSessionAsync as jest.Mock).mock.calls[0][0] as string;
    const parsedStartUrl = new URL(startUrl);

    expect(parsedStartUrl.searchParams.get('code_challenge_method')).toBe('S256');
    expect(parsedStartUrl.searchParams.get('scope')).toBe('openid email profile');
    expect(parsedStartUrl.searchParams.get('response_type')).toBe('code');
    expect(parsedStartUrl.searchParams.get('code_challenge')).toBeTruthy();
    expect(parsedStartUrl.searchParams.get('state')).toBeTruthy();
    expect(Crypto.getRandomBytes).toHaveBeenCalledTimes(2);
    expect(Crypto.digest).toHaveBeenCalledTimes(1);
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

    await expect(startGoogleOAuthAuthorizationCodeFlow()).rejects.toThrow('state mismatch');
    expect(SecureStore.deleteItemAsync).toHaveBeenCalledTimes(1);
  });
});
