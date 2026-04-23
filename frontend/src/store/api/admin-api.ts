import { parseAdminCount } from '@/services/admin/parsers';
import type {
  AdminCount,
  AdminParkingListing,
  GetAdminUsersSummaryParams,
} from '@/services/admin/types';
import { PARKINGS_PATH } from '@/services/parking/constants';
import { parseParkingItems } from '@/services/parking/parsers';

import { baseApi } from './base-api';

const ADMIN_USERS_COUNT_PATH = '/admin/users/count';
const ADMIN_PARKINGS_COUNT_PATH = '/admin/parkings/count';
const ADMIN_PARKING_DELETE_PATH = '/admin/parkings';

export const adminApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    deleteAdminParkingListing: build.mutation<void, string>({
      query: (id) => ({
        url: `${ADMIN_PARKING_DELETE_PATH}/${encodeURIComponent(id)}`,
        method: 'DELETE',
      }),
    }),
    getAdminParkingListings: build.query<AdminParkingListing[], void>({
      query: () => ({
        url: PARKINGS_PATH,
        method: 'GET',
      }),
      transformResponse: (payload: unknown) => parseParkingItems(payload),
    }),
    getAdminUsersCount: build.query<AdminCount, GetAdminUsersSummaryParams | void>({
      query: (params) => ({
        url: ADMIN_USERS_COUNT_PATH,
        method: 'GET',
        params: {
          ...(params?.role ? { role: params.role } : {}),
          ...(params?.search ? { search: params.search } : {}),
        },
      }),
      transformResponse: (payload: unknown) =>
        parseAdminCount(payload, {
          collectionKeys: ['users'],
          totalKeys: ['totalUsers', 'total_users', 'userCount', 'user_count'],
        }),
    }),
    getAdminParkingCount: build.query<AdminCount, void>({
      query: () => ({
        url: ADMIN_PARKINGS_COUNT_PATH,
        method: 'GET',
      }),
      transformResponse: (payload: unknown) =>
        parseAdminCount(payload, {
          collectionKeys: ['parkings'],
          totalKeys: [
            'totalParkings',
            'total_parkings',
            'totalSpots',
            'total_spots',
            'parkingCount',
            'parking_count',
          ],
        }),
    }),
  }),
});
