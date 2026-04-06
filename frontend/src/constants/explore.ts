import type { Region } from 'react-native-maps';

import type { Coordinate } from '@/utils/geo';

export const INITIAL_REGION: Region = {
  latitude: 37.7749,
  longitude: -122.4194,
  latitudeDelta: 0.012,
  longitudeDelta: 0.012,
};

export const USER_COORDINATE: Coordinate = {
  latitude: 37.7736,
  longitude: -122.4184,
};

export const REFETCH_DISTANCE_METERS = 100;
export const SEARCH_RADIUS_METERS = 1200;
