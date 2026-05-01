import { config } from '@/config/env';
import { PROFILE_PATH } from '@/services/profile/constants';
import { parseProfileUserPayload } from '@/services/profile/parsers';
import { assertApiSuccess, unwrapApiData } from '@/services/utils';
import { authApi } from '@/store/api/auth-api';
import type { AppDispatch } from '@/store/store';

import { getAuthDeviceId } from './device-id';
import { extractMessageFromResponse, parseAuthTokens } from './parsers';
import type {
  AuthRepository,
  AuthSession,
  AuthTokens,
  AuthUser,
  LoginInput,
  RefreshInput,
  RegisterInput,
  SignOutInput,
} from './types';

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

function buildApiUrl(path: string): string {
  if (!config.EXPO_PUBLIC_API_URL) {
    throw new Error('Backend API URL is not configured.');
  }

  const baseUrl = config.EXPO_PUBLIC_API_URL.endsWith('/')
    ? config.EXPO_PUBLIC_API_URL
    : `${config.EXPO_PUBLIC_API_URL}/`;

  return new URL(path.replace(/^\/+/, ''), baseUrl).toString();
}

async function readJsonPayload(response: Response): Promise<unknown> {
  try {
    return await response.json();
  } catch {
    return null;
  }
}

async function loadAuthUser(tokens: AuthTokens): Promise<AuthUser> {
  const response = await fetch(
    buildApiUrl(`${PROFILE_PATH}/${encodeURIComponent(tokens.userId)}`),
    {
      headers: {
        authorization: `Bearer ${tokens.accessToken}`,
      },
    },
  );
  const payload = await readJsonPayload(response);

  if (!response.ok) {
    throw new Error(extractMessageFromResponse(payload, 'Profile fetch failed'));
  }

  const profile = parseProfileUserPayload(payload);

  return {
    id: profile.id,
    email: profile.email,
    firstname: profile.firstname,
    lastname: profile.lastname,
    role: profile.role,
    avatarUrl: profile.avatarUrl,
  };
}

async function hydrateAuthSession(tokens: AuthTokens): Promise<AuthSession> {
  const user = await loadAuthUser(tokens);

  return {
    user,
    accessToken: tokens.accessToken,
    refreshToken: tokens.refreshToken,
  };
}

export class HttpAuthRepository implements AuthRepository {
  constructor(private readonly dispatch: AppDispatch) {}

  async signUp(input: RegisterInput): Promise<AuthSession> {
    const deviceId = await getAuthDeviceId();
    const result = await this.dispatch(
      authApi.endpoints.signUp.initiate({ ...input, device_id: deviceId }),
    );
    return hydrateAuthSession(unwrapApiData(result, 'Sign up failed'));
  }

  async signIn(input: LoginInput): Promise<AuthSession> {
    const deviceId = await getAuthDeviceId();
    const result = await this.dispatch(
      authApi.endpoints.signIn.initiate({ ...input, device_id: deviceId }),
    );
    return hydrateAuthSession(unwrapApiData(result, 'Sign in failed'));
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
        state,
        code_verifier: codeVerifier,
        redirect_uri: redirectUri,
        device_id: deviceId,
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

    const tokens = parseAuthTokens(payload);
    if (!tokens) {
      throw new Error('Google sign in failed: invalid backend response.');
    }

    return hydrateAuthSession(tokens);
  }

  async refresh(input: RefreshInput): Promise<AuthSession> {
    const deviceId = await getAuthDeviceId();
    const result = await this.dispatch(
      authApi.endpoints.refresh.initiate({
        refresh_token: input.refreshToken,
        device_id: deviceId,
      }),
    );
    return hydrateAuthSession(unwrapApiData(result, 'Token refresh failed'));
  }

  async signOut(input?: SignOutInput): Promise<void> {
    if (!input?.refreshToken) {
      return;
    }

    const deviceId = await getAuthDeviceId();
    const result = await this.dispatch(
      authApi.endpoints.signOut.initiate({
        refresh_token: input.refreshToken,
        device_id: deviceId,
      }),
    );
    assertApiSuccess(result, 'Sign out failed');
  }
}
