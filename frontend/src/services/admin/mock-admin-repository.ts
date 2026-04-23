import { MOCK_EXPLORE_ITEMS } from '@/services/parking/constants';

import { MOCK_ADMIN_PARKING_COUNT, MOCK_ADMIN_USERS_COUNT, MOCK_DELAY_MS } from './constants';
import type {
  AdminCount,
  AdminDashboardSummary,
  AdminParkingListing,
  AdminRepository,
  DeleteAdminParkingListingOptions,
  GetAdminUsersSummaryParams,
} from './types';

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

export class MockAdminRepository implements AdminRepository {
  private parkingListings: AdminParkingListing[] = [...MOCK_EXPLORE_ITEMS];

  async getParkingListings(): Promise<AdminParkingListing[]> {
    await delay(MOCK_DELAY_MS);
    return this.parkingListings;
  }

  async deleteParkingListing(
    id: string,
    _options?: DeleteAdminParkingListingOptions,
  ): Promise<void> {
    await delay(MOCK_DELAY_MS);
    this.parkingListings = this.parkingListings.filter((listing) => listing.id !== id);
  }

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
