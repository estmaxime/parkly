import { adminApi } from '@/store/api/admin-api';
import type { AppDispatch } from '@/store/store';

import type {
  AdminCount,
  AdminDashboardSummary,
  AdminRepository,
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

function extractData(
  result: { data?: AdminCount; error?: never } | { data?: AdminCount; error: unknown },
  fallback: string,
): AdminCount {
  if ('error' in result) {
    throw new Error(extractMessage(result.error, fallback));
  }

  if (!result.data) {
    throw new Error(fallback);
  }

  return result.data;
}

export class HttpAdminRepository implements AdminRepository {
  constructor(private readonly dispatch: AppDispatch) {}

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
