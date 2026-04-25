import { adminApi } from '@/store/api/admin-api';
import type { AppDispatch } from '@/store/store';

import type {
  AdminCount,
  AdminDashboardSummary,
  AdminParkingListing,
  AdminRepository,
  AdminUser,
  DeleteAdminParkingListingOptions,
  GetAdminUsersParams,
  GetAdminUsersSummaryParams,
} from './types';

function extractMessage(error: unknown, fallback: string): string {
  if (error && typeof error === 'object' && 'data' in error) {
    const data = (error as { data: unknown }).data;
    if (data && typeof data === 'object' && 'message' in data) {
      return String((data as { message: unknown }).message) || fallback;
    }
  }

  return fallback;
}

function extractData<T>(
  result: { data?: T; error?: never } | { data?: T; error: unknown },
  fallback: string,
): T {
  if ('error' in result) {
    throw new Error(extractMessage(result.error, fallback));
  }

  if (result.data == null) {
    throw new Error(fallback);
  }

  return result.data;
}

function extractVoid(
  result: { data?: void; error?: never } | { data?: void; error: unknown },
  fallback: string,
): void {
  if ('error' in result) {
    throw new Error(extractMessage(result.error, fallback));
  }
}

export class HttpAdminRepository implements AdminRepository {
  constructor(private readonly dispatch: AppDispatch) {}

  async getParkingListings(): Promise<AdminParkingListing[]> {
    const result = await this.dispatch(
      adminApi.endpoints.getAdminParkingListings.initiate(undefined, { subscribe: false }),
    );

    return extractData(result, 'Admin parking listings fetch failed');
  }

  async deleteParkingListing(
    id: string,
    _options?: DeleteAdminParkingListingOptions,
  ): Promise<void> {
    const result = await this.dispatch(adminApi.endpoints.deleteAdminParkingListing.initiate(id));

    extractVoid(result, 'Admin parking delete failed');
  }

  async getUsersCount(params?: GetAdminUsersSummaryParams): Promise<AdminCount> {
    const result = await this.dispatch(
      adminApi.endpoints.getAdminUsersCount.initiate(params, { subscribe: false }),
    );

    return extractData(result, 'Admin users count fetch failed');
  }

  async getUsers(params?: GetAdminUsersParams): Promise<AdminUser[]> {
    const result = await this.dispatch(
      adminApi.endpoints.getAdminUsers.initiate(params, { subscribe: false }),
    );

    return extractData(result, 'Admin users fetch failed');
  }

  async deleteUser(userId: string): Promise<void> {
    const result = await this.dispatch(adminApi.endpoints.deleteAdminUser.initiate(userId));

    extractVoid(result, 'Admin user delete failed');
  }

  async getParkingCount(): Promise<AdminCount> {
    const result = await this.dispatch(
      adminApi.endpoints.getAdminParkingCount.initiate(undefined, { subscribe: false }),
    );

    return extractData(result, 'Admin parking count fetch failed');
  }

  async getDashboardSummary(params?: GetAdminUsersSummaryParams): Promise<AdminDashboardSummary> {
    const [users, parkings] = await Promise.all([
      this.getUsersCount(params),
      this.getParkingCount(),
    ]);

    return { users, parkings };
  }
}
