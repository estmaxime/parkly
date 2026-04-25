import { config } from '@/config/env';
import { reportError } from '@/services/firebase/utils';

import { HttpAdminRepository } from './http-admin-repository';
import { MockAdminRepository } from './mock-admin-repository';
import type {
  AdminCount,
  AdminDashboardSummary,
  AdminParkingListing,
  AdminRepository,
  AdminUser,
  DeleteAdminParkingListingOptions,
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
  GetAdminUsersParams,
  GetAdminUsersSummaryParams,
} from './types';

let _repository: AdminRepository | null = null;

export function getAdminRepository(): AdminRepository {
  if (_repository) {
    return _repository;
  }

  if (config.EXPO_PUBLIC_AUTH_MODE === 'http') {
    // Lazy require breaks the store → services → store circular module reference.
    // By the time any feature calls getAdminRepository(), the store is already initialised.
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    const { store } = require('@/store/store') as typeof import('@/store/store');
    _repository = new HttpAdminRepository(store.dispatch);
    return _repository;
  }

  _repository = new MockAdminRepository();
  return _repository;
}

export async function getAdminUsersSummary(
  params?: GetAdminUsersSummaryParams,
): Promise<AdminCount> {
  try {
    return await getAdminRepository().getUsersCount(params);
  } catch (error) {
    reportError(error, 'admin/getAdminUsersSummary');
    throw error;
  }
}

export async function getAdminParkingSummary(): Promise<AdminCount> {
  try {
    return await getAdminRepository().getParkingCount();
  } catch (error) {
    reportError(error, 'admin/getAdminParkingSummary');
    throw error;
  }
}

export async function getAdminParkingListings(): Promise<AdminParkingListing[]> {
  try {
    return await getAdminRepository().getParkingListings();
  } catch (error) {
    reportError(error, 'admin/getAdminParkingListings');
    throw error;
  }
}

export async function deleteAdminParkingListing(
  id: string,
  options?: DeleteAdminParkingListingOptions,
): Promise<void> {
  try {
    await getAdminRepository().deleteParkingListing(id, options);
  } catch (error) {
    reportError(error, 'admin/deleteAdminParkingListing');
    throw error;
  }
}

export async function getAdminDashboardSummary(
  params?: GetAdminUsersSummaryParams,
): Promise<AdminDashboardSummary> {
  try {
    return await getAdminRepository().getDashboardSummary(params);
  } catch (error) {
    reportError(error, 'admin/getAdminDashboardSummary');
    throw error;
  }
}

export async function getAdminUsers(params?: GetAdminUsersParams): Promise<AdminUser[]> {
  try {
    return await getAdminRepository().getUsers(params);
  } catch (error) {
    reportError(error, 'admin/getAdminUsers');
    throw error;
  }
}

export async function deleteAdminUser(userId: string): Promise<void> {
  try {
    await getAdminRepository().deleteUser(userId);
  } catch (error) {
    reportError(error, 'admin/deleteAdminUser');
    throw error;
  }
}

/** For testing — allows injecting a fresh repository instance. */
export function _resetAdminRepository(): void {
  _repository = null;
}
