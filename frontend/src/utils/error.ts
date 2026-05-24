export interface NormalizedError {
  message: string;
  code?: string;
  fieldErrors?: Record<string, string>;
  status?: number;
}

const DEFAULT_ERROR_MESSAGE = 'An unexpected error occurred';

const STATUS_FALLBACKS: Record<number, string> = {
  400: 'Some information needs to be corrected.',
  401: 'Sign in again to continue.',
  403: 'You do not have permission to perform this action.',
  404: 'The requested item could not be found.',
  409: 'This action conflicts with existing data.',
  422: 'Some information needs to be corrected.',
  500: 'The server is unavailable. Try again shortly.',
};

type AppErrorInput = NormalizedError & {
  originalError?: unknown;
};

export class AppError extends Error {
  readonly code?: string;
  readonly fieldErrors?: Record<string, string>;
  readonly originalError?: unknown;
  readonly status?: number;

  constructor({ code, fieldErrors, message, originalError, status }: AppErrorInput) {
    super(message);
    this.name = 'AppError';
    this.code = code;
    this.fieldErrors = fieldErrors;
    this.originalError = originalError;
    this.status = status;
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return value != null && typeof value === 'object';
}

function extractStringField(value: Record<string, unknown> | null, keys: string[]): string | null {
  if (!value) return null;

  for (const key of keys) {
    const field = value[key];
    if (typeof field === 'string' && field.trim().length > 0) {
      return field.trim();
    }
  }

  return null;
}

function extractStatus(value: Record<string, unknown> | null): number | undefined {
  if (!value) return undefined;

  const status = value.status ?? value.originalStatus;
  return typeof status === 'number' && Number.isFinite(status) ? status : undefined;
}

function stringifyFieldError(value: unknown): string | null {
  if (typeof value === 'string' && value.trim().length > 0) {
    return value.trim();
  }

  if (Array.isArray(value)) {
    const messages = value.map(stringifyFieldError).filter((item): item is string => Boolean(item));
    return messages.length > 0 ? messages.join(', ') : null;
  }

  if (isRecord(value)) {
    const message = extractStringField(value, ['message', 'error']);
    if (message) return message;
  }

  return null;
}

function extractFieldErrors(value: unknown): Record<string, string> | undefined {
  if (!isRecord(value)) return undefined;

  const entries = Object.entries(value)
    .map(([field, fieldError]) => [field, stringifyFieldError(fieldError)] as const)
    .filter((entry): entry is readonly [string, string] => Boolean(entry[1]));

  return entries.length > 0 ? Object.fromEntries(entries) : undefined;
}

function mergeFieldErrors(
  ...fieldErrors: (Record<string, string> | undefined)[]
): Record<string, string> | undefined {
  const merged = Object.assign({}, ...fieldErrors.filter(Boolean));
  return Object.keys(merged).length > 0 ? merged : undefined;
}

function getPayloadRecord(root: Record<string, unknown>): Record<string, unknown> | null {
  return isRecord(root.data) ? root.data : null;
}

function getAttachedRecord(
  ...records: (Record<string, unknown> | null)[]
): Record<string, unknown> | null {
  for (const record of records) {
    if (record && isRecord(record.attached)) {
      return record.attached;
    }
  }

  return null;
}

function getStringPayload(root: Record<string, unknown>): string | null {
  if (typeof root.data === 'string' && root.data.trim().length > 0) {
    return root.data.trim();
  }

  return null;
}

function getStatusFallback(status: number | undefined, fallback: string): string {
  if (status == null) return fallback;
  return STATUS_FALLBACKS[status] ?? (status >= 500 ? STATUS_FALLBACKS[500] : fallback);
}

function getQueryErrorFallback(root: Record<string, unknown>, fallback: string): string {
  if (root.status === 'FETCH_ERROR' || root.status === 'TIMEOUT_ERROR') {
    return 'Network request failed. Check your connection and try again.';
  }

  if (root.status === 'PARSING_ERROR') {
    return 'The server returned an invalid response. Try again.';
  }

  return fallback;
}

export function normalizeError(error: unknown, fallback = DEFAULT_ERROR_MESSAGE): NormalizedError {
  if (error instanceof AppError) {
    return {
      message: error.message,
      code: error.code,
      fieldErrors: error.fieldErrors,
      status: error.status,
    };
  }

  if (error instanceof Error) {
    const record = error as unknown as Record<string, unknown>;
    const status = extractStatus(record);
    const code = extractStringField(record, ['code', 'errorCode', 'error_code']) ?? undefined;
    const fieldErrors = extractFieldErrors(record.fieldErrors ?? record.errors);

    return {
      message: error.message.trim() || getStatusFallback(status, fallback),
      code,
      fieldErrors,
      status,
    };
  }

  if (typeof error === 'object' && error !== null) {
    const root = error as Record<string, unknown>;
    const payload = getPayloadRecord(root);
    const attached = getAttachedRecord(payload, root);
    const status = extractStatus(root) ?? extractStatus(payload);
    const code =
      extractStringField(payload, ['code', 'errorCode', 'error_code']) ??
      extractStringField(root, ['code', 'errorCode', 'error_code']) ??
      undefined;
    const fieldErrors = mergeFieldErrors(
      extractFieldErrors(payload?.errors),
      extractFieldErrors(attached?.errors),
      extractFieldErrors(root.errors),
      extractFieldErrors(root.fieldErrors),
    );
    const message =
      extractStringField(payload, ['message', 'error']) ??
      extractStringField(attached, ['message', 'error']) ??
      extractStringField(root, ['message']) ??
      (typeof root.status === 'string' ? null : extractStringField(root, ['error'])) ??
      getStringPayload(root) ??
      getQueryErrorFallback(root, getStatusFallback(status, fallback));

    return {
      message,
      code,
      fieldErrors,
      status,
    };
  }

  if (typeof error === 'string') {
    return { message: error.trim() || fallback };
  }

  return { message: fallback };
}

export function toAppError(error: unknown, fallback = DEFAULT_ERROR_MESSAGE): AppError {
  if (error instanceof AppError) {
    return error;
  }

  return new AppError({ ...normalizeError(error, fallback), originalError: error });
}

export function getErrorMessage(error: unknown, fallback: string): string {
  return normalizeError(error, fallback).message;
}

export function getFieldErrorMessages(error: unknown): string[] {
  const fieldErrors = normalizeError(error).fieldErrors;
  if (!fieldErrors) return [];

  return Object.entries(fieldErrors).map(([field, message]) => `${field}: ${message}`);
}
