import { assertApiSuccess, unwrapApiData } from '@/services/utils';
import { adminApi } from '@/store/api/admin-api';
import type { AppDispatch } from '@/store/store';
import { AppError, toAppError } from '@/utils/error';

import { ADMIN_USER_DELETE_UNAVAILABLE_MESSAGE } from './constants';
import type {
  AdminCount,
  AdminDashboardSummary,
  AdminParkingListing,
  AdminRepository,
  AdminUser,
  DeleteAdminParkingListingOptions,
  GetAdminParkingListingsParams,
  GetAdminUsersParams,
  GetAdminUsersSummaryParams,
} from './types';

export class HttpAdminRepository implements AdminRepository {
  constructor(private readonly dispatch: AppDispatch) {}

  async getParkingListings(params?: GetAdminParkingListingsParams): Promise<AdminParkingListing[]> {
    const result = await this.dispatch(
      adminApi.endpoints.getAdminParkingListings.initiate(params, { subscribe: false }),
    );

    return unwrapApiData(result, 'Admin parking listings fetch failed');
  }

  async deleteParkingListing(
    id: string,
    _options?: DeleteAdminParkingListingOptions,
  ): Promise<void> {
    const result = await this.dispatch(adminApi.endpoints.deleteAdminParkingListing.initiate(id));

    assertApiSuccess(result, 'Admin parking delete failed');
  }

  async getUsersCount(params?: GetAdminUsersSummaryParams): Promise<AdminCount> {
    const result = await this.dispatch(
      adminApi.endpoints.getAdminUsersCount.initiate(params, { subscribe: false }),
    );

    return unwrapApiData(result, 'Admin users count fetch failed');
  }

  async getUsers(params?: GetAdminUsersParams): Promise<AdminUser[]> {
    const result = await this.dispatch(
      adminApi.endpoints.getAdminUsers.initiate(params, { subscribe: false }),
    );

    return unwrapApiData(result, 'Admin users fetch failed');
  }

  async deleteUser(userId: string): Promise<void> {
    const result = await this.dispatch(adminApi.endpoints.deleteAdminUser.initiate(userId));

    if ('error' in result) {
      const error = toAppError(result.error, 'Admin user delete failed');

      if (error.status === 403) {
        throw new AppError({
          code: error.code,
          message: ADMIN_USER_DELETE_UNAVAILABLE_MESSAGE,
          originalError: error,
          status: error.status,
        });
      }

      throw error;
    }
  }

  async getParkingCount(): Promise<AdminCount> {
    const result = await this.dispatch(
      adminApi.endpoints.getAdminParkingCount.initiate(undefined, { subscribe: false }),
    );

    return unwrapApiData(result, 'Admin parking count fetch failed');
  }

  async getDashboardSummary(params?: GetAdminUsersSummaryParams): Promise<AdminDashboardSummary> {
    const [users, parkings] = await Promise.all([
      this.getUsersCount(params),
      this.getParkingCount(),
    ]);

    return { users, parkings };
  }
}
