import type { ProfileRole, ProfileUser } from './types';

export type ProfileNamePreview = {
  firstname: string;
  id: string;
  lastname: string;
};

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
    photoId: extractStringField(candidate, ['photoID', 'photoId', 'photo_id']),
    avatarUrl: null,
    createdAt: extractStringField(candidate, [
      'created_at',
      'createdAt',
      'inserted_at',
      'insertedAt',
    ]),
  };
}

function parseProfileNamePreview(payload: unknown): ProfileNamePreview | null {
  const root = asRecord(payload);
  const attached = asRecord(root?.attached);
  const candidate = asRecord(attached?.user) ?? attached ?? asRecord(root?.user) ?? root;

  if (!candidate) {
    return null;
  }

  const id = extractStringField(candidate, ['id', 'ID']);
  const firstname = extractStringField(candidate, ['firstname', 'first_name', 'Firstname']) ?? '';
  const lastname = extractStringField(candidate, ['lastname', 'last_name', 'Lastname']) ?? '';

  if (!id) {
    return null;
  }

  return {
    firstname,
    id,
    lastname,
  };
}

export function parseProfileUserPayload(payload: unknown): ProfileUser {
  const user = parseProfileUser(payload);

  if (!user) {
    throw new Error('Profile endpoint returned no valid record');
  }

  return user;
}

export function parseProfileNamePreviewPayload(payload: unknown): ProfileNamePreview {
  const user = parseProfileNamePreview(payload);

  if (!user) {
    throw new Error('Profile endpoint returned no valid record');
  }

  return user;
}

export function parseDownloadUrl(payload: unknown): string {
  const root = payload && typeof payload === 'object' ? (payload as Record<string, unknown>) : {};

  const attached =
    root.attached && typeof root.attached === 'object'
      ? (root.attached as Record<string, unknown>)
      : root;

  if (typeof attached.download_url === 'string') {
    return attached.download_url;
  }

  if (typeof attached.downloadUrl === 'string') {
    return attached.downloadUrl;
  }

  if (typeof attached.url === 'string') {
    return attached.url;
  }

  return '';
}
