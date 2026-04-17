import type { Region } from 'react-native-maps';

import { config } from '@/config/env';
import type { Coordinate } from '@/utils/geo';

export type ExploreMode = 'map' | 'list';

export const INITIAL_REGION: Region = {
  latitude: 37.7749,
  longitude: -122.4194,
  latitudeDelta: 0.012,
  longitudeDelta: 0.012,
};

export const INITIAL_COORDINATE: Coordinate = {
  latitude: INITIAL_REGION.latitude,
  longitude: INITIAL_REGION.longitude,
};

export const REFETCH_DISTANCE_METERS = 100;
export const SEARCH_RADIUS_METERS = 1200;
export const isHttpParkingMode = config.EXPO_PUBLIC_PARKING_MODE === 'http';
