import type { ApiError } from '@/services/auth/types';

export interface NormalizedError {
  message: string;
  code?: string;
  status?: number;
}

export function normalizeError(error: unknown): NormalizedError {
  if (error instanceof Error) {
    return { message: error.message };
  }

  if (typeof error === 'object' && error !== null) {
    const apiError = error as Partial<ApiError>;
    return {
      message: apiError.message ?? 'An unexpected error occurred',
      code: apiError.code,
      status: apiError.status,
    };
  }

  if (typeof error === 'string') {
    return { message: error };
  }

  return { message: 'An unexpected error occurred' };
}

export function getErrorMessage(error: unknown, fallback: string): string {
  return error instanceof Error && error.message.trim().length > 0 ? error.message : fallback;
}
