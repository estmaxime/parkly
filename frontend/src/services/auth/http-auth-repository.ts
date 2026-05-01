import { config } from '@/config/env';
import { unregisterDevicePushTokenAsync } from '@/services/notifications';
import {
  asRecord,
  buildApiUrl,
  extractResponseMessage,
  extractRtkQueryErrorMessage,
  extractStringField,
  parseJsonResponse,
} from '@/services/shared/http';
import { authApi } from '@/store/api/auth-api';
import type { AppDispatch, RootState } from '@/store/store';

import { getAuthDeviceId } from './device-id';
import type {
  AuthRepository,
  AuthSession,
  AuthUser,
  AuthUserRole,
  LoginInput,
  RefreshInput,
  RegisterInput,
} from './types';
import { isAuthUserRole } from './types';

function parseAuthUser(payload: unknown): AuthUser | null {
  const record = asRecord(payload);
  if (!record) return null;

  const id = extractStringField(record, ['id', 'ID', 'user_id', 'userId']);
  const email = extractStringField(record, ['email', 'Email']);
  const firstname = extractStringField(record, ['firstname', 'first_name', 'Firstname']);
  const lastname = extractStringField(record, ['lastname', 'last_name', 'Lastname']);
  const role: AuthUserRole = isAuthUserRole(record.role) ? record.role : 'normal_user';
  const avatarUrl = extractStringField(record, [
    'avatar_url',
    'avatarUrl',
    'avatar',
    'photo_url',
    'photoUrl',
    'image_url',
    'imageUrl',
  ]);

  if (!id || !email || !firstname || !lastname) return null;

  return {
    id,
    email,
    firstname,
    lastname,
    role,
    avatarUrl,
  };
}

function buildGoogleExchangeUrl(): string {
  if (!config.EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH) {
    throw new Error(
      'Google sign in is blocked: backend OAuth PKCE exchange endpoint is not configured.',
    );
  }

  return buildApiUrl(
    config.EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH,
    'Google sign in is blocked: backend OAuth PKCE exchange endpoint is not configured.',
  );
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
  constructor(
    private readonly dispatch: AppDispatch,
    private readonly getState: () => RootState,
  ) {}

  private async fetchUserProfile(userId: string, accessToken: string): Promise<AuthUser> {
    const response = await fetch(
      buildApiUrl(
        `/api/users/${userId}`,
        'User fetch failed: EXPO_PUBLIC_API_URL is not configured.',
      ),
      {
        headers: {
          Accept: 'application/json',
          Authorization: `Bearer ${accessToken}`,
        },
      },
    );

    const payload = await parseJsonResponse(response);

    if (!response.ok) {
      throw new Error(extractResponseMessage(payload, 'User fetch failed'));
    }

    const user =
      parseAuthUser(asRecord(asRecord(payload)?.attached)?.user) ??
      parseAuthUser(asRecord(payload)?.attached) ??
      parseAuthUser(payload);

    if (!user) {
      throw new Error('User fetch failed: invalid backend response.');
    }

    return user;
  }

  private async resolveAuthSession(
    payload: unknown,
    fallbackMessage: string,
  ): Promise<AuthSession> {
    const root = asRecord(payload);
    const candidate = asRecord(root?.attached) ?? root;
    if (!candidate) {
      throw new Error(fallbackMessage);
    }

    const accessToken = extractStringField(candidate, ['accessToken', 'access_token']);
    const refreshToken = extractStringField(candidate, ['refreshToken', 'refresh_token']);

    if (!accessToken || !refreshToken) {
      throw new Error(fallbackMessage);
    }

    const directUser =
      parseAuthUser(asRecord(candidate.user)) ?? parseAuthUser(candidate) ?? parseAuthUser(root);

    if (directUser) {
      return {
        user: directUser,
        accessToken,
        refreshToken,
      };
    }

    const userId =
      extractStringField(candidate, ['user_id', 'userId']) ??
      extractStringField(root ?? {}, ['user_id', 'userId']);
    if (!userId) {
      throw new Error(fallbackMessage);
    }

    const user = await this.fetchUserProfile(userId, accessToken);

    return {
      user,
      accessToken,
      refreshToken,
    };
  }

  async signUp(input: RegisterInput): Promise<AuthSession> {
    const deviceId = await getAuthDeviceId();
    const result = await this.dispatch(
      authApi.endpoints.signUp.initiate({
        ...input,
        device_id: deviceId,
        role: 'normal_user',
      }),
    );
    if ('error' in result) {
      throw new Error(extractRtkQueryErrorMessage(result.error, 'Sign up failed'));
    }
    return this.resolveAuthSession(result.data, 'Sign up failed');
  }

  async signIn(input: LoginInput): Promise<AuthSession> {
    const deviceId = await getAuthDeviceId();
    const result = await this.dispatch(
      authApi.endpoints.signIn.initiate({
        ...input,
        device_id: deviceId,
      }),
    );
    if ('error' in result) {
      throw new Error(extractRtkQueryErrorMessage(result.error, 'Sign in failed'));
    }
    return this.resolveAuthSession(result.data, 'Sign in failed');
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

    const payload = await parseJsonResponse(response);

    if (!response.ok) {
      throw new Error(extractResponseMessage(payload, 'Google sign in failed'));
    }

    return this.resolveAuthSession(payload, 'Google sign in failed: invalid backend response.');
  }

  async refresh(input: RefreshInput): Promise<AuthSession> {
    const deviceId = await getAuthDeviceId();
    const result = await this.dispatch(
      authApi.endpoints.refresh.initiate({
        device_id: deviceId,
        refresh_token: input.refreshToken,
      }),
    );
    if ('error' in result) {
      throw new Error(extractRtkQueryErrorMessage(result.error, 'Token refresh failed'));
    }
    return this.resolveAuthSession(result.data, 'Token refresh failed');
  }

  async signOut(): Promise<void> {
    const { accessToken, refreshToken } = this.getState().auth;
    if (accessToken) {
      await unregisterDevicePushTokenAsync(accessToken);
    }

    if (!refreshToken) {
      return;
    }

    const deviceId = await getAuthDeviceId();
    const result = await this.dispatch(
      authApi.endpoints.signOut.initiate({
        device_id: deviceId,
        refresh_token: refreshToken,
      }),
    );

    if ('error' in result) {
      throw new Error(extractRtkQueryErrorMessage(result.error, 'Sign out failed'));
    }
  }
}
