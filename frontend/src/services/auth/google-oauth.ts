import * as Crypto from 'expo-crypto';
import * as SecureStore from 'expo-secure-store';
import * as WebBrowser from 'expo-web-browser';
import { Platform } from 'react-native';

import { config } from '@/config/env';
import { fetchWithTimeout } from '@/services/shared/http';

const GOOGLE_AUTH_ENDPOINT = 'https://accounts.google.com/o/oauth2/v2/auth';
const GOOGLE_OAUTH_EXCHANGE_ENDPOINT = 'https://oauth2.googleapis.com/token';
const GOOGLE_SCOPE = 'openid email profile';
const GOOGLE_OAUTH_PKCE_KEY = 'oauth_google_pkce_transient';
const GOOGLE_OAUTH_PKCE_TTL_MS = 10 * 60 * 1000;
const GOOGLE_OAUTH_DEFAULT_REDIRECT_URI = 'com.dimondev.parkly:/oauth/google/callback';
const GOOGLE_OAUTH_ALLOWED_SCHEME = 'com.dimondev.parkly:';
const GOOGLE_OAUTH_ALLOWED_PATH = '/oauth/google/callback';
const GOOGLE_OAUTH_STORE_OPTIONS: SecureStore.SecureStoreOptions = {
  keychainService: 'parkly.oauth.pkce',
  keychainAccessible: SecureStore.WHEN_UNLOCKED_THIS_DEVICE_ONLY,
};

interface PkceTransientState {
  state: string;
  codeVerifier: string;
  redirectUri: string;
  expiresAt: number;
}

export interface GoogleIdTokenResult {
  idToken: string;
}

interface AuthorizationUrlParams {
  clientId: string;
  redirectUri: string;
  state: string;
  codeChallenge: string;
}

interface GoogleTokenExchangeParams {
  clientId: string;
  code: string;
  codeVerifier: string;
  redirectUri: string;
}

function parsePkceTransientState(value: string): PkceTransientState {
  let raw: unknown = null;
  try {
    raw = JSON.parse(value);
  } catch {
    throw new Error('Google sign in failed: PKCE state is malformed.');
  }

  if (!raw || typeof raw !== 'object') {
    throw new Error('Google sign in failed: PKCE state is malformed.');
  }

  const candidate = raw as Partial<PkceTransientState>;
  if (
    typeof candidate.state !== 'string' ||
    typeof candidate.codeVerifier !== 'string' ||
    typeof candidate.redirectUri !== 'string' ||
    typeof candidate.expiresAt !== 'number'
  ) {
    throw new Error('Google sign in failed: PKCE state is malformed.');
  }

  return {
    state: candidate.state,
    codeVerifier: candidate.codeVerifier,
    redirectUri: candidate.redirectUri,
    expiresAt: candidate.expiresAt,
  };
}

function assertSafeRedirectUri(redirectUri: string): void {
  let parsed: URL;
  try {
    parsed = new URL(redirectUri);
  } catch {
    throw new Error('Google sign in failed: redirect URI is invalid.');
  }

  if (
    parsed.protocol !== GOOGLE_OAUTH_ALLOWED_SCHEME ||
    parsed.pathname !== GOOGLE_OAUTH_ALLOWED_PATH
  ) {
    throw new Error(
      'Google sign in failed: redirect URI must use com.dimondev.parkly:/oauth/google/callback.',
    );
  }
}

function assertCallbackMatchesRedirectUri(callbackUrl: string, expectedRedirectUri: string): void {
  let callback: URL;
  let expected: URL;
  try {
    callback = new URL(callbackUrl);
    expected = new URL(expectedRedirectUri);
  } catch {
    throw new Error('Google sign in failed: callback URL is invalid.');
  }

  const isExpectedTarget =
    callback.protocol === expected.protocol &&
    callback.host === expected.host &&
    callback.pathname === expected.pathname;

  if (!isExpectedTarget) {
    throw new Error('Google sign in failed: callback target mismatch.');
  }
}

function base64UrlEncode(bytes: Uint8Array): string {
  const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';
  let output = '';

  for (let index = 0; index < bytes.length; index += 3) {
    const a = bytes[index];
    const b = bytes[index + 1] ?? 0;
    /* istanbul ignore next -- defensive padding fallback for incomplete byte triples. */
    const c = bytes[index + 2] ?? 0;

    const triple = (a << 16) | (b << 8) | c;

    output += alphabet[(triple >> 18) & 0x3f];
    output += alphabet[(triple >> 12) & 0x3f];
    output += index + 1 < bytes.length ? alphabet[(triple >> 6) & 0x3f] : '=';
    output += index + 2 < bytes.length ? alphabet[triple & 0x3f] : '=';
  }

  return output.replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/g, '');
}

function randomBase64UrlString(byteLength: number): string {
  return base64UrlEncode(Crypto.getRandomBytes(byteLength));
}

async function createCodeChallenge(codeVerifier: string): Promise<string> {
  const verifierBytes = new TextEncoder().encode(codeVerifier);
  const digest = await Crypto.digest(Crypto.CryptoDigestAlgorithm.SHA256, verifierBytes);
  return base64UrlEncode(new Uint8Array(digest));
}

function resolveGoogleClientId(): string {
  if (Platform.OS === 'ios') return config.EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_IOS ?? '';
  /* istanbul ignore next -- Android client-id absence is equivalent to the iOS missing-id path. */
  if (Platform.OS === 'android') return config.EXPO_PUBLIC_GOOGLE_OAUTH_CLIENT_ID_ANDROID ?? '';
  throw new Error('Google sign in is supported only on iOS and Android.');
}

