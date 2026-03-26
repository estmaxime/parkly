import { _resetAuthRepository, getAuthRepository } from '@/services/auth';
import { MockAuthRepository } from '@/services/auth/mock-auth-repository';

jest.mock('@/config/env', () => ({
  config: { EXPO_PUBLIC_AUTH_MODE: 'mock', EXPO_PUBLIC_API_URL: undefined },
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
      'Sign in failed',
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
    const promise = repo.signIn({ email: 'test@parkly.app', password: 'password123' });
    jest.runAllTimersAsync();
    const session = await promise;
    expect(session.accessToken).toBe('mock-access-token');
    expect(session.user.email).toBe('test@parkly.app');
  });

  it('registers a new user when signUp input is valid', async () => {
    const promise = repo.signUp({
      firstname: 'New',
      lastname: 'User',
      email: 'new@parkly.app',
      password: 'password123',
    });
    jest.runAllTimersAsync();
    const session = await promise;
    expect(session.accessToken).toBe('mock-access-token');
    expect(session.user.email).toBe('new@parkly.app');
    expect(session.user.firstname).toBe('New');
    expect(session.user.lastname).toBe('User');
  });

  it('rejects signUp when password is shorter than 8 characters', async () => {
    const promise = repo.signUp({
      firstname: 'New',
      lastname: 'User',
      email: 'new@parkly.app',
      password: '12345',
    });
    jest.runAllTimersAsync();
    await expect(promise).rejects.toThrow('Password must be at least 8 characters');
  });

  it('rejects when password is shorter than 8 characters', async () => {
    const promise = repo.signIn({ email: 'test@parkly.app', password: '12345' });
    jest.runAllTimersAsync();
    await expect(promise).rejects.toThrow('Invalid credentials');
  });

  it('rejects when email does not match the mock user', async () => {
    const promise = repo.signIn({ email: 'bad@test.com', password: 'password123' });
    jest.runAllTimersAsync();
    await expect(promise).rejects.toThrow('Invalid credentials');
  });
});
