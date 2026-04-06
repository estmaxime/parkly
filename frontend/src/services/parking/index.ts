import { config } from '@/config/env';

import { HttpParkingRepository } from './http-parking-repository';
import { MockParkingRepository } from './mock-parking-repository';
import type { ExploreParkingItem, ParkingRepository, SearchParkingSpotsParams } from './types';

export type {
  ExploreParkingItem,
  GetParkingSpotsParams,
  ParkingRepository,
  SearchParkingSpotsParams,
} from './types';

let _repository: ParkingRepository | null = null;

export function getParkingRepository(): ParkingRepository {
  if (!_repository) {
    if (config.EXPO_PUBLIC_PARKING_MODE === 'http') {
      // Lazy require breaks the store → services → store circular module reference.
      // By the time any feature calls getParkingRepository(), the store is already initialised.
      // eslint-disable-next-line @typescript-eslint/no-require-imports
      const { store } = require('@/store/store') as typeof import('@/store/store');
      _repository = new HttpParkingRepository(store.dispatch);
    } else {
      _repository = new MockParkingRepository();
    }
  }

  return _repository;
}

export async function searchParkingSpots(
  params?: SearchParkingSpotsParams,
): Promise<ExploreParkingItem[]> {
  return getParkingRepository().searchParkingSpots(params);
}

export const getParkingSpots = searchParkingSpots;

/** For testing — allows injecting a fresh repository instance. */
export function _resetParkingRepository(): void {
  _repository = null;
}
