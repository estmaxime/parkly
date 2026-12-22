import { config } from '@/config/env';

/** Longer than the servers' own limit of 15 seconds, so that their answer arrives if there is one. */
export const REQUEST_TIMEOUT_MS = 20_000;
export const UPLOAD_TIMEOUT_MS = 60_000;

/** Runs `request` with a signal that aborts it after `timeoutMs`, or as soon as `outerSignal` aborts. */
export async function withTimeout<T>(
  request: (signal: AbortSignal) => Promise<T>,
  timeoutMs: number,
  outerSignal?: AbortSignal,
): Promise<T> {
  const controller = new AbortController();
  const abort = () => controller.abort();
  const timer = setTimeout(abort, timeoutMs);

  outerSignal?.addEventListener('abort', abort);
  if (outerSignal?.aborted) {
    abort();
  }

  try {
    return await request(controller.signal);
  } finally {
    clearTimeout(timer);
    outerSignal?.removeEventListener('abort', abort);
  }
}

/**
 * `fetch` that gives up after REQUEST_TIMEOUT_MS. It then throws a TypeError, as `fetch` does when the
 * connection is lost, so callers handle both the same way.
 */
export async function fetchWithTimeout(url: string, init: RequestInit = {}): Promise<Response> {
  try {
    return await withTimeout((signal) => fetch(url, { ...init, signal }), REQUEST_TIMEOUT_MS);
  } catch (error) {
    // Only the timeout aborts the request.
    throw (error as { name?: unknown } | null)?.name === 'AbortError'
      ? new TypeError('Network request timed out')
      : error;
  }
}

export function asRecord(value: unknown): Record<string, unknown> | null {
  return value && typeof value === 'object' ? (value as Record<string, unknown>) : null;
}

export function extractStringField(value: Record<string, unknown>, keys: string[]): string | null {
  for (const key of keys) {
    const current = value[key];
    if (typeof current === 'string' && current.trim().length > 0) {
      return current;
    }
  }

  return null;
}

export function extractResponseMessage(payload: unknown, fallback: string): string {
  const envelope = asRecord(payload);
  if (!envelope) {
    return fallback;
  }

  return (
    extractStringField(envelope, ['message', 'error']) ??
    extractStringField(asRecord(envelope.attached) ?? {}, ['message', 'error']) ??
    fallback
  );
}

export function extractRtkQueryErrorMessage(error: unknown, fallback: string): string {
  if (error && typeof error === 'object' && 'data' in error) {
    const data = (error as { data: unknown }).data;
    if (data && typeof data === 'object' && 'message' in data) {
      return String((data as { message: unknown }).message) || fallback;
    }
  }

  return fallback;
}

export function requireApiUrl(missingApiUrlMessage: string): string {
  if (!config.EXPO_PUBLIC_API_URL) {
    throw new Error(missingApiUrlMessage);
  }

  return config.EXPO_PUBLIC_API_URL;
}

export function resolveBackendUrl(path: string, apiUrl: string): URL {
  const baseUrl = new URL(apiUrl);
  const normalizedBasePath = baseUrl.pathname.replace(/\/+$/, '');

  if (!baseUrl.pathname.endsWith('/')) {
    baseUrl.pathname = `${baseUrl.pathname}/`;
  }

  if (normalizedBasePath.endsWith('/api') && path.startsWith('/') && !path.startsWith('/api/')) {
    return new URL(`${normalizedBasePath}${path}`, `${baseUrl.protocol}//${baseUrl.host}`);
  }

  return new URL(path, baseUrl);
}

export function buildApiUrl(path: string, missingApiUrlMessage: string): string {
  return resolveBackendUrl(path, requireApiUrl(missingApiUrlMessage)).toString();
}

export function buildWebSocketUrl(
  path: string,
  accessToken: string,
  missingApiUrlMessage: string,
): string {
  const websocketUrl = resolveBackendUrl(path, requireApiUrl(missingApiUrlMessage));
  websocketUrl.protocol = websocketUrl.protocol === 'https:' ? 'wss:' : 'ws:';
  websocketUrl.searchParams.set('token', accessToken);
  return websocketUrl.toString();
}

export async function parseJsonResponse(response: Response): Promise<unknown> {
  try {
    return await response.json();
  } catch {
    return null;
  }
}
