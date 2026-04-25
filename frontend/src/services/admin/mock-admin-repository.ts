import {
  MOCK_ADMIN_PARKING_COUNT,
  MOCK_ADMIN_USERS,
  MOCK_ADMIN_USERS_COUNT,
  MOCK_DELAY_MS,
} from './constants';
import type {
  AdminCount,
  AdminDashboardSummary,
  AdminRepository,
  AdminUser,
  GetAdminUsersParams,
  GetAdminUsersSummaryParams,
} from './types';

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

export class MockAdminRepository implements AdminRepository {
  private users = [...MOCK_ADMIN_USERS];

  async getUsersCount(_params?: GetAdminUsersSummaryParams): Promise<AdminCount> {
    await delay(MOCK_DELAY_MS);
    return MOCK_ADMIN_USERS_COUNT;
  }

  async getUsers(params?: GetAdminUsersParams): Promise<AdminUser[]> {
    await delay(MOCK_DELAY_MS);

    const search = params?.search?.trim().toLowerCase();
    const filtered = this.users.filter((user) => {
      const roleMatches = params?.role ? user.role === params.role : true;
      const searchMatches = search
        ? `${user.firstname} ${user.lastname} ${user.email}`.toLowerCase().includes(search)
        : true;

      return roleMatches && searchMatches;
    });
    const offset = params?.offset ?? 0;
    const limit = params?.limit ?? filtered.length;

    return filtered.slice(offset, offset + limit);
  }

  async deleteUser(userId: string): Promise<void> {
    await delay(MOCK_DELAY_MS);

    const nextUsers = this.users.filter((user) => user.id !== userId);
    if (nextUsers.length === this.users.length) {
      throw new Error('User not found');
    }

    this.users = nextUsers;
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
