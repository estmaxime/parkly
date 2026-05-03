import type { ProfileRole, ProfileUser } from './types';

function asRecord(value: unknown): Record<string, unknown> | null {
  return value && typeof value === 'object' ? (value as Record<string, unknown>) : null;
}

function extractStringField(value: Record<string, unknown>, keys: string[]): string | null {
  for (const key of keys) {
    const current = value[key];
    if (typeof current === 'string' && current.trim().length > 0) {
      return current;
    }
  }

  return null;
}

function parseRole(value: string | null): ProfileRole {
  if (value === 'parking_owner' || value === 'admin' || value === 'normal_user') {
    return value;
  }

  return 'normal_user';
}

function parseProfileUser(payload: unknown): ProfileUser | null {
  const root = asRecord(payload);
  const attached = asRecord(root?.attached);
  const candidate = asRecord(attached?.user) ?? attached ?? asRecord(root?.user) ?? root;

  if (!candidate) {
    return null;
  }

  const id = extractStringField(candidate, ['id', 'ID']);
  const email = extractStringField(candidate, ['email', 'Email']);

  // id and email are the only truly required fields — name fields may be empty
  // for accounts created via OAuth without a full profile (e.g. Google sign-in).
  if (!id || !email) {
    return null;
  }

  const firstname = extractStringField(candidate, ['firstname', 'first_name', 'Firstname']) ?? '';
  const lastname = extractStringField(candidate, ['lastname', 'last_name', 'Lastname']) ?? '';

  return {
    id,
    email,
    firstname,
    lastname,
    role: parseRole(extractStringField(candidate, ['role', 'Role'])),
    avatarUrl: extractStringField(candidate, ['avatar_url', 'avatarUrl', 'avatar']),
    createdAt: extractStringField(candidate, [
      'created_at',
      'createdAt',
      'inserted_at',
      'insertedAt',
    ]),
  };
}

export function parseProfileUserPayload(payload: unknown): ProfileUser {
  const user = parseProfileUser(payload);

  if (!user) {
    throw new Error('Profile endpoint returned no valid record');
  }

  return user;
}
