import type { ExploreParkingItem } from './types';

function asRecord(value: unknown): Record<string, unknown> | null {
  return value && typeof value === 'object' ? (value as Record<string, unknown>) : null;
}

function readString(record: Record<string, unknown>, keys: string[]): string | null {
  for (const key of keys) {
    const value = record[key];
    if (typeof value === 'string' && value.trim().length > 0) {
      return value.trim();
    }
  }

  return null;
}

function readNumber(record: Record<string, unknown>, keys: string[]): number | null {
  for (const key of keys) {
    const value = record[key];

    if (typeof value === 'number' && Number.isFinite(value)) {
      return value;
    }

    if (typeof value === 'string') {
      const parsed = Number(value);
      if (Number.isFinite(parsed)) {
        return parsed;
      }
    }
  }

  return null;
}

function collectStrings(record: Record<string, unknown>, keys: string[]): string[] {
  const values: string[] = [];

  for (const key of keys) {
    const value = readString(record, [key]);
    if (value) {
      values.push(value);
    }
  }

  return values;
}

function extractArrayPayload(payload: unknown): unknown[] {
  if (Array.isArray(payload)) {
    return payload;
  }

  const root = asRecord(payload);
  if (!root) {
    return [];
  }

  const arrayKeys = [
    'attached',
    'data',
    'items',
    'results',
    'parkings',
    'parking_spots',
    'parkingSpots',
    'spots',
    'listings',
  ];

  for (const key of arrayKeys) {
    const value = root[key];
    if (Array.isArray(value)) {
      return value;
    }
  }

  const nestedKeys = ['attached', 'data', 'result'];
  for (const nestedKey of nestedKeys) {
    const nested = asRecord(root[nestedKey]);
    if (!nested) {
      continue;
    }

    for (const key of arrayKeys) {
      const value = nested[key];
      if (Array.isArray(value)) {
        return value;
      }
    }
  }

  return [];
}

function buildSearchText(
  record: Record<string, unknown>,
  title: string,
  addressShort: string,
): string {
  const values = new Set<string>([title, addressShort]);
  const topLevelKeys = [
    'address',
    'location',
    'city',
    'town',
    'municipality',
    'district',
    'state',
    'province',
    'region',
    'postalCode',
    'postal_code',
    'postcode',
    'zip',
    'country',
  ];

  for (const value of collectStrings(record, topLevelKeys)) {
    values.add(value);
  }

  for (const nestedKey of ['address', 'location']) {
    const nested = asRecord(record[nestedKey]);
    if (!nested) {
      continue;
    }

    for (const value of collectStrings(nested, topLevelKeys)) {
      values.add(value);
    }
  }

  return [...values]
    .map((value) => value.toLowerCase())
    .join(' ')
    .trim();
}

function readCoordinates(record: Record<string, unknown>): {
  latitude: number | null;
  longitude: number | null;
} {
  const location =
    asRecord(record.location) ?? asRecord(record.coordinates) ?? asRecord(record.position);

  return {
    latitude:
      readNumber(record, ['latitude', 'lat']) ??
      (location ? readNumber(location, ['latitude', 'lat']) : null),
    longitude:
      readNumber(record, ['longitude', 'lng', 'lon']) ??
      (location ? readNumber(location, ['longitude', 'lng', 'lon']) : null),
  };
}

export function parseParkingRecord(value: unknown, fallbackId?: string): ExploreParkingItem | null {
  const record = asRecord(value);
  if (!record) {
    return null;
  }

  const numericId = readNumber(record, ['id', 'ID']);
  const id =
    readString(record, ['id', 'ID']) ??
    (numericId != null ? String(numericId) : (fallbackId ?? null));
  const title = readString(record, ['title', 'name']) ?? 'Parking spot';
  const addressShort =
    readString(record, ['address_short', 'addressShort', 'address', 'location']) ??
    'Address unavailable';
  const { latitude, longitude } = readCoordinates(record);
  const priceFrom =
    readNumber(record, ['price_from', 'hourly_rate', 'price_per_hour', 'price']) ?? 0;
  const pricingMode = readString(record, ['pricing_mode', 'pricingMode']) ?? 'per_hour';
  const ratingAvg = readNumber(record, ['rating_avg', 'rating']) ?? 0;
  const ratingCount =
    readNumber(record, ['rating_count', 'reviewsCount', 'reviews', 'review_count']) ?? 0;
  const distanceMeters = readNumber(record, ['distance_meters', 'distance']) ?? 0;
  const coverPhotoId = readString(record, ['cover_photo_id', 'coverPhotoId']) ?? null;
  const searchText = buildSearchText(record, title, addressShort);

  if (!id || latitude == null || longitude == null) {
    return null;
  }

  return {
    id,
    title,
    addressShort,
    searchText,
    latitude,
    longitude,
    priceFrom,
    pricingMode,
    ratingAvg,
    ratingCount,
    distanceMeters,
    coverPhotoId,
  };
}

export function parseParkingItems(payload: unknown): ExploreParkingItem[] {
  const items = extractArrayPayload(payload);

  return items
    .map((item) => parseParkingRecord(item))
    .filter((item): item is ExploreParkingItem => item != null);
}
