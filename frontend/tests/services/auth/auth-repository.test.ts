import { _resetAuthRepository, getAuthRepository } from '@/services/auth';
import {
  MOCK_ADMIN_PASSWORD,
  MOCK_ADMIN_USER,
  MOCK_USER,
  MOCK_USER_PASSWORD,
} from '@/services/auth/constants';
import { MockAuthRepository } from '@/services/auth/mock-auth-repository';
import { parseAuthSession } from '@/services/auth/parsers';
import {
  authApi,
  buildLoginRequestBody,
  buildLogoutRequestBody,
  buildRefreshRequestBody,
  buildRegisterRequestBody,
} from '@/store/api/auth-api';
import type { RootState } from '@/store/store';

const mockStartGoogleOAuthIdTokenFlow = jest.fn();
const mockSecureStore = new Map<string, string>();

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_MODE: 'mock',
    EXPO_PUBLIC_API_URL: 'https://api.parkly.test',
    EXPO_PUBLIC_MOCK_USER_ID: 'mock-user-1',
    EXPO_PUBLIC_MOCK_USER_EMAIL: 'test@parkly.app',
    EXPO_PUBLIC_MOCK_USER_FIRSTNAME: 'Test',
    EXPO_PUBLIC_MOCK_USER_LASTNAME: 'User',
    EXPO_PUBLIC_MOCK_USER_ROLE: 'normal_user',
    EXPO_PUBLIC_MOCK_USER_PASSWORD: 'password123',
    EXPO_PUBLIC_MOCK_ADMIN_ID: 'mock-admin-1',
    EXPO_PUBLIC_MOCK_ADMIN_EMAIL: 'admin@parkly.app',
    EXPO_PUBLIC_MOCK_ADMIN_FIRSTNAME: 'Admin',
    EXPO_PUBLIC_MOCK_ADMIN_LASTNAME: 'User',
    EXPO_PUBLIC_MOCK_ADMIN_ROLE: 'admin',
    EXPO_PUBLIC_MOCK_ADMIN_PASSWORD: 'admin12345',
  },
}));

jest.mock('expo-crypto', () => ({
  randomUUID: jest.fn(() => 'test-device-uuid'),
}));

jest.mock('expo-secure-store', () => ({
  WHEN_UNLOCKED_THIS_DEVICE_ONLY: 'WHEN_UNLOCKED_THIS_DEVICE_ONLY',
  deleteItemAsync: jest.fn(async (key: string) => {
    mockSecureStore.delete(key);
  }),
  getItemAsync: jest.fn(async (key: string) => mockSecureStore.get(key) ?? null),
  setItemAsync: jest.fn(async (key: string, value: string) => {
    mockSecureStore.set(key, value);
  }),
}));

jest.mock('@/services/auth/google-oauth', () => ({
  startGoogleOAuthIdTokenFlow: (...args: unknown[]) => mockStartGoogleOAuthIdTokenFlow(...args),
}));

function createMockState(): RootState {
  return {
    auth: {
      _persist: { rehydrated: true, version: -1 },
      accessToken: null,
      error: null,
      isHydrated: true,
      profileModePreferences: {},
      refreshToken: 'test-refresh-token',
      status: 'authenticated',
      user: null,
    },
    api: {} as RootState['api'],
    bookingReviews: {
      _persist: { rehydrated: true, version: -1 },
      reviewedBookingIdsByUser: {},
    },
    theme: {
      _persist: { rehydrated: true, version: -1 },
      appearancePreference: 'dark',
      hasCustomAppearancePreference: false,
    },
  };
}

