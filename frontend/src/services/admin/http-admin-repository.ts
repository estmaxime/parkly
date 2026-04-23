import { adminApi } from '@/store/api/admin-api';
import type { AppDispatch } from '@/store/store';

import type {
  AdminCount,
  AdminDashboardSummary,
  AdminParkingListing,
  AdminRepository,
  DeleteAdminParkingListingOptions,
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

function assertSuccess(result: { error?: never } | { error: unknown }, fallback: string): void {
  if ('error' in result) {
    throw new Error(extractMessage(result.error, fallback));
  }
}

function extractData<T>(
  result: { data?: T; error?: never } | { data?: T; error: unknown },
  fallback: string,
): T {
  assertSuccess(result, fallback);

  if (result.data == null) {
    throw new Error(fallback);
  }

  return result.data;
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

    assertSuccess(result, 'Admin parking delete failed');
  }

  async getUsersCount(params?: GetAdminUsersSummaryParams): Promise<AdminCount> {
    const result = await this.dispatch(
      adminApi.endpoints.getAdminUsersCount.initiate(params, { subscribe: false }),
    );

    return extractData(result, 'Admin users count fetch failed');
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