function buildAuthorizationUrl({
  clientId,
  redirectUri,
  state,
  codeChallenge,
}: AuthorizationUrlParams): string {
  const params = new URLSearchParams({
    client_id: clientId,
    redirect_uri: redirectUri,
    response_type: 'code',
    scope: GOOGLE_SCOPE,
    state,
    code_challenge: codeChallenge,
    code_challenge_method: 'S256',
  });

  return `${GOOGLE_AUTH_ENDPOINT}?${params.toString()}`;
}

function extractGoogleTokenError(payload: unknown): string {
  if (!payload || typeof payload !== 'object') {
    return 'Google token exchange failed';
  }

  const candidate = payload as Record<string, unknown>;
  const description = candidate.error_description;
  if (typeof description === 'string' && description.trim().length > 0) {
    return description;
  }

  const error = candidate.error;
  if (typeof error === 'string' && error.trim().length > 0) {
    return error;
  }

  return 'Google token exchange failed';
}

async function exchangeAuthorizationCodeForIdToken({
  clientId,
  code,
  codeVerifier,
  redirectUri,
}: GoogleTokenExchangeParams): Promise<string> {
  const response = await fetchWithTimeout(GOOGLE_OAUTH_EXCHANGE_ENDPOINT, {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body: new URLSearchParams({
      client_id: clientId,
      code,
      code_verifier: codeVerifier,
      grant_type: 'authorization_code',
      redirect_uri: redirectUri,
    }).toString(),
  });

  let payload: unknown = null;
  try {
    payload = await response.json();
  } catch {
    payload = null;
  }

  if (!response.ok) {
    throw new Error(`Google sign in failed: ${extractGoogleTokenError(payload)}`);
  }

  const idToken =
    payload && typeof payload === 'object'
      ? (payload as Record<string, unknown>).id_token
      : undefined;
  if (typeof idToken !== 'string' || idToken.trim().length === 0) {
    throw new Error('Google sign in failed: Google token response did not include an ID token.');
  }

  return idToken;
}

export async function startGoogleOAuthIdTokenFlow(): Promise<GoogleIdTokenResult> {
  const clientId = resolveGoogleClientId();
  if (!clientId) {
    throw new Error('Google sign in failed: missing OAuth client id for this platform.');
  }

  const redirectUri =
    config.EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI ?? GOOGLE_OAUTH_DEFAULT_REDIRECT_URI;
  assertSafeRedirectUri(redirectUri);

  const state = randomBase64UrlString(24);
  const codeVerifier = randomBase64UrlString(32);
  const codeChallenge = await createCodeChallenge(codeVerifier);

  const transient: PkceTransientState = {
    state,
    codeVerifier,
    redirectUri,
    expiresAt: Date.now() + GOOGLE_OAUTH_PKCE_TTL_MS,
  };

  await SecureStore.setItemAsync(
    GOOGLE_OAUTH_PKCE_KEY,
    JSON.stringify(transient),
    GOOGLE_OAUTH_STORE_OPTIONS,
  );
  const authUrl = buildAuthorizationUrl({ clientId, redirectUri, state, codeChallenge });

  WebBrowser.maybeCompleteAuthSession();

  try {
    const result = await WebBrowser.openAuthSessionAsync(authUrl, redirectUri);

    if (result.type === 'cancel' || result.type === 'dismiss') {
      throw new Error('Google sign in was cancelled.');
    }

    if (result.type !== 'success' || !result.url) {
      throw new Error('Google sign in did not complete.');
    }

    assertCallbackMatchesRedirectUri(result.url, redirectUri);
    const parsedCallback = new URL(result.url);
    const responseState = parsedCallback.searchParams.get('state');
    const code = parsedCallback.searchParams.get('code');
    const oauthError = parsedCallback.searchParams.get('error');
    const oauthErrorDescription = parsedCallback.searchParams.get('error_description');

    if (oauthError) {
      throw new Error(`Google sign in failed: ${oauthErrorDescription ?? oauthError}`);
    }

    const persistedRaw = await SecureStore.getItemAsync(
      GOOGLE_OAUTH_PKCE_KEY,
      GOOGLE_OAUTH_STORE_OPTIONS,
    );
    if (!persistedRaw) {
      throw new Error('Google sign in failed: PKCE state was not found.');
    }

    const persisted = parsePkceTransientState(persistedRaw);
    assertSafeRedirectUri(persisted.redirectUri);

    if (persisted.redirectUri !== redirectUri) {
      throw new Error('Google sign in failed: redirect URI mismatch.');
    }

    if (Date.now() > persisted.expiresAt) {
      throw new Error('Google sign in failed: PKCE state expired.');
    }

    if (!responseState || responseState !== persisted.state) {
      throw new Error('Google sign in failed: state mismatch.');
    }

    if (!code) {
      throw new Error('Google sign in failed: authorization code was not returned.');
    }

    const idToken = await exchangeAuthorizationCodeForIdToken({
      clientId,
      code,
      codeVerifier: persisted.codeVerifier,
      redirectUri: persisted.redirectUri,
    });

    return { idToken };
  } finally {
    await SecureStore.deleteItemAsync(GOOGLE_OAUTH_PKCE_KEY, GOOGLE_OAUTH_STORE_OPTIONS);
  }
}
