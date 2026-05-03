import { config } from '@/config/env';

import { HttpAuthRepository } from './http-auth-repository';
import { MockAuthRepository } from './mock-auth-repository';
import type { AuthRepository } from './types';

export type { AuthRepository } from './types';

let repository: AuthRepository | null = null;

export function getAuthRepository(): AuthRepository {
  if (!repository) {
    if (config.EXPO_PUBLIC_AUTH_MODE === 'http') {
      // Lazy require breaks the store -> services -> store circular module reference.
      // By the time any thunk calls getAuthRepository(), the store is already initialised.
      // eslint-disable-next-line @typescript-eslint/no-require-imports
      const { store } = require('@/store/store') as typeof import('@/store/store');
      repository = new HttpAuthRepository(store.dispatch, store.getState);
    } else {
      repository = new MockAuthRepository();
    }
  }

  return repository;
}

/** For testing — allows injecting a fresh repository instance. */
export function _resetAuthRepository(): void {
  repository = null;
}
