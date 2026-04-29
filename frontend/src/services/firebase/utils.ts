import { trackAppError } from '@/services/firebase/analytics';
import { normalizeError } from '@/utils/error';

// Report handled app errors through the analytics event stream.
export function reportError(context: string, error: unknown): void {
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
