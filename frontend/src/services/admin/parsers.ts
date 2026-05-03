import { isAuthUserRole } from '@/services/auth/types';

import type { AdminCount, AdminUser } from './types';

function readCountValue(value: unknown): number | null {
  if (typeof value === 'number' && Number.isFinite(value)) {
    return value;
  }

  if (typeof value === 'string') {
    const parsed = Number(value);
    if (Number.isFinite(parsed)) {
      return parsed;
    }
  }

  return null;
}

function asRecord(value: unknown): Record<string, unknown> | null {
  return value && typeof value === 'object' ? (value as Record<string, unknown>) : null;
}

function readNumber(record: Record<string, unknown>, keys: string[]): number | null {
  for (const key of keys) {
    const value = readCountValue(record[key]);
    if (value != null) {
      return value;
    }
  }

  return null;
}

function readString(record: Record<string, unknown>, keys: string[]): string | null {
  for (const key of keys) {
    const value = record[key];
    if (typeof value === 'string' && value.trim().length > 0) {
      return value.trim();
    }

    const numericValue = readCountValue(value);
    if (numericValue != null) {
      return String(numericValue);
    }
  }

  return null;
}

function collectRecords(payload: unknown, preferredKeys: string[]): Record<string, unknown>[] {
  const queue: Record<string, unknown>[] = [];
  const visited = new Set<Record<string, unknown>>();
  const root = asRecord(payload);

  if (root) {
    queue.push(root);
    visited.add(root);
  }

  for (let index = 0; index < queue.length; index += 1) {
    const record = queue[index];

    for (const key of preferredKeys) {
      const nested = asRecord(record[key]);
      if (nested && !visited.has(nested)) {
        visited.add(nested);
        queue.push(nested);
      }
    }

    for (const value of Object.values(record)) {
      const nested = asRecord(value);
      if (nested && !visited.has(nested)) {
        visited.add(nested);
        queue.push(nested);
      }
    }
  }

  return queue;
}

function extractItems(payload: unknown, collectionKeys: string[]): unknown[] {
  if (Array.isArray(payload)) {
    return payload;
  }

  const records = collectRecords(payload, [
    'attached',
    'data',
    'items',
    'results',
    'meta',
    'pagination',
    ...collectionKeys,
  ]);
  const orderedKeys = [
    ...collectionKeys,
    'attached',
    'items',
    'data',
    'results',
    'rows',
    'list',
    'records',
  ];

  for (const record of records) {
    for (const key of orderedKeys) {
      const value = record[key];
      if (Array.isArray(value)) {
        return value;
      }
    }
  }

  return [];
}

function readUserString(
  record: Record<string, unknown>,
  nested: Record<string, unknown> | null,
  keys: string[],
): string | null {
  return (nested ? readString(nested, keys) : null) ?? readString(record, keys);
}

function splitFullName(name: string | null): { firstname: string | null; lastname: string | null } {
  if (!name) {
    return { firstname: null, lastname: null };
  }

  const [firstname, ...rest] = name.split(/\s+/);
  return {
    firstname: firstname || null,
    lastname: rest.join(' ') || null,
  };
}

function parseAdminUserRecord(value: unknown): AdminUser | null {
  const record = asRecord(value);
  if (!record) {
    return null;
  }

  const nestedUser = asRecord(record.user);
  const id = readUserString(record, nestedUser, ['id', 'ID', 'uuid', 'user_id', 'userId']);
  const email = readUserString(record, nestedUser, ['email', 'Email']);
  const fullName = readUserString(record, nestedUser, [
    'name',
    'full_name',
    'fullName',
    'display_name',
    'displayName',
  ]);
  const splitName = splitFullName(fullName);
  const firstname =
    readUserString(record, nestedUser, [
      'firstname',
      'first_name',
      'firstName',
      'Firstname',
      'given_name',
      'givenName',
    ]) ??
    splitName.firstname ??
    (email ? email.split('@')[0] : null);
  const lastname =
    readUserString(record, nestedUser, [
      'lastname',
      'last_name',
      'lastName',
      'Lastname',
      'family_name',
      'familyName',
    ]) ??
    splitName.lastname ??
    '';
  const rawRole = nestedUser?.role ?? record.role;
  const role = isAuthUserRole(rawRole) ? rawRole : 'normal_user';
  const avatarUrl = readUserString(record, nestedUser, [
    'avatar_url',
    'avatarUrl',
    'avatar',
    'photo_url',
    'photoUrl',
    'image_url',
    'imageUrl',
    'profile_picture',
    'profilePicture',
  ]);

  if (!id || !email || !firstname) {
    return null;
  }

  return {
    avatarUrl,
    email,
    firstname,
    id,
    lastname,
    role,
  };
}

function extractTotal(payload: unknown, totalKeys: string[]): number | null {
  const records = collectRecords(payload, ['attached', 'meta', 'pagination']);
  const orderedKeys = [
    ...totalKeys,
    'total',
    'count',
    'totalCount',
    'total_count',
    'recordsTotal',
    'records_total',
  ];

  for (const record of records) {
    const value = readNumber(record, orderedKeys);
    if (value != null) {
      return value;
    }
  }

  return null;
}

export function parseAdminCount(
  payload: unknown,
  options: {
    collectionKeys?: string[];
    totalKeys?: string[];
  } = {},
): AdminCount {
  const rawValue = readCountValue(payload);
  if (rawValue != null) {
    return rawValue;
  }

  const items = extractItems(payload, options.collectionKeys ?? []);
  const inferredTotal = items.length;
  const exactTotal = extractTotal(payload, options.totalKeys ?? []);

  return exactTotal ?? inferredTotal;
}

export function parseAdminUsers(payload: unknown): AdminUser[] {
  return extractItems(payload, ['users'])
    .map((item) => parseAdminUserRecord(item))
    .filter((item): item is AdminUser => item != null);
}
