import { trackAppError } from '@/services/firebase/analytics';
import { normalizeError } from '@/utils/error';
import { logger } from '@/utils/logger';

// Report errors through the shared app logger and analytics event stream.
export function reportError(error: unknown, context?: string): void {
  try {
    const normalizedError = normalizeError(error);

    logger.error('Error reported:', normalizedError.message, context);
    trackAppError(context, normalizedError.message);
  } catch (e) {
    logger.error('Failed to report error:', e);
  }
}
