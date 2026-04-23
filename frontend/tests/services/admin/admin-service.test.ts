import {
  _resetAdminRepository,
  deleteAdminParkingListing,
  getAdminDashboardSummary,
  getAdminParkingListings,
  getAdminParkingSummary,
  getAdminRepository,
  getAdminUsersSummary,
} from '@/services/admin';
import { MOCK_ADMIN_PARKING_COUNT, MOCK_ADMIN_USERS_COUNT } from '@/services/admin/constants';
import { HttpAdminRepository } from '@/services/admin/http-admin-repository';
import { MockAdminRepository } from '@/services/admin/mock-admin-repository';
import type { AdminCount } from '@/services/admin/types';
import { MOCK_EXPLORE_ITEMS } from '@/services/parking/constants';

const mockStoreDispatch = jest.fn();

jest.mock('@/store/store', () => ({
  store: {
    dispatch: (...args: unknown[]) => mockStoreDispatch(...args),
  },
}));

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_URL: 'https://api.parkly.test',
    EXPO_PUBLIC_AUTH_MODE: 'mock',
    EXPO_PUBLIC_PARKING_MODE: 'mock',
    EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH: undefined,
  },
}));

jest.mock('@/services/firebase/utils', () => ({
  reportError: jest.fn(),
}));

describe('getAdminRepository — mode selection', () => {
  const envConfig = jest.requireMock('@/config/env').config as {
    EXPO_PUBLIC_AUTH_MODE: 'mock' | 'http';
  };

  beforeEach(() => {
    _resetAdminRepository();
    envConfig.EXPO_PUBLIC_AUTH_MODE = 'mock';
  });

  it('returns MockAdminRepository when auth mode is "mock"', () => {
    const repository = getAdminRepository();
    expect(repository).toBeInstanceOf(MockAdminRepository);
  });

  it('returns HttpAdminRepository when auth mode is "http"', () => {
    envConfig.EXPO_PUBLIC_AUTH_MODE = 'http';

    const repository = getAdminRepository();
    expect(repository).toBeInstanceOf(HttpAdminRepository);
  });

  it('returns the same instance on repeated calls (singleton)', () => {
    const first = getAdminRepository();
    const second = getAdminRepository();
    expect(first).toBe(second);
  });

  it('returns a fresh instance after reset', () => {
    const first = getAdminRepository();
    _resetAdminRepository();
    const second = getAdminRepository();
    expect(first).not.toBe(second);
  });
});

describe('HttpAdminRepository — contract', () => {
  let repository: HttpAdminRepository;

  beforeEach(() => {
    mockStoreDispatch.mockReset();
    repository = new HttpAdminRepository(mockStoreDispatch as never);
  });

  it('throws with backend message when users summary fetch fails', async () => {
    mockStoreDispatch.mockResolvedValueOnce({
      error: { status: 403, data: { message: 'Forbidden' } },
    });

    await expect(repository.getUsersCount()).rejects.toThrow('Forbidden');
  });

  it('throws a fallback message when parking summary fetch fails without body', async () => {
    mockStoreDispatch.mockResolvedValueOnce({ error: { status: 500 } });

    await expect(repository.getParkingCount()).rejects.toThrow('Admin parking count fetch failed');
  });

  it('returns payload data for users summary', async () => {
    const payload: AdminCount = 99;

    mockStoreDispatch.mockResolvedValueOnce({ data: payload });

    await expect(repository.getUsersCount({ role: 'admin' })).resolves.toEqual(payload);
  });

  it('returns parking listings payload data', async () => {
    mockStoreDispatch.mockResolvedValueOnce({ data: MOCK_EXPLORE_ITEMS });

    await expect(repository.getParkingListings()).resolves.toEqual(MOCK_EXPLORE_ITEMS);
  });

  it('deletes a parking listing through the admin endpoint', async () => {
    mockStoreDispatch.mockResolvedValueOnce({ data: undefined });

    await expect(repository.deleteParkingListing('parking-1')).resolves.toBeUndefined();
  });

  it('throws with backend message when parking deletion fails', async () => {
    mockStoreDispatch.mockResolvedValueOnce({
      error: { status: 404, data: { message: 'Parking not found' } },
    });

    await expect(repository.deleteParkingListing('parking-1')).rejects.toThrow('Parking not found');
  });

  it('returns dashboard summary from users and parking requests', async () => {
    mockStoreDispatch.mockResolvedValueOnce({ data: MOCK_ADMIN_USERS_COUNT });
    mockStoreDispatch.mockResolvedValueOnce({ data: MOCK_ADMIN_PARKING_COUNT });

    await expect(repository.getDashboardSummary()).resolves.toEqual({
      users: MOCK_ADMIN_USERS_COUNT,
      parkings: MOCK_ADMIN_PARKING_COUNT,
    });
  });
});

