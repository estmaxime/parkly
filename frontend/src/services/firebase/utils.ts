import { trackAppError } from '@/services/firebase/analytics';
import { recordCrashlyticsError } from '@/services/firebase/crashlytics';
import { normalizeError } from '@/utils/error';

function buildCrashlyticsError(
  context: string | undefined,
  error: unknown,
  normalizedMessage: string,
  normalizedCode?: string,
  normalizedStatus?: number,
): Error {
  const messageParts = [
    context,
    normalizedStatus != null ? `status=${normalizedStatus}` : undefined,
    normalizedMessage,
  ].filter(Boolean);
  const crashlyticsError = new Error(messageParts.join(' | '));

  crashlyticsError.name =
    normalizedCode ??
    (error instanceof Error && error.name.trim().length > 0 ? error.name : 'AppError');

  if (error instanceof Error && error.stack) {
    crashlyticsError.stack = error.stack;
  }

  return crashlyticsError;
}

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
    recordCrashlyticsError(
      buildCrashlyticsError(
        context,
        error,
        normalizedError.message,
        normalizedError.code,
        normalizedError.status,
      ),
      { code: normalizedError.code },
    );
  } catch {
    // Reporting errors should never create another handled app error.
  }
}
