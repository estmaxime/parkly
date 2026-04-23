import type { AuthUserRole } from '@/services/auth/types';
import type { ExploreParkingItem } from '@/services/parking/types';

export type AdminCount = number;
export type AdminParkingListing = ExploreParkingItem;

export interface GetAdminUsersSummaryParams {
  role?: AuthUserRole;
  search?: string;
}

export interface DeleteAdminParkingListingOptions {
  removeRelatedReservations?: boolean;
}

export interface AdminDashboardSummary {
  parkings: AdminCount;
  users: AdminCount;
}

export interface AdminRepository {
  deleteParkingListing(id: string, options?: DeleteAdminParkingListingOptions): Promise<void>;
  getDashboardSummary(params?: GetAdminUsersSummaryParams): Promise<AdminDashboardSummary>;
  getParkingCount(): Promise<AdminCount>;
  getParkingListings(): Promise<AdminParkingListing[]>;
  getUsersCount(params?: GetAdminUsersSummaryParams): Promise<AdminCount>;
}
