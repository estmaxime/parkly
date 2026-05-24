import {
  _resetAdminRepository,
  deleteAdminParkingListing,
  deleteAdminUser,
  getAdminDashboardSummary,
  getAdminParkingListings,
  getAdminParkingSummary,
  getAdminRepository,
  getAdminUsers,
  getAdminUsersSummary,
} from '@/services/admin';
import {
  MOCK_ADMIN_PARKING_COUNT,
  MOCK_ADMIN_USERS,
  MOCK_ADMIN_USERS_COUNT,
} from '@/services/admin/constants';
import { HttpAdminRepository } from '@/services/admin/http-admin-repository';
import { MockAdminRepository } from '@/services/admin/mock-admin-repository';
import { parseAdminCount, parseAdminUsers } from '@/services/admin/parsers';
import type { AdminCount, AdminUser } from '@/services/admin/types';
import { MOCK_EXPLORE_ITEMS } from '@/services/parking/constants';
import { extractApiErrorMessage, unwrapApiData, withReportedServiceError } from '@/services/utils';
import { adminApi } from '@/store/api/admin-api';

const mockStoreDispatch = jest.fn();

jest.mock('@/store/store', () => ({
  store: {
    dispatch: (...args: unknown[]) => mockStoreDispatch(...args),
  },
}));

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_URL: 'https://api.parkly.test',
    EXPO_PUBLIC_API_MODE: 'mock',
  },
}));

jest.mock('@/services/firebase/utils', () => ({
  reportError: jest.fn(),
}));

