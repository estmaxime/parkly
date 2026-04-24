import type { AuthUserRole } from '@/services/auth/types';

export type AdminCount = number;

export interface AdminUser {
  avatarUrl: string | null;
  email: string;
  firstname: string;
  id: string;
  lastname: string;
  role: AuthUserRole;
}

export interface GetAdminUsersSummaryParams {
  role?: AuthUserRole;
  search?: string;
}

export interface GetAdminUsersParams extends GetAdminUsersSummaryParams {
  limit?: number;
  offset?: number;
}

export interface AdminDashboardSummary {
  parkings: AdminCount;
  users: AdminCount;
}

export interface AdminRepository {
  deleteUser(userId: string): Promise<void>;
  getDashboardSummary(params?: GetAdminUsersSummaryParams): Promise<AdminDashboardSummary>;
  getParkingCount(): Promise<AdminCount>;
  getUsers(params?: GetAdminUsersParams): Promise<AdminUser[]>;
  getUsersCount(params?: GetAdminUsersSummaryParams): Promise<AdminCount>;
}
