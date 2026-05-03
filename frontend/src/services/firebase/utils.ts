import { trackAppError } from '@/services/firebase/analytics';
import { normalizeError } from '@/utils/error';
import { logger } from '@/utils/logger';

// Report handled application errors without surfacing them as LogBox exceptions.
export function reportError(error: unknown, context?: string): void {
  try {
    const normalizedError = normalizeError(error);

    logger.log('Handled error reported:', normalizedError.message, context);
    trackAppError(context, normalizedError.message);
  } catch (e) {
    logger.error('Failed to report error:', e);
  }
}
