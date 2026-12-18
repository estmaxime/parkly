import type { ExploreParkingItem } from '@/services/parking/types';
import type { Coordinate } from '@/utils/geo';
import { distanceMeters as calculateDistanceMeters } from '@/utils/geo';

import type { CarPlayParkingPayload } from './types';

const METERS_PER_MILE = 1609.344;

const PRICING_LABELS: Record<string, string> = {
  per_hour: '/hr',
  per_day: '/day',
  per_month: '/mo',
};

export function formatDistance(distanceMeters: number): string {
  if (!Number.isFinite(distanceMeters) || distanceMeters < 0) {
    return '';
  }

  const distanceMiles = distanceMeters / METERS_PER_MILE;
  if (distanceMiles < 0.1) {
    return '<0.1 mi';
  }

  return `${distanceMiles.toFixed(1)} mi`;
}

export function formatPrice(priceFrom: number, pricingMode: string): string {
  if (!Number.isFinite(priceFrom) || priceFrom <= 0) {
    return '';
  }

  const suffix = PRICING_LABELS[pricingMode] ?? '';
  return `from $${priceFrom.toFixed(priceFrom % 1 === 0 ? 0 : 2)}${suffix}`;
}

function isValidCoordinate(coordinate: Coordinate): boolean {
  return (
    Number.isFinite(coordinate.latitude) &&
    coordinate.latitude >= -90 &&
    coordinate.latitude <= 90 &&
    Number.isFinite(coordinate.longitude) &&
    coordinate.longitude >= -180 &&
    coordinate.longitude <= 180
  );
}

function resolveDistanceMeters(
  spot: ExploreParkingItem,
  userCoordinate?: Coordinate,
): number | null {
  if (userCoordinate && isValidCoordinate(userCoordinate) && isValidCoordinate(spot)) {
    return calculateDistanceMeters(userCoordinate, {
      latitude: spot.latitude,
      longitude: spot.longitude,
    });
  }

  return Number.isFinite(spot.distanceMeters) && spot.distanceMeters > 0
    ? spot.distanceMeters
    : null;
}

/**
 * Convert an explore-screen parking item into the minimal payload CarPlay
 * shows. Long descriptions and photos are intentionally dropped — CarPlay
 * templates only render short, glanceable text.
 */
export function toCarPlayPayload(
  spot: ExploreParkingItem,
  userCoordinate?: Coordinate,
): CarPlayParkingPayload {
  const distanceMeters = resolveDistanceMeters(spot, userCoordinate);
  const distance = distanceMeters == null ? '' : formatDistance(distanceMeters);
  const price = formatPrice(spot.priceFrom, spot.pricingMode);

  return {
    id: spot.id,
    title: spot.title,
    addressShort: spot.addressShort,
    latitude: spot.latitude,
    longitude: spot.longitude,
    formattedDistance: distance || undefined,
    priceLabel: price || undefined,
    availabilityLabel: undefined,
  };
}

const CARPLAY_RESULT_LIMIT = 12;

/**
 * CarPlay's POI/list templates have hard caps on how many items they will
 * actually render before cutting off. We sort by distance and trim to a
 * driver-friendly count.
 */
export function buildCarPlayPayloads(
  spots: ExploreParkingItem[],
  userCoordinate?: Coordinate,
): CarPlayParkingPayload[] {
  return [...spots]
    .sort((a, b) => {
      const aDistance = resolveDistanceMeters(a, userCoordinate) ?? Number.POSITIVE_INFINITY;
      const bDistance = resolveDistanceMeters(b, userCoordinate) ?? Number.POSITIVE_INFINITY;

      return aDistance - bDistance;
    })
    .slice(0, CARPLAY_RESULT_LIMIT)
    .map((spot) => toCarPlayPayload(spot, userCoordinate));
}
