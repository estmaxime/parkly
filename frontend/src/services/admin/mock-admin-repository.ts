import { MOCK_ADMIN_PARKING_COUNT, MOCK_ADMIN_USERS_COUNT, MOCK_DELAY_MS } from './constants';
import type {
  AdminCount,
  AdminDashboardSummary,
  AdminRepository,
  GetAdminUsersSummaryParams,
} from './types';

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

export class MockAdminRepository implements AdminRepository {
  async getUsersCount(_params?: GetAdminUsersSummaryParams): Promise<AdminCount> {
    await delay(MOCK_DELAY_MS);
    return MOCK_ADMIN_USERS_COUNT;
  }

  async getParkingCount(): Promise<AdminCount> {
    await delay(MOCK_DELAY_MS);
    return MOCK_ADMIN_PARKING_COUNT;
  }

  async getDashboardSummary(params?: GetAdminUsersSummaryParams): Promise<AdminDashboardSummary> {
    const [users, parkings] = await Promise.all([
      this.getUsersCount(params),
      this.getParkingCount(),
    ]);

    return { users, parkings };
  }
}
