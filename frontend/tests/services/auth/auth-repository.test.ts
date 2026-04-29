import { _resetAuthRepository, getAuthRepository } from '@/services/auth';
import {
  MOCK_ADMIN_PASSWORD,
  MOCK_ADMIN_USER,
  MOCK_USER,
  MOCK_USER_PASSWORD,
} from '@/services/auth/constants';
import { MockAuthRepository } from '@/services/auth/mock-auth-repository';

const mockStartGoogleOAuthAuthorizationCodeFlow = jest.fn();

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_MODE: 'mock',
    EXPO_PUBLIC_API_URL: undefined,
    EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH: undefined,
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

jest.mock('@/services/auth/google-oauth', () => ({
  startGoogleOAuthAuthorizationCodeFlow: (...args: unknown[]) =>
    mockStartGoogleOAuthAuthorizationCodeFlow(...args),
}));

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
  const envConfig = jest.requireMock('@/config/env').config as {
    EXPO_PUBLIC_API_URL?: string;
    EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH?: string;
  };

  beforeEach(() => {
    jest.clearAllMocks();
    envConfig.EXPO_PUBLIC_API_URL = undefined;
    envConfig.EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH = undefined;
  });

  it('signUp throws with server message when RTK returns an HTTP error', async () => {
    const { HttpAuthRepository } = jest.requireActual(
      '@/services/auth/http-auth-repository',
    ) as typeof import('@/services/auth/http-auth-repository');

    const mockDispatch = jest.fn().mockResolvedValue({
      error: { status: 409, data: { message: 'Email already exists' } },
    });

    const repo = new HttpAuthRepository(mockDispatch as never);
    await expect(
      repo.signUp({
        firstname: 'Test',
        lastname: 'User',
        email: 'a@b.com',
        password: 'pass123',
      }),
    ).rejects.toThrow('Email already exists');
  });

  it('throws with server message when RTK returns an HTTP error', async () => {
    const { HttpAuthRepository } = jest.requireActual(
      '@/services/auth/http-auth-repository',
    ) as typeof import('@/services/auth/http-auth-repository');

    const mockDispatch = jest.fn().mockResolvedValue({
      error: { status: 401, data: { message: 'Invalid credentials' } },
    });

    const repo = new HttpAuthRepository(mockDispatch as never);
    await expect(repo.signIn({ email: 'a@b.com', password: 'pass' })).rejects.toThrow(
      'Invalid credentials',
    );
  });

  it('throws a fallback message when RTK error has no body', async () => {
    const { HttpAuthRepository } = jest.requireActual(
      '@/services/auth/http-auth-repository',
    ) as typeof import('@/services/auth/http-auth-repository');

    const mockDispatch = jest.fn().mockResolvedValue({
      error: { status: 'FETCH_ERROR', error: 'Network error' },
    });

    const repo = new HttpAuthRepository(mockDispatch as never);
    await expect(repo.signIn({ email: 'a@b.com', password: 'pass' })).rejects.toThrow(
      'Network request failed. Check your connection and try again.',
    );
  });

  it('signInWithGoogle fails fast when exchange endpoint is not configured', async () => {
    const { HttpAuthRepository } = jest.requireActual(
      '@/services/auth/http-auth-repository',
    ) as typeof import('@/services/auth/http-auth-repository');

    mockStartGoogleOAuthAuthorizationCodeFlow.mockResolvedValueOnce({
      code: 'google-auth-code',
      state: 'state',
      codeVerifier: 'code-verifier',
      redirectUri: 'frontend://oauth/google/callback',
    });

    const repo = new HttpAuthRepository(jest.fn() as never);
    await expect(repo.signInWithGoogle()).rejects.toThrow(
      'Google sign in is blocked: backend OAuth PKCE exchange endpoint is not configured.',
    );
  });

  it('normalizes fetch failures during Google OAuth exchange', async () => {
    const { HttpAuthRepository } = jest.requireActual(
      '@/services/auth/http-auth-repository',
    ) as typeof import('@/services/auth/http-auth-repository');
    const originalFetch = global.fetch;
    const globalWithFetch = global as typeof globalThis & {
      fetch?: typeof fetch | jest.Mock;
    };

    envConfig.EXPO_PUBLIC_API_URL = 'https://api.parkly.test';
    envConfig.EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH = '/auth/google/mobile/exchange';
    mockStartGoogleOAuthAuthorizationCodeFlow.mockResolvedValueOnce({
      code: 'google-auth-code',
      state: 'state',
      codeVerifier: 'code-verifier',
      redirectUri: 'frontend://oauth/google/callback',
    });
    globalWithFetch.fetch = jest.fn().mockRejectedValueOnce(new TypeError('Failed to fetch'));

    try {
      const repo = new HttpAuthRepository(jest.fn() as never);
      await expect(repo.signInWithGoogle()).rejects.toThrow(
        'Network request failed. Check your connection and try again.',
      );
    } finally {
      globalWithFetch.fetch = originalFetch;
    }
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
