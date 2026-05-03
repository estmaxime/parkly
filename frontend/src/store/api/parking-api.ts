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
    // Search is a mutation because it fires on user action with varying params.
    searchParkingSpots: build.mutation<ExploreParkingItem[], SearchParkingSpotsParams | void>({
      query: (params) => ({
        url: PARKINGS_PATH,
        method: 'GET',
        params: buildParkingSearchRequestParams(params),
      }),
      transformResponse: (payload: unknown) => parseParkingItems(payload),
    }),

    // Parking detail is a query so results are cached by parkingId.
    // Call with { subscribe: false } for one-shot imperative fetches.
    getParkingSpotDetail: build.query<ParkingSpotDetail, string>({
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

    // Reviews are a query so they cache by parkingId.
    getParkingReviews: build.query<ParkingReview[], string>({
      query: (parkingId) => ({
        url: `${REVIEWS_PATH}/parking/${parkingId}`,
        method: 'GET',
      }),
      transformResponse: (payload: unknown, _meta, parkingId) =>
        parseParkingReviews(payload, parkingId),
    }),

    // Owner parking list is a query keyed by ownerId (from JWT; param is cache key only).
    listOwnerParkingSpots: build.query<OwnerParkingSpot[], string>({
      query: (_ownerId) => ({
        url: OWNER_PARKINGS_PATH,
        method: 'GET',
      }),
      transformResponse: (payload: unknown) => parseParkingItems(payload),
    }),
  }),
});
