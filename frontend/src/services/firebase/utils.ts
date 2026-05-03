import { trackAppError } from '@/services/firebase/analytics';
import { normalizeError } from '@/utils/error';

export function reportError(context: string, error: unknown): void;
export function reportError(error: unknown, context?: string): void;
export function reportError(first: string | unknown, second?: unknown): void {
  const context =
    typeof first === 'string' ? first : typeof second === 'string' ? second : undefined;
  const error = typeof first === 'string' ? second : first;

  try {
    const normalizedError = normalizeError(error);
    trackAppError(context, {
      code: normalizedError.code,
      message: normalizedError.message,
      status: normalizedError.status,
    });
  } catch {
    // Reporting errors should never create another handled app error.
  }
}
