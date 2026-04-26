import {
  DEFAULT_SEARCH_RADIUS_METERS,
  OWNER_PARKINGS_PATH,
  PARKINGS_PATH,
} from '@/services/parking/constants';
import { parseParkingItems } from '@/services/parking/parsers';
import type {
  ExploreParkingItem,
  OwnerParkingSpot,
  SearchParkingSpotsParams,
} from '@/services/parking/types';

import { baseApi } from './base-api';

export const parkingApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    searchParkingSpots: build.mutation<ExploreParkingItem[], SearchParkingSpotsParams | void>({
      query: (params) => {
        if (params?.latitude != null && params.longitude != null) {
          return {
            url: PARKINGS_PATH,
            method: 'GET',
            params: {
              lat: String(params.latitude),
              lng: String(params.longitude),
              radius_m: String(params.radiusMeters ?? DEFAULT_SEARCH_RADIUS_METERS),
            },
          };
        }

        return {
          url: PARKINGS_PATH,
          method: 'GET',
        };
      },
      transformResponse: (payload: unknown) => {
        const parsed = parseParkingItems(payload);
        if (!parsed.length) {
          throw new Error('Parking endpoint returned no valid records');
        }
        return parsed;
      },
    }),
    listOwnerParkingSpots: build.mutation<OwnerParkingSpot[], string>({
      query: (ownerId) => ({
        url: OWNER_PARKINGS_PATH,
        method: 'GET',
        params: {
          owner_id: ownerId,
        },
      }),
      transformResponse: (payload: unknown) => parseParkingItems(payload),
    }),
  }),
});