describe('auth API request mapping', () => {
  it('builds a Swagger-shaped login request body', () => {
    expect(
      buildLoginRequestBody({ email: 'test@parkly.app', password: 'password123' }, 'device-1'),
    ).toEqual({
      device_id: 'device-1',
      email: 'test@parkly.app',
      password: 'password123',
    });
  });

  it('builds a Swagger-shaped registration request body', () => {
    expect(
      buildRegisterRequestBody(
        {
          email: 'new@parkly.app',
          firstname: 'New',
          lastname: 'User',
          password: 'password123',
        },
        'device-1',
      ),
    ).toEqual({
      device_id: 'device-1',
      email: 'new@parkly.app',
      firstname: 'New',
      lastname: 'User',
      password: 'password123',
    });
  });

  it('uses refresh_token for refresh and logout payloads', () => {
    expect(buildRefreshRequestBody({ refreshToken: 'refresh-1' }, 'device-1')).toEqual({
      device_id: 'device-1',
      refresh_token: 'refresh-1',
    });
    expect(buildLogoutRequestBody('refresh-1', 'device-1')).toEqual({
      device_id: 'device-1',
      refresh_token: 'refresh-1',
    });
  });

  it('parses the current backend login response shape', () => {
    const session = parseAuthSession(
      {
        message: 'logged in successfully',
        attached: {
          access_token: 'access-token',
          refresh_token: 'refresh-token',
          user_id: 'user-1',
          role: 'normal_user',
        },
      },
      { email: 'test@parkly.app' },
    );

    expect(session).toEqual({
      accessToken: 'access-token',
      refreshToken: 'refresh-token',
      user: {
        id: 'user-1',
        email: 'test@parkly.app',
        firstname: '',
        lastname: '',
        role: 'normal_user',
        avatarUrl: null,
      },
    });
  });
});

describe('getAuthRepository — mode selection', () => {
  beforeEach(() => {
    _resetAuthRepository();
  });

  it('returns MockAuthRepository when mode is "mock"', () => {
    const repo = getAuthRepository();
    expect(repo).toBeInstanceOf(MockAuthRepository);
  });

  it('returns the same instance on repeated calls (singleton)', () => {
    const a = getAuthRepository();
    const b = getAuthRepository();
    expect(a).toBe(b);
  });

  it('returns a fresh instance after _resetAuthRepository', () => {
    const first = getAuthRepository();
    _resetAuthRepository();
    const second = getAuthRepository();
    expect(first).not.toBe(second);
  });
});

