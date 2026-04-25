import { config } from '@/config/env';
import { authApi } from '@/store/api/auth-api';
import type { AppDispatch } from '@/store/store';

import { extractMessageFromResponse, parseAuthSession } from './parsers';
import type { AuthRepository, AuthSession, LoginInput, RefreshInput, RegisterInput } from './types';

function extractMessage(error: unknown, fallback: string): string {
  if (error && typeof error === 'object' && 'data' in error) {
    const data = (error as { data: unknown }).data;
    if (data && typeof data === 'object' && 'message' in data) {
      return String((data as { message: unknown }).message) || fallback;
    }
  }
  return fallback;
}

function buildGoogleExchangeUrl(): string {
  if (!config.EXPO_PUBLIC_API_URL || !config.EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH) {
    throw new Error(
      'Google sign in is blocked: backend OAuth PKCE exchange endpoint is not configured.',
    );
  }

  return new URL(
    config.EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH,
    config.EXPO_PUBLIC_API_URL,
  ).toString();
}

function loadGoogleOAuthModule(): typeof import('./google-oauth') {
  try {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    return require('./google-oauth') as typeof import('./google-oauth');
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    if (message.includes('ExpoCrypto')) {
      throw new Error(
        'Google sign in is unavailable in this runtime because the Expo Crypto native module is missing. Update Expo Go or use a development build.',
      );
    }
    throw error;
  }
}

export class HttpAuthRepository implements AuthRepository {
  constructor(private readonly dispatch: AppDispatch) {}

  async signUp(input: RegisterInput): Promise<AuthSession> {
    const result = await this.dispatch(authApi.endpoints.signUp.initiate(input));
    if ('error' in result) throw new Error(extractMessage(result.error, 'Sign up failed'));
    return result.data;
  }

  async signIn(input: LoginInput): Promise<AuthSession> {
    const result = await this.dispatch(authApi.endpoints.signIn.initiate(input));
    if ('error' in result) throw new Error(extractMessage(result.error, 'Sign in failed'));
    return result.data;
  }

  async signInWithGoogle(): Promise<AuthSession> {
    const { startGoogleOAuthAuthorizationCodeFlow } = loadGoogleOAuthModule();
    const { code, state, codeVerifier, redirectUri } =
      await startGoogleOAuthAuthorizationCodeFlow();
    const exchangeUrl = buildGoogleExchangeUrl();

    const response = await fetch(exchangeUrl, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        code,
        state,
        code_verifier: codeVerifier,
        redirect_uri: redirectUri,
      }),
    });

    let payload: unknown = null;
    try {
      payload = await response.json();
    } catch {
      payload = null;
    }

    if (!response.ok) {
      throw new Error(extractMessageFromResponse(payload, 'Google sign in failed'));
    }

    const session = parseAuthSession(payload);
    if (!session) {
      throw new Error('Google sign in failed: invalid backend response.');
    }

    return session;
  }

  async refresh(input: RefreshInput): Promise<AuthSession> {
    const result = await this.dispatch(authApi.endpoints.refresh.initiate(input));
    if ('error' in result) throw new Error(extractMessage(result.error, 'Token refresh failed'));
    return result.data;
  }

  async signOut(): Promise<void> {
    await this.dispatch(authApi.endpoints.signOut.initiate());
  }
}
