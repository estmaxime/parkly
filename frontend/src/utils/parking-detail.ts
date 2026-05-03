import type { ParkingSpotDetail } from '@/services/parking';
import { METERS_PER_MILE } from '@/utils/explore';

import { DETAIL_DESCRIPTION_FALLBACK } from '../constants/parking-detail';

const DEFAULT_PARKING_TITLE = 'Parking spot';
const DEFAULT_ADDRESS = 'Address unavailable';
const DEFAULT_OWNER_NAME = 'Parking host';
const DEFAULT_AVAILABILITY_LABEL = 'Available Now';
const GOOGLE_MAPS_PROTOCOL = 'https:';
const GOOGLE_MAPS_HOST = 'www.google.com';
const GOOGLE_MAPS_PATH = '/maps/search/';

export type DetailRouteParams = {
  id?: string | string[];
  title?: string | string[];
  addressShort?: string | string[];
  coverPhotoId?: string | string[];
  latitude?: string | string[];
  longitude?: string | string[];
  priceFrom?: string | string[];
  ratingAvg?: string | string[];
  ratingCount?: string | string[];
  distanceMeters?: string | string[];
};

function readStringParam(value: string | string[] | undefined): string | null {
  if (Array.isArray(value)) {
    return value[0] ?? null;
  }

  return typeof value === 'string' && value.trim().length > 0 ? value : null;
}

export function readDetailRouteStringParam(value: string | string[] | undefined): string | null {
  return readStringParam(value);
}

function readNumberParam(value: string | string[] | undefined): number | null {
  const raw = readStringParam(value);
  if (!raw) {
    return null;
  }

  const parsed = Number(raw);
  return Number.isFinite(parsed) ? parsed : null;
}

export function buildFallbackDetailFromParams(params: DetailRouteParams): ParkingSpotDetail | null {
  const parkingId = readStringParam(params.id);
  const latitude = readNumberParam(params.latitude);
  const longitude = readNumberParam(params.longitude);

  if (!parkingId || latitude == null || longitude == null) {
    return null;
  }

  return {
    id: parkingId,
    title: readStringParam(params.title) ?? DEFAULT_PARKING_TITLE,
    addressShort: readStringParam(params.addressShort) ?? DEFAULT_ADDRESS,
    addressFull: readStringParam(params.addressShort) ?? DEFAULT_ADDRESS,
    description: DETAIL_DESCRIPTION_FALLBACK,
    latitude,
    longitude,
    priceFrom: readNumberParam(params.priceFrom) ?? 0,
    pricingMode: 'per_hour',
    ratingAvg: readNumberParam(params.ratingAvg) ?? 0,
    ratingCount: readNumberParam(params.ratingCount) ?? 0,
    distanceMeters: readNumberParam(params.distanceMeters) ?? 0,
    coverPhotoId: readStringParam(params.coverPhotoId),
    photoUrls: [],
    owner: {
      id: null,
      name: DEFAULT_OWNER_NAME,
      avatarUrl: null,
      photoId: null,
      isOnline: false,
      statusLabel: DEFAULT_OWNER_NAME,
    },
    features: [],
    availabilityLabel: DEFAULT_AVAILABILITY_LABEL,
  };
}

export function mergeWithFallback(
  detail: ParkingSpotDetail | null,
  fallback: ParkingSpotDetail | null,
): ParkingSpotDetail | null {
  if (!detail) {
    return fallback;
  }

  if (!fallback) {
    return detail;
  }

  return {
    ...detail,
    title: detail.title === DEFAULT_PARKING_TITLE ? fallback.title : detail.title,
    addressShort:
      detail.addressShort === DEFAULT_ADDRESS ? fallback.addressShort : detail.addressShort,
    addressFull: detail.addressFull === DEFAULT_ADDRESS ? fallback.addressFull : detail.addressFull,
    description:
      detail.description === DETAIL_DESCRIPTION_FALLBACK
        ? fallback.description
        : detail.description,
    priceFrom: detail.priceFrom > 0 ? detail.priceFrom : fallback.priceFrom,
    ratingAvg: detail.ratingAvg > 0 ? detail.ratingAvg : fallback.ratingAvg,
    ratingCount: detail.ratingCount > 0 ? detail.ratingCount : fallback.ratingCount,
    distanceMeters: detail.distanceMeters > 0 ? detail.distanceMeters : fallback.distanceMeters,
    coverPhotoId: detail.coverPhotoId ?? fallback.coverPhotoId,
    photoUrls: detail.photoUrls.length ? detail.photoUrls : fallback.photoUrls,
    owner: {
      ...fallback.owner,
      ...detail.owner,
      name: detail.owner.name === DEFAULT_OWNER_NAME ? fallback.owner.name : detail.owner.name,
      avatarUrl: detail.owner.avatarUrl ?? fallback.owner.avatarUrl,
      photoId: detail.owner.photoId ?? fallback.owner.photoId,
      isOnline: detail.owner.isOnline || fallback.owner.isOnline,
      statusLabel:
        detail.owner.statusLabel === DEFAULT_OWNER_NAME
          ? fallback.owner.statusLabel
          : detail.owner.statusLabel,
    },
    features: detail.features.length ? detail.features : fallback.features,
    availabilityLabel:
      detail.availabilityLabel === DEFAULT_AVAILABILITY_LABEL
        ? fallback.availabilityLabel
        : detail.availabilityLabel,
  };
}

export function formatDistanceLabel(distanceMeters: number): string {
  if (distanceMeters <= 0) {
    return 'Nearby';
  }

  return `${(distanceMeters / METERS_PER_MILE).toFixed(1)} mi away`;
}

export function getOwnerInitials(name: string): string {
  const parts = name
    .split(' ')
    .map((part) => part.trim())
    .filter(Boolean)
    .slice(0, 2);

  if (!parts.length) {
    return 'P';
  }

  return parts.map((part) => part[0]!.toUpperCase()).join('');
}

export function getOwnerPresenceLabel(isOnline: boolean): string {
  return isOnline ? 'Online now' : 'Offline';
}

export function getMapsUrl(detail: ParkingSpotDetail): string {
  if (
    !Number.isFinite(detail.latitude) ||
    !Number.isFinite(detail.longitude) ||
    detail.latitude < -90 ||
    detail.latitude > 90 ||
    detail.longitude < -180 ||
    detail.longitude > 180
  ) {
    return '';
  }

  const mapsUrl = `https://www.google.com/maps/search/?api=1&query=${detail.latitude},${detail.longitude}`;

  try {
    const parsedUrl = new URL(mapsUrl);
    const query = parsedUrl.searchParams.get('query');

    if (
      parsedUrl.protocol !== GOOGLE_MAPS_PROTOCOL ||
      parsedUrl.hostname !== GOOGLE_MAPS_HOST ||
      parsedUrl.pathname !== GOOGLE_MAPS_PATH ||
      parsedUrl.searchParams.get('api') !== '1' ||
      query !== `${detail.latitude},${detail.longitude}`
    ) {
      return '';
    }
  } catch {
    return '';
  }

  return mapsUrl;
}