describe('HttpAuthRepository — contract', () => {
  const originalFetch = global.fetch;
  const mockFetch = jest.fn();

  beforeAll(() => {
    global.fetch = mockFetch as typeof fetch;
  });

  beforeEach(() => {
    jest.restoreAllMocks();
    jest.clearAllMocks();
    mockSecureStore.clear();
    mockFetch.mockReset();
  });

  afterAll(() => {
    global.fetch = originalFetch;
  });

  it('signUp throws with server message when RTK returns an HTTP error', async () => {
    const { HttpAuthRepository } = jest.requireActual(
      '@/services/auth/http-auth-repository',
    ) as typeof import('@/services/auth/http-auth-repository');

    const initiateSpy = jest.spyOn(authApi.endpoints.signUp, 'initiate');
    const mockDispatch = jest.fn().mockResolvedValue({
      error: { status: 409, data: { message: 'Email already exists' } },
    });

    const repo = new HttpAuthRepository(mockDispatch as never, createMockState);
    await expect(
      repo.signUp({
        firstname: 'Test',
        lastname: 'User',
        email: 'a@b.com',
        password: 'pass123',
      }),
    ).rejects.toThrow('Email already exists');
    expect(initiateSpy).toHaveBeenCalledWith({
      firstname: 'Test',
      lastname: 'User',
      email: 'a@b.com',
      password: 'pass123',
      device_id: 'parkly-test-device-uuid',
    });
  });

  it('throws with server message when RTK returns an HTTP error', async () => {
    const { HttpAuthRepository } = jest.requireActual(
      '@/services/auth/http-auth-repository',
    ) as typeof import('@/services/auth/http-auth-repository');

    const initiateSpy = jest.spyOn(authApi.endpoints.signIn, 'initiate');
    const mockDispatch = jest.fn().mockResolvedValue({
      error: { status: 401, data: { message: 'Invalid credentials' } },
    });

    const repo = new HttpAuthRepository(mockDispatch as never, createMockState);
    await expect(repo.signIn({ email: 'a@b.com', password: 'pass' })).rejects.toThrow(
      'Invalid credentials',
    );
    expect(initiateSpy).toHaveBeenCalledWith({
      email: 'a@b.com',
      password: 'pass',
      device_id: 'parkly-test-device-uuid',
    });
  });

  it('throws a fallback message when RTK error has no body', async () => {
    const { HttpAuthRepository } = jest.requireActual(
      '@/services/auth/http-auth-repository',
    ) as typeof import('@/services/auth/http-auth-repository');

    const mockDispatch = jest.fn().mockResolvedValue({
      error: { status: 'FETCH_ERROR', error: 'Network error' },
    });

    const repo = new HttpAuthRepository(mockDispatch as never, createMockState);
    await expect(repo.signIn({ email: 'a@b.com', password: 'pass' })).rejects.toThrow(
      'Network request failed. Check your connection and try again.',
    );
  });

  it('signInWithGoogle sends the Swagger-shaped Google OAuth payload', async () => {
    const { HttpAuthRepository } = jest.requireActual(
      '@/services/auth/http-auth-repository',
    ) as typeof import('@/services/auth/http-auth-repository');

    mockStartGoogleOAuthIdTokenFlow.mockResolvedValueOnce({
      idToken: 'google-id-token',
    });
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: async () => ({
        attached: {
          access_token: 'access-token',
          refresh_token: 'refresh-token',
          user_id: 'user-1',
          email: 'test@parkly.app',
          firstname: 'Test',
          lastname: 'User',
          role: 'normal_user',
        },
      }),
    });

    const repo = new HttpAuthRepository(jest.fn() as never);
    const session = await repo.signInWithGoogle();

    expect(session.accessToken).toBe('access-token');
    expect(mockFetch).toHaveBeenCalledWith(
      'https://api.parkly.test/api/oauth/google',
      expect.objectContaining({
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    expect(JSON.parse((mockFetch.mock.calls[0][1] as RequestInit).body as string)).toEqual({
      device_id: 'parkly-test-device-uuid',
      id_token: 'google-id-token',
    });
  });

  it('refresh sends the backend token and device fields', async () => {
    const { HttpAuthRepository } = jest.requireActual(
      '@/services/auth/http-auth-repository',
    ) as typeof import('@/services/auth/http-auth-repository');

    const initiateSpy = jest.spyOn(authApi.endpoints.refresh, 'initiate');
    const mockDispatch = jest.fn().mockResolvedValue({
      error: { status: 'FETCH_ERROR', error: 'Network error' },
    });

    const repo = new HttpAuthRepository(mockDispatch as never);
    await expect(repo.refresh({ refreshToken: 'refresh-token' })).rejects.toThrow(
      'Network request failed. Check your connection and try again.',
    );
    expect(initiateSpy).toHaveBeenCalledWith({
      refresh_token: 'refresh-token',
      device_id: 'parkly-test-device-uuid',
    });
  });

  it('signOut sends the backend token and device fields', async () => {
    const { HttpAuthRepository } = jest.requireActual(
      '@/services/auth/http-auth-repository',
    ) as typeof import('@/services/auth/http-auth-repository');

    const initiateSpy = jest.spyOn(authApi.endpoints.signOut, 'initiate');
    const mockDispatch = jest.fn().mockResolvedValue({});

    const repo = new HttpAuthRepository(mockDispatch as never);
    await repo.signOut({ refreshToken: 'refresh-token' });
    expect(initiateSpy).toHaveBeenCalledWith({
      refresh_token: 'refresh-token',
      device_id: 'parkly-test-device-uuid',
    });
  });

  it('signOut skips the backend call when no refresh token is available', async () => {
    const { HttpAuthRepository } = jest.requireActual(
      '@/services/auth/http-auth-repository',
    ) as typeof import('@/services/auth/http-auth-repository');

    const mockDispatch = jest.fn().mockResolvedValue({});

    const repo = new HttpAuthRepository(mockDispatch as never);
    await repo.signOut({ refreshToken: null });
    expect(mockDispatch).not.toHaveBeenCalled();
  });

  it('normalizes fetch failures during Google OAuth exchange', async () => {
    const { HttpAuthRepository } = jest.requireActual(
      '@/services/auth/http-auth-repository',
    ) as typeof import('@/services/auth/http-auth-repository');
    mockStartGoogleOAuthIdTokenFlow.mockResolvedValueOnce({
      idToken: 'google-id-token',
    });
    mockFetch.mockRejectedValueOnce(new TypeError('Failed to fetch'));

    const repo = new HttpAuthRepository(jest.fn() as never);
    await expect(repo.signInWithGoogle()).rejects.toThrow(
      'Network request failed. Check your connection and try again.',
    );
  });
});

describe('MockAuthRepository', () => {
  let repo: MockAuthRepository;

  beforeEach(() => {
    repo = new MockAuthRepository();
    jest.useFakeTimers();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('resolves for the mock user with a valid password', async () => {
    const promise = repo.signIn({ email: MOCK_USER.email, password: MOCK_USER_PASSWORD });
    await jest.runAllTimersAsync();
    const session = await promise;
    expect(session.accessToken).toBe('mock-access-token');
    expect(session.user.email).toBe(MOCK_USER.email);
  });

  it('resolves for the mock admin with admin credentials', async () => {
    const promise = repo.signIn({ email: MOCK_ADMIN_USER.email, password: MOCK_ADMIN_PASSWORD });
    await jest.runAllTimersAsync();
    const session = await promise;
    expect(session.accessToken).toBe('mock-admin-access-token');
    expect(session.user.email).toBe(MOCK_ADMIN_USER.email);
    expect(session.user.role).toBe('admin');
  });

  it('registers a new user when signUp input is valid', async () => {
    const promise = repo.signUp({
      firstname: 'New',
      lastname: 'User',
      email: 'new@parkly.app',
      password: 'password123',
    });
    await jest.runAllTimersAsync();
    const session = await promise;
    expect(session.accessToken).toBe('mock-access-token');
    expect(session.user.email).toBe('new@parkly.app');
    expect(session.user.firstname).toBe('New');
    expect(session.user.lastname).toBe('User');
  });

  it('returns a valid session for signInWithGoogle', async () => {
    const promise = repo.signInWithGoogle();
    await jest.runAllTimersAsync();
    const session = await promise;
    expect(session.accessToken).toBe('mock-access-token');
    expect(session.user.email).toBe(MOCK_USER.email);
  });

  it('rejects signUp when password is shorter than 8 characters', async () => {
    const promise = repo.signUp({
      firstname: 'New',
      lastname: 'User',
      email: 'new@parkly.app',
      password: '12345',
    });
    const expectation = expect(promise).rejects.toThrow('Password must be at least 8 characters');
    await jest.runAllTimersAsync();
    await expectation;
  });

  it('rejects when password is shorter than 8 characters', async () => {
    const promise = repo.signIn({ email: MOCK_USER.email, password: '12345' });
    const expectation = expect(promise).rejects.toThrow('Invalid credentials');
    await jest.runAllTimersAsync();
    await expectation;
  });

  it('rejects when email does not match the mock user', async () => {
    const promise = repo.signIn({ email: 'bad@test.com', password: 'password123' });
    const expectation = expect(promise).rejects.toThrow('Invalid credentials');
    await jest.runAllTimersAsync();
    await expectation;
  });
});
