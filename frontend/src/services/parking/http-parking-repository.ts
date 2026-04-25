import { parkingApi } from '@/store/api/parking-api';
import type { AppDispatch } from '@/store/store';

import type {
  ExploreParkingItem,
  ParkingRepository,
  ParkingReview,
  ParkingSpotDetail,
  SearchParkingSpotsParams,
} from './types';
import { filterParkingSpotsByDistance } from './utils';

function extractMessage(error: unknown, fallback: string): string {
  if (error && typeof error === 'object' && 'data' in error) {
    const data = (error as { data: unknown }).data;
    if (data && typeof data === 'object' && 'message' in data) {
      return String((data as { message: unknown }).message) || fallback;
    }
  }
  return fallback;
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

export class HttpParkingRepository implements ParkingRepository {
  constructor(private readonly dispatch: AppDispatch) {}

  async searchParkingSpots(params?: SearchParkingSpotsParams): Promise<ExploreParkingItem[]> {
    const result = await this.dispatch(parkingApi.endpoints.searchParkingSpots.initiate(params));

    if ('error' in result) {
      throw new Error(extractMessage(result.error, 'Parking fetch failed'));
    }

    return filterIfCenterProvided(result.data, params);
  }

  async getParkingSpotDetail(parkingId: string): Promise<ParkingSpotDetail> {
    const result = await this.dispatch(
      parkingApi.endpoints.getParkingSpotDetail.initiate(parkingId),
    );

    if ('error' in result) {
      throw new Error(extractMessage(result.error, 'Parking detail fetch failed'));
    }

    return result.data;
  }

  async getParkingReviews(parkingId: string): Promise<ParkingReview[]> {
    const result = await this.dispatch(parkingApi.endpoints.getParkingReviews.initiate(parkingId));

    if ('error' in result) {
      throw new Error(extractMessage(result.error, 'Parking reviews fetch failed'));
    }

    return result.data;
  }
}
