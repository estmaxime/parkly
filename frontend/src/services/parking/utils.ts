import { distanceMeters } from '@/utils/geo';

import { DEFAULT_SEARCH_RADIUS_METERS, DISTANCE_FALLBACK_LIMIT } from './constants';
import type { ExploreParkingItem } from './types';

export function filterParkingSpotsByDistance(
  spots: ExploreParkingItem[],
  latitude: number,
  longitude: number,
  radiusMeters = DEFAULT_SEARCH_RADIUS_METERS,
): ExploreParkingItem[] {
  const center = { latitude, longitude };

  const withDistance = spots
    .map((spot) => {
      const distance = distanceMeters(center, {
        latitude: spot.latitude,
        longitude: spot.longitude,
      });

      return {
        spot: {
          ...spot,
          distanceMeters: distance,
        },
        distance,
      };
    })
    .sort((a, b) => a.distance - b.distance);

  const nearby = withDistance
    .filter((entry) => entry.distance <= radiusMeters)
    .map((entry) => entry.spot);

  if (nearby.length > 0) {
    return nearby;
  }

  return withDistance.slice(0, DISTANCE_FALLBACK_LIMIT).map((entry) => entry.spot);
}
