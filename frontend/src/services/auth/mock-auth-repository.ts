import { MOCK_DELAY_MS, MOCK_USER } from './constants';
import type { AuthRepository, AuthSession, LoginInput, RefreshInput, RegisterInput } from './types';

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

export class MockAuthRepository implements AuthRepository {
  async signUp(input: RegisterInput): Promise<AuthSession> {
    await delay(MOCK_DELAY_MS);

    if (input.password.length < 8) {
      throw new Error('Password must be at least 8 characters');
    }

    return {
      user: {
        ...MOCK_USER,
        email: input.email,
        firstname: input.firstname,
        lastname: input.lastname,
      },
      accessToken: 'mock-access-token',
      refreshToken: 'mock-refresh-token',
    };
  }

  async signIn(input: LoginInput): Promise<AuthSession> {
    await delay(MOCK_DELAY_MS);

    if (input.email !== MOCK_USER.email || input.password.length < 8) {
      throw new Error('Invalid credentials');
    }

    return {
      user: { ...MOCK_USER, email: input.email },
      accessToken: 'mock-access-token',
      refreshToken: 'mock-refresh-token',
    };
  }

  async signInWithGoogle(): Promise<AuthSession> {
    await delay(MOCK_DELAY_MS);
    return {
      user: MOCK_USER,
      accessToken: 'mock-access-token',
      refreshToken: 'mock-refresh-token',
    };
  }

  async refresh(_input: RefreshInput): Promise<AuthSession> {
    await delay(MOCK_DELAY_MS);
    return {
      user: MOCK_USER,
      accessToken: 'mock-access-token-refreshed',
      refreshToken: 'mock-refresh-token-refreshed',
    };
  }

  async signOut(): Promise<void> {
    await delay(300);
  }
}
