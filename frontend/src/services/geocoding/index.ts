import * as Location from 'expo-location';

import { fetchWithTimeout } from '@/services/shared/http';
import type { Coordinate } from '@/utils/geo';

type NominatimResult = {
  lat?: string;
  lon?: string;
};

const NOMINATIM_ENDPOINT = 'https://nominatim.openstreetmap.org/search';

let cachedSearchResults = new Map<string, Coordinate | null>();
let inFlightSearches = new Map<string, Promise<Coordinate | null>>();

function normalizeQuery(query: string): string {
  return query.trim().toLowerCase();
}

function toCoordinate(lat: unknown, lon: unknown): Coordinate | null {
  if (typeof lat !== 'string' || typeof lon !== 'string') {
    return null;
  }

  const latitude = Number(lat);
  const longitude = Number(lon);

  if (!Number.isFinite(latitude) || !Number.isFinite(longitude)) {
    return null;
  }

  return { latitude, longitude };
}

async function searchWithNominatim(query: string): Promise<Coordinate | null> {
  const url =
    `${NOMINATIM_ENDPOINT}?format=jsonv2` +
    `&q=${encodeURIComponent(query)}` +
    '&limit=1' +
    '&addressdetails=1';

  const response = await fetchWithTimeout(url, {
    headers: {
      Accept: 'application/json',
      'User-Agent': 'Parkly/1.0 (mobile app)',
    },
  });

  if (!response.ok) {
    return null;
  }

  const payload = (await response.json()) as unknown;
  if (!Array.isArray(payload) || payload.length === 0) {
    return null;
  }

  const first = payload[0] as NominatimResult | undefined;
  if (!first) {
    return null;
  }

  return toCoordinate(first.lat, first.lon);
}

async function searchWithExpoLocation(query: string): Promise<Coordinate | null> {
  try {
    const results = await Location.geocodeAsync(query);
    const first = results[0];

    if (!first) {
      return null;
    }

    return {
      latitude: first.latitude,
      longitude: first.longitude,
    };
  } catch {
    return null;
  }
}

export async function resolveSearchCoordinate(query: string): Promise<Coordinate | null> {
  const trimmedQuery = query.trim();
  const normalizedQuery = normalizeQuery(trimmedQuery);
  if (!normalizedQuery) {
    return null;
  }

  const cachedResult = cachedSearchResults.get(normalizedQuery);
  if (cachedResult !== undefined) {
    return cachedResult;
  }

  const inFlight = inFlightSearches.get(normalizedQuery);
  if (inFlight) {
    return inFlight;
  }

  const request = (async () => {
    let result: Coordinate | null = null;

    try {
      result = await searchWithNominatim(trimmedQuery);
    } catch {
      result = null;
    }

    if (!result) {
      result = await searchWithExpoLocation(trimmedQuery);
    }

    if (result) {
      cachedSearchResults.set(normalizedQuery, result);
    }

    return result;
  })();

  inFlightSearches.set(normalizedQuery, request);

  try {
    return await request;
  } finally {
    inFlightSearches.delete(normalizedQuery);
  }
}

export function _resetSearchCoordinateCache(): void {
  cachedSearchResults = new Map();
  inFlightSearches = new Map();
}
