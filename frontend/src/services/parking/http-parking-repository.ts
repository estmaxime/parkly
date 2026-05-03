import { extractRtkQueryErrorMessage } from '@/services/shared/http';
import { unwrapApiData } from '@/services/utils';
import { parkingApi } from '@/store/api/parking-api';
import type { AppDispatch } from '@/store/store';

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

const PARKING_FETCH_ERROR_MESSAGE = 'Unable to load parking spots right now. Please try again.';

function getParkingFetchErrorMessage(error: unknown): string {
  const message = extractRtkQueryErrorMessage(error, PARKING_FETCH_ERROR_MESSAGE).trim();

  if (!message || message.toLowerCase() === 'not found') {
    return PARKING_FETCH_ERROR_MESSAGE;
  }

  return message;
}

export class HttpParkingRepository implements ParkingRepository {
  constructor(private readonly dispatch: AppDispatch) {}

  async searchParkingSpots(params?: SearchParkingSpotsParams): Promise<ExploreParkingItem[]> {
    const result = await this.dispatch(parkingApi.endpoints.searchParkingSpots.initiate(params));

    if ('error' in result) {
      throw new Error(getParkingFetchErrorMessage(result.error));
    }

    return filterIfCenterProvided(result.data, params);
  }

  async getParkingSpotDetail(parkingId: string): Promise<ParkingSpotDetail> {
    const result = await this.dispatch(
      parkingApi.endpoints.getParkingSpotDetail.initiate(parkingId),
    );

    return unwrapApiData(result, 'Parking detail fetch failed');
  }

  async getParkingReviews(parkingId: string): Promise<ParkingReview[]> {
    const result = await this.dispatch(parkingApi.endpoints.getParkingReviews.initiate(parkingId));
    return unwrapApiData(result, 'Parking reviews fetch failed');
  }

  async listOwnerParkingSpots(
    ownerId: string,
    params?: ListOwnerParkingSpotsParams,
  ): Promise<OwnerParkingSpot[]> {
    const result = await this.dispatch(
      parkingApi.endpoints.listOwnerParkingSpots.initiate({ ownerId, params }),
    );
    return unwrapApiData(result, 'Owner parking fetch failed');
  }
}
