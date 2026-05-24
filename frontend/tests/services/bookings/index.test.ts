import {
  _resetBookingRepository,
  confirmOwnerBooking,
  getActiveBooking,
  getBookingDetails,
  getBookingRepository,
  getOwnerBookings,
  getPastBookings,
  getUpcomingBookings,
  rejectOwnerBooking,
} from '@/services/bookings';
import { HttpBookingRepository } from '@/services/bookings/http-bookings-repository';
import { MockBookingRepository } from '@/services/bookings/mock-bookings-repository';

const mockDispatch = jest.fn();
const mockReportError = jest.fn();

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_MODE: 'mock',
  },
}));

jest.mock('@/store/store', () => ({
  store: {
    dispatch: (...args: unknown[]) => mockDispatch(...args),
    getState: () => ({
      auth: {
        user: { id: 'user-1' },
      },
      bookingReviews: {
        reviewedBookingIdsByUser: {},
      },
    }),
  },
}));

jest.mock('@/services/firebase/utils', () => ({
  reportError: (...args: unknown[]) => mockReportError(...args),
}));

describe('bookings service index', () => {
  beforeEach(() => {
    jest.useFakeTimers();
    jest.setSystemTime(new Date('2026-05-03T11:00:00.000Z'));
    jest.clearAllMocks();
    _resetBookingRepository();
    (jest.requireMock('@/config/env').config as Record<string, string>).EXPO_PUBLIC_API_MODE =
      'mock';
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  async function resolveWithTimers<T>(promise: Promise<T>): Promise<T> {
    await jest.runAllTimersAsync();
    return promise;
  }

  it('creates mock and HTTP repositories from the configured API mode', () => {
    expect(getBookingRepository()).toBeInstanceOf(MockBookingRepository);

    const configMock = jest.requireMock('@/config/env').config as Record<string, string>;
    configMock.EXPO_PUBLIC_API_MODE = 'http';
    _resetBookingRepository();

    expect(getBookingRepository()).toBeInstanceOf(HttpBookingRepository);
  });

  it('delegates all service helpers to the configured repository', async () => {
    await expect(resolveWithTimers(getBookingDetails('active-1'))).resolves.toMatchObject({
      id: 'active-1',
    });
    await expect(resolveWithTimers(getActiveBooking())).resolves.toMatchObject({ id: 'active-1' });
    await expect(resolveWithTimers(getUpcomingBookings())).resolves.toHaveLength(3);
    await expect(resolveWithTimers(getPastBookings())).resolves.toHaveLength(5);
    await expect(resolveWithTimers(getOwnerBookings())).resolves.toHaveLength(5);
    await expect(
      resolveWithTimers(confirmOwnerBooking('owner-booking-1')),
    ).resolves.toBeUndefined();
    await expect(resolveWithTimers(rejectOwnerBooking('owner-booking-1'))).resolves.toBeUndefined();
  });

  it('reports and rethrows repository errors', async () => {
    const repository = getBookingRepository();
    jest.spyOn(repository, 'getBookingDetails').mockRejectedValueOnce(new Error('boom'));

    await expect(getBookingDetails('missing')).rejects.toThrow('boom');
    expect(mockReportError).toHaveBeenCalledWith('bookings/getBookingDetails', expect.any(Error));
  });
});
