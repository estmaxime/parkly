import { createRepositoryAccessor } from '@/services/utils';

import { HttpAuthRepository } from './http-auth-repository';
import { MockAuthRepository } from './mock-auth-repository';
import type { AuthRepository } from './types';

export type { AuthRepository } from './types';

const repositoryAccessor = createRepositoryAccessor<AuthRepository>({
  createHttp: (dispatch) => new HttpAuthRepository(dispatch),
  createMock: () => new MockAuthRepository(),
});

export function getAuthRepository(): AuthRepository {
  return repositoryAccessor.get();
}

/** For testing — allows injecting a fresh repository instance. */
export function _resetAuthRepository(): void {
  repositoryAccessor.reset();
}
