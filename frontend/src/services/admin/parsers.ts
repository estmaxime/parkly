import type { AdminCount } from './types';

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
  const orderedKeys = [...collectionKeys, 'items', 'data', 'results', 'rows', 'list', 'records'];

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