describe('getAdminRepository — mode selection', () => {
  const envConfig = jest.requireMock('@/config/env').config as {
    EXPO_PUBLIC_API_MODE: 'mock' | 'http';
  };

  beforeEach(() => {
    _resetAdminRepository();
    envConfig.EXPO_PUBLIC_API_MODE = 'mock';
  });

  it('returns MockAdminRepository when API mode is "mock"', () => {
    const repository = getAdminRepository();
    expect(repository).toBeInstanceOf(MockAdminRepository);
  });

  it('returns HttpAdminRepository when API mode is "http"', () => {
    envConfig.EXPO_PUBLIC_API_MODE = 'http';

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

  it('throws a status-aware message when parking summary fetch fails without body', async () => {
    mockStoreDispatch.mockResolvedValueOnce({ error: { status: 500 } });

    await expect(repository.getParkingCount()).rejects.toThrow(
      'The server is unavailable. Try again shortly.',
    );
  });

  it('returns payload data for users summary', async () => {
    const initiateSpy = jest.spyOn(adminApi.endpoints.getAdminUsersCount, 'initiate');
    const payload: AdminCount = 99;

    mockStoreDispatch.mockResolvedValueOnce({ data: payload });

    await expect(repository.getUsersCount({ role: 'admin' })).resolves.toEqual(payload);
    expect(initiateSpy).toHaveBeenCalledWith(
      { role: 'admin' },
      expect.objectContaining({ forceRefetch: true, subscribe: false }),
    );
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

  it('returns zero as a valid users summary', async () => {
    mockStoreDispatch.mockResolvedValueOnce({ data: 0 });

    await expect(repository.getUsersCount()).resolves.toBe(0);
  });

  it('returns payload data for users list', async () => {
    const initiateSpy = jest.spyOn(adminApi.endpoints.getAdminUsers, 'initiate');
    const payload: AdminUser[] = [MOCK_ADMIN_USERS[0]];

    mockStoreDispatch.mockResolvedValueOnce({ data: payload });

    await expect(repository.getUsers({ role: 'normal_user', search: 'alice' })).resolves.toEqual(
      payload,
    );
    expect(initiateSpy).toHaveBeenCalledWith(
      { role: 'normal_user', search: 'alice' },
      expect.objectContaining({ forceRefetch: true, subscribe: false }),
    );
  });

  it('deletes a user account through the admin API', async () => {
    const initiateSpy = jest.spyOn(adminApi.endpoints.deleteAdminUser, 'initiate');
    mockStoreDispatch.mockResolvedValueOnce({ data: undefined });

    await expect(
      repository.deleteUser('user-alice', { deleteListingsWithBookings: true }),
    ).resolves.toBeUndefined();
    expect(initiateSpy).toHaveBeenCalledWith({
      userId: 'user-alice',
      deleteListingsWithBookings: true,
    });
  });

  it('throws the backend message when user deletion fails', async () => {
    mockStoreDispatch.mockResolvedValueOnce({
      error: {
        status: 403,
        data: { message: 'Cannot delete this user' },
      },
    });

    await expect(repository.deleteUser('user-alice')).rejects.toThrow('Cannot delete this user');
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

  it('returns mock users with role and search filters', async () => {
    const promise = repository.getUsers({ role: 'parking_owner', search: 'bob' });
    await jest.runAllTimersAsync();

    await expect(promise).resolves.toEqual([MOCK_ADMIN_USERS[1]]);
  });

  it('returns mock users with pagination and no search filter', async () => {
    const promise = repository.getUsers({ limit: 2, offset: 1 });
    await jest.runAllTimersAsync();

    await expect(promise).resolves.toEqual(MOCK_ADMIN_USERS.slice(1, 3));
  });

  it('deletes mock users from subsequent list reads', async () => {
    const deletePromise = repository.deleteUser('user-alice');
    await jest.runAllTimersAsync();
    await expect(deletePromise).resolves.toBeUndefined();

    const usersPromise = repository.getUsers({ search: 'alice' });
    await jest.runAllTimersAsync();
    await expect(usersPromise).resolves.toEqual([]);
  });

  it('throws when deleting a missing mock user', async () => {
    const deletePromise = repository.deleteUser('missing-user');
    const expectation = expect(deletePromise).rejects.toThrow('User not found');
    await jest.runAllTimersAsync();

    await expectation;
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

describe('admin parsers', () => {
  it('parses admin counts from numeric, string, array, and nested payload shapes', () => {
    expect(parseAdminCount(12)).toBe(12);
    expect(parseAdminCount('17')).toBe(17);
    expect(parseAdminCount('not a number')).toBe(0);
    expect(parseAdminCount([{ id: 'one' }, { id: 'two' }])).toBe(2);
    expect(
      parseAdminCount({
        attached: {
          meta: {
            total_count: '31',
          },
        },
      }),
    ).toBe(31);
    expect(
      parseAdminCount(
        {
          data: {
            rows: [{ id: 'one' }, { id: 'two' }, { id: 'three' }],
          },
        },
        { collectionKeys: ['rows'] },
      ),
    ).toBe(3);
    expect(
      parseAdminCount(
        {
          pagination: {
            matchingUsers: '44',
          },
        },
        { totalKeys: ['matchingUsers'] },
      ),
    ).toBe(44);
  });

  it('parses users from the current backend attached array wrapper', () => {
    expect(
      parseAdminUsers({
        attached: [
          {
            created_at: '2026-05-01T09:30:00Z',
            email: 'sarah@example.com',
            firstname: 'Sarah',
            id: 'user-sarah',
            lastname: 'Jenkins',
            role: 'parking_owner',
            updated_at: '2026-05-01T09:30:00Z',
          },
        ],
        message: 'all users fetched',
      }),
    ).toEqual([
      {
        avatarUrl: null,
        email: 'sarah@example.com',
        firstname: 'Sarah',
        id: 'user-sarah',
        lastname: 'Jenkins',
        role: 'parking_owner',
      },
    ]);
  });

  it('parses users from the backend response wrapper', () => {
    expect(
      parseAdminUsers({
        attached: {
          users: [
            {
              avatar_url: 'https://cdn.parkly.test/avatar.png',
              email: 'sarah@example.com',
              first_name: 'Sarah',
              id: 'user-sarah',
              last_name: 'Jenkins',
              role: 'parking_owner',
            },
          ],
        },
      }),
    ).toEqual([
      {
        avatarUrl: 'https://cdn.parkly.test/avatar.png',
        email: 'sarah@example.com',
        firstname: 'Sarah',
        id: 'user-sarah',
        lastname: 'Jenkins',
        role: 'parking_owner',
      },
    ]);
  });

  it('parses users from array, nested user, numeric, and fallback field shapes', () => {
    expect(
      parseAdminUsers([
        null,
        {
          Email: 'numeric-id@example.com',
          ID: 42,
          avatar: 'https://cdn.parkly.test/numeric.png',
          displayName: 'Numeric User',
          role: 'bad-role',
        },
        {
          user: {
            Email: 'nested@example.com',
            ID: 'nested-user',
            familyName: 'Person',
            givenName: 'Nested',
            profilePicture: 'https://cdn.parkly.test/nested.png',
            role: 'admin',
          },
        },
        {
          email: 'emailfallback@example.com',
          id: 'email-fallback',
        },
        {
          email: 'single-name@example.com',
          fullName: 'Prince',
          id: 'single-name',
        },
      ]),
    ).toEqual([
      {
        avatarUrl: 'https://cdn.parkly.test/numeric.png',
        email: 'numeric-id@example.com',
        firstname: 'Numeric',
        id: '42',
        lastname: 'User',
        role: 'normal_user',
      },
      {
        avatarUrl: 'https://cdn.parkly.test/nested.png',
        email: 'nested@example.com',
        firstname: 'Nested',
        id: 'nested-user',
        lastname: 'Person',
        role: 'admin',
      },
      {
        avatarUrl: null,
        email: 'emailfallback@example.com',
        firstname: 'emailfallback',
        id: 'email-fallback',
        lastname: '',
        role: 'normal_user',
      },
      {
        avatarUrl: null,
        email: 'single-name@example.com',
        firstname: 'Prince',
        id: 'single-name',
        lastname: '',
        role: 'normal_user',
      },
    ]);
  });

  it('returns no users for empty or invalid collection payloads', () => {
    expect(parseAdminUsers(null)).toEqual([]);
    expect(
      parseAdminUsers({
        data: {
          users: [{ email: 'missing-id@example.com' }, { id: 'missing-email' }],
        },
      }),
    ).toEqual([]);
  });
});

describe('admin service helpers', () => {
  beforeEach(() => {
    _resetAdminRepository();
    const envConfig = jest.requireMock('@/config/env').config as {
      EXPO_PUBLIC_API_MODE: 'mock' | 'http';
    };
    envConfig.EXPO_PUBLIC_API_MODE = 'mock';
  });

  it('loads user, parking, dashboard, and listing data through the service facade', async () => {
    jest.useFakeTimers();

    const usersPromise = getAdminUsersSummary();
    const parkingPromise = getAdminParkingSummary();
    const dashboardPromise = getAdminDashboardSummary();
    const listingsPromise = getAdminParkingListings();
    const usersListPromise = getAdminUsers({ search: 'alice' });

    await jest.runAllTimersAsync();

    await expect(usersPromise).resolves.toEqual(MOCK_ADMIN_USERS_COUNT);
    await expect(parkingPromise).resolves.toEqual(MOCK_ADMIN_PARKING_COUNT);
    await expect(dashboardPromise).resolves.toEqual({
      users: MOCK_ADMIN_USERS_COUNT,
      parkings: MOCK_ADMIN_PARKING_COUNT,
    });
    await expect(listingsPromise).resolves.toEqual(MOCK_EXPLORE_ITEMS);
    await expect(usersListPromise).resolves.toEqual([MOCK_ADMIN_USERS[0]]);

    const deletePromise = deleteAdminParkingListing(MOCK_EXPLORE_ITEMS[0].id, {
      removeRelatedReservations: true,
    });
    await jest.runAllTimersAsync();
    await expect(deletePromise).resolves.toBeUndefined();

    jest.useRealTimers();
  });

  it('deletes users through the service facade', async () => {
    jest.useFakeTimers();

    const deletePromise = deleteAdminUser('user-alice', { deleteListingsWithBookings: true });
    await jest.runAllTimersAsync();

    await expect(deletePromise).resolves.toBeUndefined();

    jest.useRealTimers();
  });

  it('reports service facade errors before rethrowing them', async () => {
    const reportError = jest.requireMock('@/services/firebase/utils').reportError as jest.Mock;
    const onError = jest.fn();
    const error = new Error('service failed');

    await expect(
      withReportedServiceError(
        'admin/testError',
        async () => {
          throw error;
        },
        onError,
      ),
    ).rejects.toThrow('service failed');

    expect(onError).toHaveBeenCalledWith(error);
    expect(reportError).toHaveBeenCalledWith('admin/testError', error);
  });

  it('exposes shared API error helpers', () => {
    expect(extractApiErrorMessage({ data: { message: 'Backend message' } }, 'Fallback')).toBe(
      'Backend message',
    );
    expect(() => unwrapApiData({}, 'Missing data')).toThrow('Missing data');
  });
});
