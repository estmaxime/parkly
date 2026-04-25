import type { AuthUserRole } from '@/services/auth/types';

export type AdminCount = number;

export interface GetAdminUsersSummaryParams {
  role?: AuthUserRole;
  search?: string;
}

export interface AdminDashboardSummary {
  parkings: AdminCount;
  users: AdminCount;
}

export interface AdminRepository {
  getDashboardSummary(params?: GetAdminUsersSummaryParams): Promise<AdminDashboardSummary>;
  getParkingCount(): Promise<AdminCount>;
  getUsersCount(params?: GetAdminUsersSummaryParams): Promise<AdminCount>;
}
