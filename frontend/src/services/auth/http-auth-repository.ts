import { config } from '@/config/env';
import { assertApiSuccess, unwrapApiData } from '@/services/utils';
import {
  authApi,
  buildLoginRequestBody,
  buildLogoutRequestBody,
  buildRefreshRequestBody,
  buildRegisterRequestBody,
} from '@/store/api/auth-api';
import type { AppDispatch } from '@/store/store';

import { getAuthDeviceId } from './device-id';
import { extractMessageFromResponse, parseAuthSession } from './parsers';
import type { AuthRepository, AuthSession, LoginInput, RefreshInput, RegisterInput } from './types';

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
    const result = await this.dispatch(
      authApi.endpoints.signUp.initiate(buildRegisterRequestBody(input, await getAuthDeviceId())),
    );
    return unwrapApiData(result, 'Sign up failed');
  }

  async signIn(input: LoginInput): Promise<AuthSession> {
    const result = await this.dispatch(
      authApi.endpoints.signIn.initiate(buildLoginRequestBody(input, await getAuthDeviceId())),
    );
    return unwrapApiData(result, 'Sign in failed');
  }

  async signInWithGoogle(): Promise<AuthSession> {
    const { startGoogleOAuthAuthorizationCodeFlow } = loadGoogleOAuthModule();
    const { code, state, codeVerifier, redirectUri } =
      await startGoogleOAuthAuthorizationCodeFlow();
    const exchangeUrl = buildGoogleExchangeUrl();
    const deviceId = await getAuthDeviceId();

    const response = await fetch(exchangeUrl, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        code,
        device_id: deviceId,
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
    const result = await this.dispatch(
      authApi.endpoints.refresh.initiate(buildRefreshRequestBody(input, await getAuthDeviceId())),
    );
    return unwrapApiData(result, 'Token refresh failed');
  }

  async signOut(refreshToken?: string): Promise<void> {
    if (!refreshToken) {
      return;
    }

    const result = await this.dispatch(
      authApi.endpoints.signOut.initiate(
        buildLogoutRequestBody(refreshToken, await getAuthDeviceId()),
      ),
    );
    assertApiSuccess(result, 'Sign out failed');
  }
}
