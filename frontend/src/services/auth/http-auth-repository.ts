import { authApi } from '@/store/api/auth-api';
import type { AppDispatch } from '@/store/store';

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

  async refresh(input: RefreshInput): Promise<AuthSession> {
    const result = await this.dispatch(authApi.endpoints.refresh.initiate(input));
    if ('error' in result) throw new Error(extractMessage(result.error, 'Token refresh failed'));
    return result.data;
  }

  async signOut(): Promise<void> {
    await this.dispatch(authApi.endpoints.signOut.initiate());
  }
}
