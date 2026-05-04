import { buildMockSession, MOCK_AUTH_ACCOUNTS, MOCK_DELAY_MS, MOCK_USER } from './constants';
import type {
  AuthRepository,
  AuthSession,
  LoginInput,
  RefreshInput,
  RegisterInput,
  SignOutInput,
} from './types';

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

function findAccount(email: string, password: string): AuthSession | null {
  const account = MOCK_AUTH_ACCOUNTS.find(
    (candidate) => candidate.session.user.email === email && candidate.password === password,
  );

  return account?.session ?? null;
}

export class MockAuthRepository implements AuthRepository {
  private currentSession: AuthSession | null = null;

  async signUp(input: RegisterInput): Promise<AuthSession> {
    await delay(MOCK_DELAY_MS);

    if (input.password.length < 8) {
      throw new Error('Password must be at least 8 characters');
    }

    const session = {
      user: {
        ...MOCK_USER,
        email: input.email,
        firstname: input.firstname,
        lastname: input.lastname,
      },
      accessToken: 'mock-access-token',
      refreshToken: 'mock-refresh-token',
    };

    this.currentSession = session;
    return session;
  }

  async signIn(input: LoginInput): Promise<AuthSession> {
    await delay(MOCK_DELAY_MS);

    const session = findAccount(input.email, input.password);
    if (!session) {
      throw new Error('Invalid credentials');
    }

    this.currentSession = session;
    return session;
  }

  async signInWithGoogle(): Promise<AuthSession> {
    await delay(MOCK_DELAY_MS);
    const session = buildMockSession(MOCK_USER, 'mock-access-token', 'mock-refresh-token');
    this.currentSession = session;
    return session;
  }

  async refresh(_input: RefreshInput): Promise<AuthSession> {
    await delay(MOCK_DELAY_MS);

    const baseSession =
      this.currentSession ?? buildMockSession(MOCK_USER, 'mock-access-token', 'mock-refresh-token');
    const refreshedSession = buildMockSession(
      baseSession.user,
      `${baseSession.accessToken}-refreshed`,
      `${baseSession.refreshToken}-refreshed`,
    );

    this.currentSession = refreshedSession;
    return refreshedSession;
  }

  async signOut(_input?: SignOutInput): Promise<void> {
    await delay(300);
    this.currentSession = null;
  }
}
