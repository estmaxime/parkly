import { parseAdminCount } from '@/services/admin/parsers';
import type { AdminCount, GetAdminUsersSummaryParams } from '@/services/admin/types';

import { baseApi } from './base-api';

const ADMIN_USERS_COUNT_PATH = '/admin/users/count';
const ADMIN_PARKINGS_COUNT_PATH = '/admin/parkings/count';

export const adminApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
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
