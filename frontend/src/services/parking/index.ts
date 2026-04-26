import { config } from '@/config/env';
import { reportError } from '@/services/firebase/utils';
import { trackParkingSearch, trackParkingSearchFailed } from '@/services/parking/analytics';

import { HttpParkingRepository } from './http-parking-repository';
import { MockParkingRepository } from './mock-parking-repository';
import type {
  ExploreParkingItem,
  OwnerParkingSpot,
  ParkingRepository,
  SearchParkingSpotsParams,
} from './types';

export type {
  ExploreParkingItem,
  GetParkingSpotsParams,
  OwnerParkingSpot,
  ParkingRepository,
  SearchParkingSpotsParams,
} from './types';

let _repository: ParkingRepository | null = null;

export function getParkingRepository(): ParkingRepository {
  if (_repository) {
    return _repository;
  }

  if (config.EXPO_PUBLIC_API_MODE === 'http') {
    // Lazy require breaks the store → services → store circular module reference.
    // By the time any feature calls getParkingRepository(), the store is already initialised.
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    const { store } = require('@/store/store') as typeof import('@/store/store');
    _repository = new HttpParkingRepository(store.dispatch);
    return _repository;
  }

  _repository = new MockParkingRepository();
  return _repository;
}

export async function searchParkingSpots(
  params?: SearchParkingSpotsParams,
): Promise<ExploreParkingItem[]> {
  try {
    const spots = await getParkingRepository().searchParkingSpots(params);
    trackParkingSearch(params, spots.length);
    return spots;
  } catch (error) {
    trackParkingSearchFailed(params);
    reportError(error, 'parking/searchParkingSpots');
    throw error;
  }
}

export const getParkingSpots = searchParkingSpots;

export async function listOwnerParkingSpots(ownerId: string): Promise<OwnerParkingSpot[]> {
  try {
    return await getParkingRepository().listOwnerParkingSpots(ownerId);
  } catch (error) {
    reportError(error, 'parking/listOwnerParkingSpots');
    throw error;
  }
}

/** For testing — allows injecting a fresh repository instance. */
export function _resetParkingRepository(): void {
  _repository = null;
}