describe('MockAdminRepository', () => {
  let repository: MockAdminRepository;

  beforeEach(() => {
    repository = new MockAdminRepository();
    jest.useFakeTimers();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('resolves users summary from mock data', async () => {
    const promise = repository.getUsersCount();
    await jest.runAllTimersAsync();

    await expect(promise).resolves.toEqual(MOCK_ADMIN_USERS_COUNT);
  });

  it('returns a numeric user count when filter params are passed', async () => {
    const promise = repository.getUsersCount({ role: 'admin', search: 'john' });
    await jest.runAllTimersAsync();

    await expect(promise).resolves.toEqual(MOCK_ADMIN_USERS_COUNT);
  });

  it('returns dashboard summary from mock data', async () => {
    const promise = repository.getDashboardSummary();
    await jest.runAllTimersAsync();

    await expect(promise).resolves.toEqual({
      users: MOCK_ADMIN_USERS_COUNT,
      parkings: MOCK_ADMIN_PARKING_COUNT,
    });
  });

  it('loads and deletes parking listings from mock data', async () => {
    const listingsPromise = repository.getParkingListings();
    await jest.runAllTimersAsync();
    const listings = await listingsPromise;

    expect(listings).toEqual(MOCK_EXPLORE_ITEMS);

    const deletePromise = repository.deleteParkingListing(MOCK_EXPLORE_ITEMS[0].id);
    await jest.runAllTimersAsync();
    await expect(deletePromise).resolves.toBeUndefined();

    const nextListingsPromise = repository.getParkingListings();
    await jest.runAllTimersAsync();
    const nextListings = await nextListingsPromise;

    expect(nextListings.map((listing) => listing.id)).not.toContain(MOCK_EXPLORE_ITEMS[0].id);
  });
});

describe('admin service helpers', () => {
  beforeEach(() => {
    _resetAdminRepository();
    const envConfig = jest.requireMock('@/config/env').config as {
      EXPO_PUBLIC_AUTH_MODE: 'mock' | 'http';
    };
    envConfig.EXPO_PUBLIC_AUTH_MODE = 'mock';
  });

  it('loads user, parking, dashboard, and listing data through the service facade', async () => {
    jest.useFakeTimers();

    const usersPromise = getAdminUsersSummary();
    const parkingPromise = getAdminParkingSummary();
    const dashboardPromise = getAdminDashboardSummary();
    const listingsPromise = getAdminParkingListings();

    await jest.runAllTimersAsync();

    await expect(usersPromise).resolves.toEqual(MOCK_ADMIN_USERS_COUNT);
    await expect(parkingPromise).resolves.toEqual(MOCK_ADMIN_PARKING_COUNT);
    await expect(dashboardPromise).resolves.toEqual({
      users: MOCK_ADMIN_USERS_COUNT,
      parkings: MOCK_ADMIN_PARKING_COUNT,
    });
    await expect(listingsPromise).resolves.toEqual(MOCK_EXPLORE_ITEMS);

    const deletePromise = deleteAdminParkingListing(MOCK_EXPLORE_ITEMS[0].id, {
      removeRelatedReservations: true,
    });
    await jest.runAllTimersAsync();
    await expect(deletePromise).resolves.toBeUndefined();

    jest.useRealTimers();
  });
});
