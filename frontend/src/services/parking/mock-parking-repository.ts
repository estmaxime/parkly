import {
  MOCK_DELAY_MS,
  MOCK_EXPLORE_ITEMS,
  MOCK_OWNER_PARKING_ITEMS,
  MOCK_PARKING_DETAILS,
  MOCK_PARKING_REVIEWS,
} from './constants';
import type {
  ExploreParkingItem,
  ListOwnerParkingSpotsParams,
  OwnerParkingSpot,
  ParkingRepository,
  ParkingReview,
  ParkingSpotDetail,
  SearchParkingSpotsParams,
} from './types';
import { filterParkingSpotsByDistance } from './utils';

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

function hasSearchCenter(
  params: SearchParkingSpotsParams | undefined,
): params is SearchParkingSpotsParams & { latitude: number; longitude: number } {
  return params?.latitude != null && params.longitude != null;
}

function filterIfCenterProvided(
  spots: ExploreParkingItem[],
  params?: SearchParkingSpotsParams,
): ExploreParkingItem[] {
  if (!hasSearchCenter(params)) {
    return spots;
  }

  return filterParkingSpotsByDistance(
    spots,
    params.latitude,
    params.longitude,
    params.radiusMeters,
  );
}

function applyPagination<T>(items: T[], params?: ListOwnerParkingSpotsParams): T[] {
  const offset = params?.offset ?? 0;
  const limit = params?.limit ?? items.length;

  return items.slice(offset, offset + limit);
}

export class MockParkingRepository implements ParkingRepository {
  async searchParkingSpots(params?: SearchParkingSpotsParams): Promise<ExploreParkingItem[]> {
    await delay(MOCK_DELAY_MS);
    return applyPagination(filterIfCenterProvided(MOCK_EXPLORE_ITEMS, params), params);
  }

  async getParkingSpotDetail(parkingId: string): Promise<ParkingSpotDetail> {
    await delay(MOCK_DELAY_MS);

    const detail = MOCK_PARKING_DETAILS.find((item) => item.id === parkingId);
    if (!detail) {
      throw new Error('Parking spot not found');
    }

    return detail;
  }

  async getParkingReviews(parkingId: string): Promise<ParkingReview[]> {
    await delay(MOCK_DELAY_MS);

    return MOCK_PARKING_REVIEWS.filter((review) => review.parkingId === parkingId);
  }

  async listOwnerParkingSpots(
    _ownerId: string,
    params?: ListOwnerParkingSpotsParams,
  ): Promise<OwnerParkingSpot[]> {
    await delay(MOCK_DELAY_MS);
    return applyPagination(MOCK_OWNER_PARKING_ITEMS, params);
  }
}
