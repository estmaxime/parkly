import { config } from '@/config/env';
import { reportError } from '@/services/firebase/utils';
import type { AppDispatch } from '@/store/store';

type ApiResult<T> = { data?: T; error?: never } | { data?: T; error: unknown };

type RepositoryFactories<T> = {
  createHttp: (dispatch: AppDispatch) => T;
  createMock: () => T;
};

function loadStoreDispatch(): AppDispatch {
  // Lazy require breaks the store -> services -> store circular module reference.
  // By the time feature code asks for a repository, the store is already initialised.
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const { store } = require('@/store/store') as typeof import('@/store/store');
  return store.dispatch;
}

export function createApiModeRepository<T>(factories: RepositoryFactories<T>): T {
  if (config.EXPO_PUBLIC_API_MODE === 'http') {
    return factories.createHttp(loadStoreDispatch());
  }

  return factories.createMock();
}

export function createRepositoryAccessor<T>(factories: RepositoryFactories<T>) {
  let repository: T | null = null;

  return {
    get(): T {
      if (!repository) {
        repository = createApiModeRepository(factories);
      }

      return repository;
    },
    reset(): void {
      repository = null;
    },
  };
}

export function extractApiErrorMessage(error: unknown, fallback: string): string {
  if (error && typeof error === 'object' && 'data' in error) {
    const data = (error as { data: unknown }).data;
    if (data && typeof data === 'object' && 'message' in data) {
      return String((data as { message: unknown }).message) || fallback;
    }
  }

  return fallback;
}

export function unwrapApiData<T>(result: ApiResult<T>, fallback: string): T {
  if ('error' in result) {
    throw new Error(extractApiErrorMessage(result.error, fallback));
  }

  if (result.data == null) {
    throw new Error(fallback);
  }

  return result.data;
}

export function assertApiSuccess(result: ApiResult<unknown>, fallback: string): void {
  if ('error' in result) {
    throw new Error(extractApiErrorMessage(result.error, fallback));
  }
}

export async function withReportedServiceError<T>(
  context: string,
  action: () => Promise<T>,
  onError?: (error: unknown) => void,
): Promise<T> {
  try {
    return await action();
  } catch (error) {
    onError?.(error);
    reportError(error, context);
    throw error;
  }
}
