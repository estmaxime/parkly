import type { AuthSession, AuthTokens, AuthUserRole } from './types';
import { isAuthUserRole } from './types';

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

export function extractMessageFromResponse(payload: unknown, fallback: string): string {
  const root = asRecord(payload);
  if (!root) return fallback;

  const directMessage = extractStringField(root, ['message', 'error']);
  if (directMessage) return directMessage;

  const attached = asRecord(root.attached);
  if (!attached) return fallback;
  return extractStringField(attached, ['message', 'error']) ?? fallback;
}

function parseRole(value: unknown, fallback: AuthUserRole = 'normal_user'): AuthUserRole {
  return isAuthUserRole(value) ? value : fallback;
}

export function parseAuthSession(payload: unknown): AuthSession | null {
  const root = asRecord(payload);
  const candidate = asRecord(root?.attached) ?? root;
  if (!candidate) return null;

  const accessToken = extractStringField(candidate, ['accessToken', 'access_token']);
  const refreshToken = extractStringField(candidate, ['refreshToken', 'refresh_token']);
  const user = asRecord(candidate.user);

  if (!accessToken || !refreshToken || !user) return null;

  const id = extractStringField(user, ['id', 'ID']);
  const email = extractStringField(user, ['email', 'Email']);
  const firstname = extractStringField(user, ['firstname', 'first_name', 'Firstname']);
  const lastname = extractStringField(user, ['lastname', 'last_name', 'Lastname']);
  const role = parseRole(user.role ?? candidate.role);
  const avatarUrl = extractStringField(user, [
    'avatar_url',
    'avatarUrl',
    'avatar',
    'photo_url',
    'photoUrl',
    'image_url',
    'imageUrl',
  ]);

  if (!id || !email || !firstname || !lastname) return null;

  return {
    user: { id, email, firstname, lastname, role, avatarUrl },
    accessToken,
    refreshToken,
  };
}

export function parseAuthTokens(payload: unknown): AuthTokens | null {
  const root = asRecord(payload);
  const candidate = asRecord(root?.attached) ?? root;
  if (!candidate) return null;

  const user = asRecord(candidate.user);
  const accessToken = extractStringField(candidate, ['accessToken', 'access_token']);
  const refreshToken = extractStringField(candidate, ['refreshToken', 'refresh_token']);
  const userId =
    extractStringField(candidate, ['userId', 'user_id', 'id', 'ID']) ??
    (user ? extractStringField(user, ['id', 'ID']) : null);

  if (!accessToken || !refreshToken || !userId) return null;

  return {
    accessToken,
    refreshToken,
    userId,
    role: parseRole(candidate.role ?? user?.role),
  };
}
