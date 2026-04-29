import {
  DEFAULT_SEARCH_RADIUS_METERS,
  OWNER_PARKINGS_PATH,
  PARKINGS_PATH,
  REVIEWS_PATH,
} from '@/services/parking/constants';
import {
  parseParkingItems,
  parseParkingReviews,
  parseParkingSpotDetail,
} from '@/services/parking/parsers';
import type {
  ExploreParkingItem,
  OwnerParkingSpot,
  ParkingReview,
  ParkingSpotDetail,
  SearchParkingSpotsParams,
} from '@/services/parking/types';

import { baseApi } from './base-api';

export function buildParkingSearchRequestParams(
  params?: SearchParkingSpotsParams | void,
): Record<string, string> | undefined {
  if (params?.latitude == null || params.longitude == null) {
    return undefined;
  }

  return {
    latitude: String(params.latitude),
    longitude: String(params.longitude),
    radius_m: String(params.radiusMeters ?? DEFAULT_SEARCH_RADIUS_METERS),
  };
}

export const parkingApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    searchParkingSpots: build.mutation<ExploreParkingItem[], SearchParkingSpotsParams | void>({
      query: (params) => {
        return {
          url: PARKINGS_PATH,
          method: 'GET',
          params: buildParkingSearchRequestParams(params),
        };
      },
      transformResponse: (payload: unknown) => parseParkingItems(payload),
    }),
    getParkingSpotDetail: build.mutation<ParkingSpotDetail, string>({
      query: (parkingId) => ({
        url: `${PARKINGS_PATH}/${parkingId}`,
        method: 'GET',
      }),
      transformResponse: (payload: unknown) => {
        const parsed = parseParkingSpotDetail(payload);
        if (!parsed) {
          throw new Error('Parking detail endpoint returned an invalid record');
        }
        return parsed;
      },
    }),
    getParkingReviews: build.mutation<ParkingReview[], string>({
      query: (parkingId) => ({
        url: `${REVIEWS_PATH}/parking/${parkingId}`,
        method: 'GET',
      }),
      transformResponse: (payload: unknown, _meta, parkingId) =>
        parseParkingReviews(payload, parkingId),
    }),
    listOwnerParkingSpots: build.mutation<OwnerParkingSpot[], string>({
      query: (_ownerId) => ({
        url: OWNER_PARKINGS_PATH,
        method: 'GET',
      }),
      transformResponse: (payload: unknown) => parseParkingItems(payload),
    }),
  }),
});
