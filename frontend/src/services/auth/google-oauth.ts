import * as Crypto from 'expo-crypto';
import * as SecureStore from 'expo-secure-store';
import * as WebBrowser from 'expo-web-browser';
import { Platform } from 'react-native';

import { config } from '@/config/env';

const GOOGLE_AUTH_ENDPOINT = 'https://accounts.google.com/o/oauth2/v2/auth';
const GOOGLE_SCOPE = 'openid email profile';
const GOOGLE_OAUTH_PKCE_KEY = 'oauth_google_pkce_transient';
const GOOGLE_OAUTH_PKCE_TTL_MS = 10 * 60 * 1000;
const GOOGLE_OAUTH_DEFAULT_REDIRECT_URI = 'com.dimondev.parkly:/oauth/google/callback';

interface PkceTransientState {
  state: string;
  codeVerifier: string;
  redirectUri: string;
  expiresAt: number;
}

export interface GoogleAuthorizationResult {
  code: string;
  state: string;
  codeVerifier: string;
  redirectUri: string;
}

interface AuthorizationUrlParams {
  clientId: string;
  redirectUri: string;
  state: string;
  codeChallenge: string;
}

function base64UrlEncode(bytes: Uint8Array): string {
  const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';
  let output = '';

  for (let index = 0; index < bytes.length; index += 3) {
    const a = bytes[index] ?? 0;
    const b = bytes[index + 1] ?? 0;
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

export async function startGoogleOAuthAuthorizationCodeFlow(): Promise<GoogleAuthorizationResult> {
  const clientId = resolveGoogleClientId();
  if (!clientId) {
    throw new Error('Google sign in failed: missing OAuth client id for this platform.');
  }

  const redirectUri =
    config.EXPO_PUBLIC_GOOGLE_OAUTH_REDIRECT_URI ?? GOOGLE_OAUTH_DEFAULT_REDIRECT_URI;
  const state = randomBase64UrlString(24);
  const codeVerifier = randomBase64UrlString(32);
  const codeChallenge = await createCodeChallenge(codeVerifier);

  const transient: PkceTransientState = {
    state,
    codeVerifier,
    redirectUri,
    expiresAt: Date.now() + GOOGLE_OAUTH_PKCE_TTL_MS,
  };

  await SecureStore.setItemAsync(GOOGLE_OAUTH_PKCE_KEY, JSON.stringify(transient));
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

    const parsedCallback = new URL(result.url);
    const responseState = parsedCallback.searchParams.get('state');
    const code = parsedCallback.searchParams.get('code');
    const oauthError = parsedCallback.searchParams.get('error');
    const oauthErrorDescription = parsedCallback.searchParams.get('error_description');

    if (oauthError) {
      throw new Error(`Google sign in failed: ${oauthErrorDescription ?? oauthError}`);
    }

    const persistedRaw = await SecureStore.getItemAsync(GOOGLE_OAUTH_PKCE_KEY);
    if (!persistedRaw) {
      throw new Error('Google sign in failed: PKCE state was not found.');
    }

    const persisted = JSON.parse(persistedRaw) as PkceTransientState;
    if (Date.now() > persisted.expiresAt) {
      throw new Error('Google sign in failed: PKCE state expired.');
    }

    if (!responseState || responseState !== persisted.state) {
      throw new Error('Google sign in failed: state mismatch.');
    }

    if (!code) {
      throw new Error('Google sign in failed: authorization code was not returned.');
    }

    return {
      code,
      state: persisted.state,
      codeVerifier: persisted.codeVerifier,
      redirectUri: persisted.redirectUri,
    };
  } finally {
    await SecureStore.deleteItemAsync(GOOGLE_OAUTH_PKCE_KEY);
  }
}
