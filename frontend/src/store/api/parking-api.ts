import { DEFAULT_SEARCH_RADIUS_METERS, PARKINGS_PATH } from '@/services/parking/constants';
import type { ExploreParkingItem, SearchParkingSpotsParams } from '@/services/parking/types';

import { baseApi } from './base-api';

function asRecord(value: unknown): Record<string, unknown> | null {
  return value && typeof value === 'object' ? (value as Record<string, unknown>) : null;
}

function readString(record: Record<string, unknown>, keys: string[]): string | null {
  for (const key of keys) {
    const value = record[key];
    if (typeof value === 'string' && value.trim()) {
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

function parseExploreParkingItem(item: unknown): ExploreParkingItem | null {
  const record = asRecord(item);
  if (!record) {
    return null;
  }

  const id = readString(record, ['id', 'ID']) ?? String(readNumber(record, ['id', 'ID']) ?? '');
  const title = readString(record, ['title', 'name']) ?? 'Parking spot';
  const addressShort =
    readString(record, ['address_short', 'address', 'location']) ?? 'Address unavailable';
  const latitude = readNumber(record, ['latitude', 'lat']);
  const longitude = readNumber(record, ['longitude', 'lng', 'lon']);
  const priceFrom =
    readNumber(record, ['price_from', 'hourly_rate', 'price_per_hour', 'price']) ?? 0;
  const pricingMode = readString(record, ['pricing_mode', 'pricingMode']) ?? 'per_hour';
  const ratingAvg = readNumber(record, ['rating_avg', 'rating']) ?? 0;
  const ratingCount =
    readNumber(record, ['rating_count', 'reviewsCount', 'reviews', 'review_count']) ?? 0;
  const distanceMeters = readNumber(record, ['distance_meters', 'distance']) ?? 0;
  const coverPhotoId = readString(record, ['cover_photo_id', 'coverPhotoId']) ?? null;

  if (!id || latitude == null || longitude == null) {
    return null;
  }

  return {
    id,
    title,
    addressShort,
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

function extractArrayPayload(payload: unknown): unknown[] {
  if (Array.isArray(payload)) {
    return payload;
  }

  const root = asRecord(payload);
  if (!root) {
    return [];
  }

  const candidates = [root.data, root.items, root.attached, root.results];
  for (const candidate of candidates) {
    if (Array.isArray(candidate)) {
      return candidate;
    }
  }

  return [];
}

function parseExploreParkingItems(payload: unknown): ExploreParkingItem[] {
  return extractArrayPayload(payload)
    .map(parseExploreParkingItem)
    .filter((item): item is ExploreParkingItem => item != null);
}

export const parkingApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    searchParkingSpots: build.mutation<ExploreParkingItem[], SearchParkingSpotsParams | void>({
      query: (params) => {
        if (params?.latitude != null && params.longitude != null) {
          return {
            url: PARKINGS_PATH,
            method: 'GET',
            params: {
              lat: String(params.latitude),
              lng: String(params.longitude),
              radius_m: String(params.radiusMeters ?? DEFAULT_SEARCH_RADIUS_METERS),
            },
          };
        }

        return {
          url: PARKINGS_PATH,
          method: 'GET',
        };
      },
      transformResponse: (payload: unknown) => {
        const parsed = parseExploreParkingItems(payload);
        if (!parsed.length) {
          throw new Error('Parking endpoint returned no valid records');
        }
        return parsed;
      },
    }),
  }),
});
