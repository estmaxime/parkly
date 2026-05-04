import { parseAdminCount, parseAdminUsers } from '@/services/admin/parsers';
import type {
  AdminCount,
  AdminParkingListing,
  AdminUser,
  DeleteAdminUserOptions,
  GetAdminParkingListingsParams,
  GetAdminUsersParams,
  GetAdminUsersSummaryParams,
} from '@/services/admin/types';
import { PARKINGS_PATH } from '@/services/parking/constants';
import { parseParkingItems } from '@/services/parking/parsers';

import { baseApi } from './base-api';

const ADMIN_USERS_PATH = '/admin/users';
const ADMIN_USERS_COUNT_PATH = '/admin/users/count';
const ADMIN_PARKINGS_COUNT_PATH = '/admin/parkings/count';
const ADMIN_PARKING_DELETE_PATH = '/admin/parkings';
const ADMIN_PARKING_LIST_CENTER = {
  latitude: '0',
  longitude: '0',
} as const;

export const adminApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    deleteAdminParkingListing: build.mutation<void, string>({
      query: (id) => ({
        url: `${ADMIN_PARKING_DELETE_PATH}/${encodeURIComponent(id)}`,
        method: 'DELETE',
      }),
    }),
    getAdminParkingListings: build.query<
      AdminParkingListing[],
      GetAdminParkingListingsParams | void
    >({
      query: (params) => ({
        url: PARKINGS_PATH,
        method: 'GET',
        params: {
          latitude: ADMIN_PARKING_LIST_CENTER.latitude,
          longitude: ADMIN_PARKING_LIST_CENTER.longitude,
          ...(params?.limit != null ? { limit: params.limit } : {}),
          ...(params?.offset != null ? { offset: params.offset } : {}),
        },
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
    getAdminUsers: build.query<AdminUser[], GetAdminUsersParams | void>({
      query: (params) => ({
        url: ADMIN_USERS_PATH,
        method: 'GET',
        params: {
          limit: params?.limit ?? 50,
          ...(params?.offset != null ? { offset: params.offset } : {}),
          ...(params?.role ? { role: params.role } : {}),
          ...(params?.search ? { search: params.search } : {}),
        },
      }),
      transformResponse: parseAdminUsers,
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
    deleteAdminUser: build.mutation<void, { userId: string } & DeleteAdminUserOptions>({
      query: ({ userId, deleteListingsWithBookings }) => ({
        url: `${ADMIN_USERS_PATH}/${encodeURIComponent(userId)}`,
        method: 'DELETE',
        params: {
          delete_listings_with_bookings: deleteListingsWithBookings ?? false,
        },
      }),
      transformResponse: () => undefined,
    }),
  }),
});
