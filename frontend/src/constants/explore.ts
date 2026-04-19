import type { Region } from 'react-native-maps';

import { config } from '@/config/env';
import type { Coordinate } from '@/utils/geo';

export type ExploreMode = 'map' | 'list';

export const DEFAULT_EXPLORE_REGION_DELTA = 0.012;
export const TABLET_EXPLORE_REGION_DELTA = 0.02;
export const DEFAULT_SEARCH_RADIUS_METERS = 1200;
export const TABLET_SEARCH_RADIUS_METERS = 2000;

export const INITIAL_REGION: Region = {
  latitude: 37.7749,
  longitude: -122.4194,
  latitudeDelta: DEFAULT_EXPLORE_REGION_DELTA,
  longitudeDelta: DEFAULT_EXPLORE_REGION_DELTA,
};

export const INITIAL_COORDINATE: Coordinate = {
  latitude: INITIAL_REGION.latitude,
  longitude: INITIAL_REGION.longitude,
};

export const REFETCH_DISTANCE_METERS = 100;
export function getExploreRegionDelta(isTablet: boolean): number {
  return isTablet ? TABLET_EXPLORE_REGION_DELTA : DEFAULT_EXPLORE_REGION_DELTA;
}

export function getExploreSearchRadiusMeters(isTablet: boolean): number {
  return isTablet ? TABLET_SEARCH_RADIUS_METERS : DEFAULT_SEARCH_RADIUS_METERS;
}

export const isHttpParkingMode = config.EXPO_PUBLIC_API_MODE === 'http';
