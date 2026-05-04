import type { AuthUserRole } from '@/services/auth/types';
import type { ExploreParkingItem } from '@/services/parking/types';

export type AdminCount = number;
export type AdminParkingListing = ExploreParkingItem;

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

export interface DeleteAdminParkingListingOptions {
  removeRelatedReservations?: boolean;
}

export interface DeleteAdminUserOptions {
  deleteListingsWithBookings?: boolean;
}

export interface GetAdminUsersParams extends GetAdminUsersSummaryParams {
  limit?: number;
  offset?: number;
}

export interface GetAdminParkingListingsParams {
  limit?: number;
  offset?: number;
}

export interface AdminDashboardSummary {
  parkings: AdminCount;
  users: AdminCount;
}

export interface AdminRepository {
  deleteParkingListing(id: string, options?: DeleteAdminParkingListingOptions): Promise<void>;
  deleteUser(userId: string, options?: DeleteAdminUserOptions): Promise<void>;
  getDashboardSummary(params?: GetAdminUsersSummaryParams): Promise<AdminDashboardSummary>;
  getParkingCount(): Promise<AdminCount>;
  getParkingListings(params?: GetAdminParkingListingsParams): Promise<AdminParkingListing[]>;
  getUsers(params?: GetAdminUsersParams): Promise<AdminUser[]>;
  getUsersCount(params?: GetAdminUsersSummaryParams): Promise<AdminCount>;
}
