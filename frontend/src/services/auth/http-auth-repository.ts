import { config } from '@/config/env';
import { unregisterDevicePushTokenAsync } from '@/services/notifications';
import {
  asRecord,
  buildApiUrl,
  extractResponseMessage,
  extractStringField,
  fetchWithTimeout,
  parseJsonResponse,
} from '@/services/shared/http';
import { assertApiSuccess, unwrapApiData } from '@/services/utils';
import {
  authApi,
  buildLoginRequestBody,
  buildLogoutRequestBody,
  buildRefreshRequestBody,
  buildRegisterRequestBody,
} from '@/store/api/auth-api';
import { prefixApiUrl } from '@/store/api/base-api';
import type { AppDispatch, RootState } from '@/store/store';
import { toAppError } from '@/utils/error';

import { getAuthDeviceId } from './device-id';
import type {
  AuthRepository,
  AuthSession,
  AuthUser,
  AuthUserRole,
  GoogleOAuthLoginRequest,
  LoginInput,
  RefreshInput,
  RegisterInput,
  SignOutInput,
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

  return { id, email, firstname, lastname, role, avatarUrl };
}

const GOOGLE_OAUTH_BACKEND_PATH = '/oauth/google';

function buildBackendApiUrl(path: string): string {
  const baseUrl = config.EXPO_PUBLIC_API_URL;
  if (!baseUrl) {
    throw new Error('Google sign in is blocked: backend API URL is not configured.');
  }

  const normalizedBaseUrl = baseUrl.replace(/\/+$/, '');
  const normalizedPath = prefixApiUrl(path, baseUrl).replace(/^\/+/, '');

  return `${normalizedBaseUrl}/${normalizedPath}`;
}

function buildGoogleOAuthLoginRequestBody(
  idToken: string,
  deviceId: string,
): GoogleOAuthLoginRequest {
  return {
    device_id: deviceId,
    id_token: idToken,
  };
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
    private readonly getState?: () => RootState,
  ) {}

  private async fetchUserProfile(userId: string, accessToken: string): Promise<AuthUser> {
    const response = await fetchWithTimeout(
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
      extractStringField(root!, ['user_id', 'userId']);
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
    const { startGoogleOAuthIdTokenFlow } = loadGoogleOAuthModule();
    const { idToken } = await startGoogleOAuthIdTokenFlow();
    const googleOAuthUrl = buildBackendApiUrl(GOOGLE_OAUTH_BACKEND_PATH);
    const deviceId = await getAuthDeviceId();

    let response: Response;
    try {
      response = await fetchWithTimeout(googleOAuthUrl, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(buildGoogleOAuthLoginRequestBody(idToken, deviceId)),
      });
    } catch (error) {
      throw toAppError(
        {
          error: error instanceof Error ? error.message : String(error),
          status: 'FETCH_ERROR',
        },
        'Google sign in failed',
      );
    }

    const payload = await parseJsonResponse(response);

    if (!response.ok) {
      throw toAppError({ data: payload, status: response.status }, 'Google sign in failed');
    }

    return this.resolveAuthSession(payload, 'Google sign in failed: invalid backend response.');
  }

  async refresh(input: RefreshInput): Promise<AuthSession> {
    const result = await this.dispatch(
      authApi.endpoints.refresh.initiate(buildRefreshRequestBody(input, await getAuthDeviceId())),
    );
    return unwrapApiData(result, 'Token refresh failed');
  }

  async signOut(input?: SignOutInput): Promise<void> {
    try {
      const accessToken = this.getState?.().auth.accessToken;
      if (accessToken) {
        await unregisterDevicePushTokenAsync(accessToken);
      }
    } catch {
      // best-effort: state may not be available in all call contexts
    }

    if (!input?.refreshToken) {
      return;
    }

    const result = await this.dispatch(
      authApi.endpoints.signOut.initiate(
        buildLogoutRequestBody(input.refreshToken, await getAuthDeviceId()),
      ),
    );
    assertApiSuccess(result, 'Sign out failed');
  }
}
