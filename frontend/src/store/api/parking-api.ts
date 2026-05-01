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
  ListOwnerParkingSpotsParams,
  OwnerParkingSpot,
  ParkingReview,
  ParkingSpotDetail,
  SearchParkingSpotsParams,
} from '@/services/parking/types';

import { baseApi } from './base-api';

type ListOwnerParkingSpotsRequest = {
  ownerId: string;
  params?: ListOwnerParkingSpotsParams;
};

export const parkingApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    searchParkingSpots: build.mutation<ExploreParkingItem[], SearchParkingSpotsParams | void>({
      query: (params) => {
        const paginationParams = {
          ...(params?.limit != null ? { limit: String(params.limit) } : {}),
          ...(params?.offset != null ? { offset: String(params.offset) } : {}),
        };

        if (params?.latitude != null && params.longitude != null) {
          return {
            url: PARKINGS_PATH,
            method: 'GET',
            params: {
              latitude: String(params.latitude),
              longitude: String(params.longitude),
              lat: String(params.latitude),
              lng: String(params.longitude),
              radius_m: String(params.radiusMeters ?? DEFAULT_SEARCH_RADIUS_METERS),
              ...paginationParams,
            },
          };
        }

        return {
          url: PARKINGS_PATH,
          method: 'GET',
          params: paginationParams,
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
    listOwnerParkingSpots: build.mutation<OwnerParkingSpot[], ListOwnerParkingSpotsRequest>({
      query: ({ ownerId, params }) => ({
        url: OWNER_PARKINGS_PATH,
        method: 'GET',
        params: {
          owner_id: ownerId,
          ...(params?.limit != null ? { limit: String(params.limit) } : {}),
          ...(params?.offset != null ? { offset: String(params.offset) } : {}),
        },
      }),
      transformResponse: (payload: unknown) => parseParkingItems(payload),
    }),
  }),
});
