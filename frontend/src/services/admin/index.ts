import { createRepositoryAccessor, withReportedServiceError } from '@/services/utils';

import { HttpAdminRepository } from './http-admin-repository';
import { MockAdminRepository } from './mock-admin-repository';
import type {
  AdminCount,
  AdminDashboardSummary,
  AdminParkingListing,
  AdminRepository,
  AdminUser,
  DeleteAdminParkingListingOptions,
  DeleteAdminUserOptions,
  GetAdminParkingListingsParams,
  GetAdminUsersParams,
  GetAdminUsersSummaryParams,
} from './types';

export type {
  AdminCount,
  AdminDashboardSummary,
  AdminParkingListing,
  AdminRepository,
  AdminUser,
  DeleteAdminParkingListingOptions,
  DeleteAdminUserOptions,
  GetAdminParkingListingsParams,
  GetAdminUsersParams,
  GetAdminUsersSummaryParams,
} from './types';

const repositoryAccessor = createRepositoryAccessor<AdminRepository>({
  createHttp: (dispatch) => new HttpAdminRepository(dispatch),
  createMock: () => new MockAdminRepository(),
});

export function getAdminRepository(): AdminRepository {
  return repositoryAccessor.get();
}

export async function getAdminUsersSummary(
  params?: GetAdminUsersSummaryParams,
): Promise<AdminCount> {
  return withReportedServiceError('admin/getAdminUsersSummary', () =>
    getAdminRepository().getUsersCount(params),
  );
}

export async function getAdminParkingSummary(): Promise<AdminCount> {
  return withReportedServiceError('admin/getAdminParkingSummary', () =>
    getAdminRepository().getParkingCount(),
  );
}

export async function getAdminParkingListings(
  params?: GetAdminParkingListingsParams,
): Promise<AdminParkingListing[]> {
  return withReportedServiceError('admin/getAdminParkingListings', () =>
    getAdminRepository().getParkingListings(params),
  );
}

export async function deleteAdminParkingListing(
  id: string,
  options?: DeleteAdminParkingListingOptions,
): Promise<void> {
  return withReportedServiceError('admin/deleteAdminParkingListing', () =>
    getAdminRepository().deleteParkingListing(id, options),
  );
}

export async function getAdminDashboardSummary(
  params?: GetAdminUsersSummaryParams,
): Promise<AdminDashboardSummary> {
  return withReportedServiceError('admin/getAdminDashboardSummary', () =>
    getAdminRepository().getDashboardSummary(params),
  );
}

export async function getAdminUsers(params?: GetAdminUsersParams): Promise<AdminUser[]> {
  return withReportedServiceError('admin/getAdminUsers', () =>
    getAdminRepository().getUsers(params),
  );
}

export async function deleteAdminUser(
  userId: string,
  options?: DeleteAdminUserOptions,
): Promise<void> {
  return withReportedServiceError('admin/deleteAdminUser', () =>
    getAdminRepository().deleteUser(userId, options),
  );
}

/** For testing — allows injecting a fresh repository instance. */
export function _resetAdminRepository(): void {
  repositoryAccessor.reset();
}
