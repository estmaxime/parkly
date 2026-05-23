import {
  classifyBooking,
  HttpBookingRepository,
  mapBackendUpcomingStatus,
} from '@/services/bookings/http-bookings-repository';
import type { ParkingSpotDetail } from '@/services/parking/types';
import type { RawBackendBooking } from '@/store/api/booking-api';
import { bookingApi } from '@/store/api/booking-api';
import { parkingApi } from '@/store/api/parking-api';
import { profileApi } from '@/store/api/profile-api';

let mockCurrentUserId: string | null = 'user-1';

jest.mock('@/store/store', () => ({
  store: {
    dispatch: jest.fn(),
    getState: () => ({
      auth: {
        user: mockCurrentUserId ? { id: mockCurrentUserId } : null,
      },
      bookingReviews: {
        reviewedBookingIdsByUser: {},
      },
    }),
  },
}));

function booking(overrides: Partial<RawBackendBooking>): RawBackendBooking {
  return {
    id: 'booking-1',
    parking_id: 'parking-1',
    user_id: 'user-1',
    status: 'pending',
    start_time: '2026-05-03T12:00:00.000Z',
    end_time: '2026-05-03T14:00:00.000Z',
    total_price: 10,
    created_at: '2026-05-01T10:00:00.000Z',
    updated_at: '2026-05-01T10:00:00.000Z',
    ...overrides,
  };
}

function parking(parkingId: string): ParkingSpotDetail {
  return {
    id: parkingId,
    title: `Parking ${parkingId}`,
    addressShort: `Address ${parkingId}`,
    addressFull: `Address ${parkingId}, Full`,
    description: 'Covered parking',
    latitude: 37.7749,
    longitude: -122.4194,
    priceFrom: 10,
    pricingMode: 'hourly',
    ratingAvg: 4.9,
    ratingCount: 10,
    distanceMeters: 100,
    photoUrls: [],
    owner: {
      id: 'owner-1',
      name: 'Owner',
      avatarUrl: null,
      photoId: null,
      isOnline: true,
      statusLabel: 'Online',
    },
    features: [],
    availabilityLabel: 'Available',
  };
}

function dispatchMock(implementation: (action: unknown) => unknown | Promise<unknown>) {
  return jest.fn<Promise<unknown>, [unknown]>(async (action: unknown) => implementation(action));
}

describe('HTTP bookings repository booking status mapping', () => {
  const now = new Date('2026-05-03T11:00:00.000Z');

  beforeEach(() => {
    jest.restoreAllMocks();
    mockCurrentUserId = 'user-1';
  });

  it('keeps backend pending bookings pending in upcoming bookings', () => {
    expect(mapBackendUpcomingStatus('pending')).toBe('pending');
  });

  it('treats pending bookings as upcoming while awaiting owner approval', () => {
    expect(
      classifyBooking(
        booking({
          status: 'pending',
          start_time: '2026-05-03T10:00:00.000Z',
          end_time: '2026-05-03T13:00:00.000Z',
        }),
        now,
      ),
    ).toBe('upcoming');

    expect(
      classifyBooking(
        booking({
          status: 'pending',
          start_time: '2026-05-03T08:00:00.000Z',
          end_time: '2026-05-03T09:00:00.000Z',
        }),
        now,
      ),
    ).toBe('past');
  });

  it('only treats accepted active bookings as active once the booking window starts', () => {
    expect(
      classifyBooking(
        booking({
          status: 'active',
          start_time: '2026-05-03T10:00:00.000Z',
          end_time: '2026-05-03T13:00:00.000Z',
        }),
        now,
      ),
    ).toBe('active');

    expect(
      classifyBooking(
        booking({
          status: 'active',
          start_time: '2026-05-03T12:00:00.000Z',
          end_time: '2026-05-03T13:00:00.000Z',
        }),
        now,
      ),
    ).toBe('upcoming');
  });

  it('classifies cancelled, completed, invalid-date, and unknown bookings', () => {
    expect(classifyBooking(booking({ status: 'cancelled' }), now)).toBe('past');
    expect(classifyBooking(booking({ status: 'canceled' }), now)).toBe('past');
    expect(classifyBooking(booking({ status: 'rejected' }), now)).toBe('past');
    expect(classifyBooking(booking({ status: 'completed' }), now)).toBe('past');
    expect(
      classifyBooking(
        booking({
          status: 'active',
          start_time: '2026-05-03T09:00:00.000Z',
          end_time: '2026-05-03T10:00:00.000Z',
        }),
        now,
      ),
    ).toBe('past');
    expect(
      classifyBooking(
        booking({
          status: 'unknown',
          start_time: '2026-05-03T08:00:00.000Z',
          end_time: '2026-05-03T09:00:00.000Z',
        }),
        now,
      ),
    ).toBe('past');
    expect(
      classifyBooking(
        booking({
          status: 'unknown',
          start_time: '2026-05-03T12:00:00.000Z',
          end_time: '2026-05-03T13:00:00.000Z',
        }),
        now,
      ),
    ).toBe('upcoming');
    expect(
      classifyBooking(
        booking({
          status: 'unknown',
          start_time: '2026-05-03T09:00:00.000Z',
          end_time: '2026-05-03T13:00:00.000Z',
        }),
        now,
      ),
    ).toBe('active');
    expect(
      classifyBooking(
        booking({
          status: 'unknown',
          start_time: 'invalid',
          end_time: 'invalid',
        }),
        now,
      ),
    ).toBe('past');
  });

  it('maps non-pending backend upcoming statuses as confirmed', () => {
    expect(mapBackendUpcomingStatus('active')).toBe('confirmed');
  });

  it('loads user bookings through RTK Query and handles missing users and errors', async () => {
    const action = { type: 'getBookingsByUserId' };
    const initiateSpy = jest
      .spyOn(bookingApi.endpoints.getBookingsByUserId, 'initiate')
      .mockReturnValue(action as never);
    const dispatch = dispatchMock(async () => ({ data: [booking({ id: 'booking-1' })] }));
    const repository = new HttpBookingRepository(dispatch as never);

    await expect(
      (
        repository as unknown as {
          fetchAllUserBookings: () => Promise<RawBackendBooking[]>;
        }
      ).fetchAllUserBookings(),
    ).resolves.toHaveLength(1);
    expect(initiateSpy).toHaveBeenCalledWith(
      { userId: 'user-1' },
      { forceRefetch: true, subscribe: false },
    );

    dispatch.mockResolvedValueOnce({
      error: { status: 500, data: { message: 'No bookings for you' } },
    });
    await expect(
      (
        repository as unknown as {
          fetchAllUserBookings: () => Promise<RawBackendBooking[]>;
        }
      ).fetchAllUserBookings(),
    ).rejects.toThrow('No bookings for you');

    dispatch.mockResolvedValueOnce({});
    await expect(
      (
        repository as unknown as {
          fetchAllUserBookings: () => Promise<RawBackendBooking[]>;
        }
      ).fetchAllUserBookings(),
    ).resolves.toEqual([]);

    mockCurrentUserId = null;
    await expect(
      (
        repository as unknown as {
          fetchAllUserBookings: () => Promise<RawBackendBooking[]>;
        }
      ).fetchAllUserBookings(),
    ).resolves.toEqual([]);
  });

  it('loads booking details and validates unavailable booking responses', async () => {
    const action = { type: 'getBookingById' };
    jest.spyOn(bookingApi.endpoints.getBookingById, 'initiate').mockReturnValue(action as never);
    const dispatch = dispatchMock(async () => ({ data: booking({ id: 'booking-1' }) }));
    const repository = new HttpBookingRepository(dispatch as never);

    await expect(
      (
        repository as unknown as {
          fetchBookingById: (bookingId: string) => Promise<RawBackendBooking>;
        }
      ).fetchBookingById('booking-1'),
    ).resolves.toMatchObject({ id: 'booking-1' });

    dispatch.mockResolvedValueOnce({
      error: { status: 404, data: { message: 'Missing booking' } },
    });
    await expect(
      (
        repository as unknown as {
          fetchBookingById: (bookingId: string) => Promise<RawBackendBooking>;
        }
      ).fetchBookingById('booking-1'),
    ).rejects.toThrow('Missing booking');

    dispatch.mockResolvedValueOnce({});
    await expect(
      (
        repository as unknown as {
          fetchBookingById: (bookingId: string) => Promise<RawBackendBooking>;
        }
      ).fetchBookingById('booking-1'),
    ).rejects.toThrow('Booking details are unavailable');
  });

  it('maps booking details with parking fallbacks and review state', async () => {
    const repository = new HttpBookingRepository(jest.fn() as never);
    (
      repository as unknown as {
        fetchBookingById: (bookingId: string) => Promise<RawBackendBooking>;
      }
    ).fetchBookingById = jest.fn(async () =>
      booking({
        id: 'booking-1',
        entry_code: null,
        has_user_review: true,
        latitude: 0,
        longitude: -73.9,
        parking_id: 'parking-1',
        review_id: null,
      }),
    );
    (
      repository as unknown as {
        fetchParkingDetails: (parkingId: string) => Promise<ParkingSpotDetail | null>;
      }
    ).fetchParkingDetails = jest.fn(async () => ({
      ...parking('parking-1'),
      description: '',
      photoUrls: ['photo.jpg'],
      latitude: 40.7,
      longitude: -74,
      owner: {
        id: 'owner-1',
        name: '',
        avatarUrl: 'owner.jpg',
        photoId: null,
        isOnline: false,
        statusLabel: '',
      },
    }));

    await expect(repository.getBookingDetails('booking-1')).resolves.toMatchObject({
      accessInstructions: 'Host will share access details after booking.',
      entryCode: '',
      hasUserReview: true,
      hostAvatarUrl: 'owner.jpg',
      hostName: '',
      hostStatusLabel: '',
      latitude: 40.7,
      longitude: -73.9,
      thumbnailUrl: 'photo.jpg',
    });
  });

  it('maps booking details without parking data using safe defaults', async () => {
    const repository = new HttpBookingRepository(jest.fn() as never);
    (
      repository as unknown as {
        fetchBookingById: (bookingId: string) => Promise<RawBackendBooking>;
      }
    ).fetchBookingById = jest.fn(async () =>
      booking({
        entry_code: '1234',
        has_user_review: false,
        latitude: 0,
        longitude: Number.NaN,
        parking_id: 'parking-missing',
        review_id: null,
      }),
    );
    (
      repository as unknown as {
        fetchParkingDetails: (parkingId: string) => Promise<ParkingSpotDetail | null>;
      }
    ).fetchParkingDetails = jest.fn(async () => null);

    await expect(repository.getBookingDetails('booking-1')).resolves.toMatchObject({
      addressFull: '',
      addressShort: '',
      distanceMeters: 0,
      entryCode: '1234',
      hostAvatarUrl: null,
      hostId: null,
      hostIsOnline: false,
      hostName: 'Host',
      hostStatusLabel: 'Host',
      latitude: 0,
      longitude: null,
      parkingTitle: 'Parking spot',
      thumbnailUrl: null,
    });
  });

  it('returns active, upcoming, and past empty states without fetching parking details', async () => {
    const repository = new HttpBookingRepository(jest.fn() as never);
    (
      repository as unknown as {
        fetchAllUserBookings: () => Promise<RawBackendBooking[]>;
      }
    ).fetchAllUserBookings = jest.fn(async () => []);
    const fetchParkingDetails = jest.fn();
    (
      repository as unknown as {
        fetchParkingDetails: typeof fetchParkingDetails;
      }
    ).fetchParkingDetails = fetchParkingDetails;

    await expect(repository.getActiveBooking()).resolves.toBeNull();
    await expect(repository.getUpcomingBookings()).resolves.toEqual([]);
    await expect(repository.getPastBookings()).resolves.toEqual([]);
    expect(fetchParkingDetails).not.toHaveBeenCalled();
  });

  it('maps active bookings without parking details', async () => {
    jest.useFakeTimers();
    jest.setSystemTime(new Date('2026-05-03T11:00:00.000Z'));

    try {
      const repository = new HttpBookingRepository(jest.fn() as never);
      (
        repository as unknown as {
          fetchAllUserBookings: () => Promise<RawBackendBooking[]>;
        }
      ).fetchAllUserBookings = jest.fn(async () => [
        booking({
          id: 'active-1',
          entry_code: null,
          latitude: Number.NaN,
          longitude: 0,
          status: 'active',
          start_time: '2026-05-03T10:00:00.000Z',
          end_time: '2026-05-03T12:00:00.000Z',
        }),
      ]);
      (
        repository as unknown as {
          fetchParkingDetails: (parkingId: string) => Promise<ParkingSpotDetail | null>;
        }
      ).fetchParkingDetails = jest.fn(async () => null);

      await expect(repository.getActiveBooking()).resolves.toMatchObject({
        addressShort: '',
        entryCode: '',
        hostAvatarUrl: null,
        hostId: null,
        hostIsOnline: false,
        hostName: 'Host',
        latitude: null,
        longitude: 0,
        parkingTitle: 'Parking spot',
        thumbnailUrl: null,
      });
    } finally {
      jest.useRealTimers();
    }
  });

  it('sorts upcoming bookings by active end time and future start time', async () => {
    jest.useFakeTimers();
    jest.setSystemTime(new Date('2026-05-03T11:00:00.000Z'));

    try {
      const repository = new HttpBookingRepository(jest.fn() as never);
      (
        repository as unknown as {
          fetchAllUserBookings: () => Promise<RawBackendBooking[]>;
        }
      ).fetchAllUserBookings = jest.fn(async () => [
        booking({
          id: 'future-late',
          parking_id: 'parking-1',
          status: 'active',
          start_time: '2026-05-03T16:00:00.000Z',
          end_time: '2026-05-03T17:00:00.000Z',
        }),
        booking({
          id: 'future-early',
          parking_id: 'parking-2',
          status: 'pending',
          start_time: '2026-05-03T12:00:00.000Z',
          end_time: '2026-05-03T13:00:00.000Z',
        }),
        booking({
          id: 'future-invalid',
          parking_id: 'parking-3',
          status: 'active',
          start_time: 'invalid',
          end_time: 'invalid',
        }),
      ]);
      (
        repository as unknown as {
          fetchParkingDetails: (parkingId: string) => Promise<ParkingSpotDetail | null>;
        }
      ).fetchParkingDetails = jest.fn(async (parkingId: string) =>
        parkingId === 'parking-1' ? null : parking(parkingId),
      );

      await expect(repository.getUpcomingBookings()).resolves.toEqual([
        expect.objectContaining({ id: 'future-early' }),
        expect.objectContaining({ id: 'future-late' }),
        expect.objectContaining({ id: 'future-invalid' }),
      ]);
    } finally {
      jest.useRealTimers();
    }
  });

  it('keeps secondary active bookings ahead of future bookings', async () => {
    jest.useFakeTimers();
    jest.setSystemTime(new Date('2026-05-03T11:00:00.000Z'));

    try {
      const repository = new HttpBookingRepository(jest.fn() as never);
      (
        repository as unknown as {
          fetchAllUserBookings: () => Promise<RawBackendBooking[]>;
        }
      ).fetchAllUserBookings = jest.fn(async () => [
        booking({
          id: 'primary-active',
          parking_id: 'parking-1',
          status: 'active',
          start_time: '2026-05-03T10:00:00.000Z',
          end_time: '2026-05-03T11:30:00.000Z',
        }),
        booking({
          id: 'future',
          parking_id: 'parking-2',
          status: 'pending',
          start_time: '2026-05-03T12:00:00.000Z',
          end_time: '2026-05-03T13:00:00.000Z',
        }),
        booking({
          id: 'secondary-active',
          parking_id: 'parking-3',
          status: 'active',
          start_time: '2026-05-03T10:00:00.000Z',
          end_time: '2026-05-03T12:30:00.000Z',
        }),
      ]);
      (
        repository as unknown as {
          fetchParkingDetails: (parkingId: string) => Promise<ParkingSpotDetail | null>;
        }
      ).fetchParkingDetails = jest.fn(async (parkingId: string) => parking(parkingId));

      await expect(repository.getUpcomingBookings()).resolves.toEqual([
        expect.objectContaining({ id: 'secondary-active', status: 'active' }),
        expect.objectContaining({ id: 'future', status: 'pending' }),
      ]);
    } finally {
      jest.useRealTimers();
    }
  });

  it('maps past bookings and sorts newest first', async () => {
    const repository = new HttpBookingRepository(jest.fn() as never);
    (
      repository as unknown as {
        fetchAllUserBookings: () => Promise<RawBackendBooking[]>;
      }
    ).fetchAllUserBookings = jest.fn(async () => [
      booking({
        id: 'completed',
        parking_id: 'parking-1',
        status: 'completed',
        start_time: '2026-05-02T10:00:00.000Z',
        end_time: '2026-05-02T11:00:00.000Z',
      }),
      booking({
        id: 'cancelled',
        parking_id: 'parking-2',
        status: 'cancelled',
        start_time: '2026-05-03T10:00:00.000Z',
        end_time: '2026-05-03T10:30:00.000Z',
      }),
      booking({
        id: 'rejected',
        parking_id: 'parking-3',
        status: 'rejected',
        start_time: '2026-05-01T10:00:00.000Z',
        end_time: '2026-05-01T11:00:00.000Z',
      }),
    ]);
    (
      repository as unknown as {
        fetchParkingDetails: (parkingId: string) => Promise<ParkingSpotDetail | null>;
      }
    ).fetchParkingDetails = jest.fn(async (parkingId: string) =>
      parkingId === 'parking-3'
        ? null
        : {
            ...parking(parkingId),
            addressFull: parkingId === 'parking-1' ? '' : parking(parkingId).addressFull,
          },
    );

    await expect(repository.getPastBookings()).resolves.toEqual([
      expect.objectContaining({ id: 'cancelled', status: 'canceled' }),
      expect.objectContaining({ id: 'completed', status: 'completed' }),
      expect.objectContaining({ id: 'rejected', status: 'rejected' }),
    ]);
  });

  it('fetches parking details, parking bookings, and renter names with fallbacks', async () => {
    const parkingDetailAction = { type: 'getParkingSpotDetail' };
    const bookingsAction = { type: 'getBookingsByParkingId' };
    const profileAction = { type: 'getProfile' };
    jest
      .spyOn(parkingApi.endpoints.getParkingSpotDetail, 'initiate')
      .mockReturnValue(parkingDetailAction as never);
    jest
      .spyOn(bookingApi.endpoints.getBookingsByParkingId, 'initiate')
      .mockReturnValue(bookingsAction as never);
    jest.spyOn(profileApi.endpoints.getProfile, 'initiate').mockReturnValue(profileAction as never);

    const dispatch = dispatchMock(async (action) => {
      if (action === parkingDetailAction) {
        return { data: parking('parking-1') };
      }
      if (action === bookingsAction) {
        return { data: [booking({ id: 'booking-1' })] };
      }
      if (action === profileAction) {
        return {
          data: {
            email: 'renter@parkly.app',
            firstname: '',
            lastname: '',
          },
        };
      }
      return {};
    });
    const repository = new HttpBookingRepository(dispatch as never);

    await expect(
      (
        repository as unknown as {
          fetchParkingDetails: (parkingId: string) => Promise<ParkingSpotDetail | null>;
        }
      ).fetchParkingDetails('parking-1'),
    ).resolves.toMatchObject({ id: 'parking-1' });
    await expect(
      (
        repository as unknown as {
          fetchParkingBookings: (parkingId: string) => Promise<RawBackendBooking[]>;
        }
      ).fetchParkingBookings('parking-1'),
    ).resolves.toHaveLength(1);
    await expect(
      (
        repository as unknown as {
          fetchRenterName: (userId: string) => Promise<string>;
        }
      ).fetchRenterName('user-1'),
    ).resolves.toBe('renter@parkly.app');

    dispatch.mockResolvedValueOnce({ error: { status: 500 } });
    await expect(
      (
        repository as unknown as {
          fetchParkingDetails: (parkingId: string) => Promise<ParkingSpotDetail | null>;
        }
      ).fetchParkingDetails('parking-1'),
    ).resolves.toBeNull();

    dispatch.mockRejectedValueOnce(new Error('network'));
    await expect(
      (
        repository as unknown as {
          fetchParkingDetails: (parkingId: string) => Promise<ParkingSpotDetail | null>;
        }
      ).fetchParkingDetails('parking-1'),
    ).resolves.toBeNull();

    dispatch.mockResolvedValueOnce({ data: undefined });
    await expect(
      (
        repository as unknown as {
          fetchParkingDetails: (parkingId: string) => Promise<ParkingSpotDetail | null>;
        }
      ).fetchParkingDetails('parking-1'),
    ).resolves.toBeNull();

    dispatch.mockResolvedValueOnce({});
    await expect(
      (
        repository as unknown as {
          fetchParkingBookings: (parkingId: string) => Promise<RawBackendBooking[]>;
        }
      ).fetchParkingBookings('parking-1'),
    ).resolves.toEqual([]);

    dispatch.mockResolvedValueOnce({ data: undefined });
    await expect(
      (
        repository as unknown as {
          fetchParkingBookings: (parkingId: string) => Promise<RawBackendBooking[]>;
        }
      ).fetchParkingBookings('parking-1'),
    ).resolves.toEqual([]);

    dispatch.mockRejectedValueOnce(new Error('network'));
    await expect(
      (
        repository as unknown as {
          fetchParkingBookings: (parkingId: string) => Promise<RawBackendBooking[]>;
        }
      ).fetchParkingBookings('parking-1'),
    ).resolves.toEqual([]);

    dispatch.mockRejectedValueOnce(new Error('network'));
    await expect(
      (
        repository as unknown as {
          fetchRenterName: (userId: string) => Promise<string>;
        }
      ).fetchRenterName('user-1'),
    ).resolves.toBe('Unknown');

    dispatch.mockResolvedValueOnce({
      data: {
        firstname: 'Jane',
        lastname: 'Doe',
      },
    });
    await expect(
      (
        repository as unknown as {
          fetchRenterName: (userId: string) => Promise<string>;
        }
      ).fetchRenterName('user-2'),
    ).resolves.toBe('Jane Doe');

    dispatch.mockResolvedValueOnce({
      data: {
        email: '',
      },
    });
    await expect(
      (
        repository as unknown as {
          fetchRenterName: (userId: string) => Promise<string>;
        }
      ).fetchRenterName('user-4'),
    ).resolves.toBe('Unknown');

    dispatch.mockResolvedValueOnce({});
    await expect(
      (
        repository as unknown as {
          fetchRenterName: (userId: string) => Promise<string>;
        }
      ).fetchRenterName('user-3'),
    ).resolves.toBe('Unknown');
  });

  it('maps owner bookings across statuses and handles empty owner states', async () => {
    jest.useFakeTimers();
    jest.setSystemTime(new Date('2026-05-03T11:00:00.000Z'));

    try {
      const repository = new HttpBookingRepository(jest.fn() as never);
      (
        repository as unknown as {
          fetchParkingBookings: (parkingId: string) => Promise<RawBackendBooking[]>;
        }
      ).fetchParkingBookings = jest.fn(async (parkingId: string) => [
        booking({
          id: `${parkingId}-pending`,
          parking_id: parkingId,
          renter_name: '   ',
          status: 'pending',
          user_id: 'renter-1',
        }),
        booking({
          id: `${parkingId}-confirmed`,
          parking_id: parkingId,
          renter_name: 'Renter Name',
          status: 'active',
          user_id: 'renter-2',
        }),
        booking({
          id: `${parkingId}-completed-by-time`,
          parking_id: parkingId,
          status: 'active',
          start_time: '2026-05-02T10:00:00.000Z',
          end_time: '2026-05-02T11:00:00.000Z',
          user_id: 'renter-6',
        }),
        booking({
          id: `${parkingId}-cancelled`,
          parking_id: parkingId,
          status: 'canceled',
          user_id: 'renter-3',
        }),
        booking({
          id: `${parkingId}-rejected`,
          parking_id: parkingId,
          status: 'rejected',
          user_id: 'renter-4',
        }),
        booking({
          id: `${parkingId}-completed`,
          parking_id: parkingId,
          status: 'completed',
          user_id: 'renter-5',
        }),
      ]);
      (
        repository as unknown as {
          fetchParkingDetails: (parkingId: string) => Promise<ParkingSpotDetail | null>;
        }
      ).fetchParkingDetails = jest.fn(async (parkingId: string) =>
        parkingId === 'parking-2'
          ? null
          : {
              ...parking(parkingId),
              photoUrls: ['owner-photo.jpg'],
            },
      );
      (
        repository as unknown as {
          fetchRenterName: (userId: string) => Promise<string>;
        }
      ).fetchRenterName = jest.fn(async (userId: string) =>
        userId === 'renter-6' ? '' : `Fetched ${userId}`,
      );

      const spotsAction = { type: 'listOwnerParkingSpots' };
      jest
        .spyOn(parkingApi.endpoints.listOwnerParkingSpots, 'initiate')
        .mockReturnValue(spotsAction as never);
      const dispatch = dispatchMock(async () => ({
        data: [{ id: 'parking-1' }, { id: 'parking-2' }],
      }));
      (repository as unknown as { dispatch: typeof dispatch }).dispatch = dispatch;

      await expect(repository.getOwnerBookings()).resolves.toEqual(
        expect.arrayContaining([
          expect.objectContaining({
            id: 'parking-1-pending',
            renterName: 'Fetched renter-1',
            status: 'pending',
          }),
          expect.objectContaining({
            id: 'parking-1-confirmed',
            renterName: 'Renter Name',
            status: 'confirmed',
          }),
          expect.objectContaining({
            id: 'parking-1-completed-by-time',
            renterName: 'Unknown',
            status: 'completed',
          }),
          expect.objectContaining({ id: 'parking-1-completed', status: 'completed' }),
          expect.objectContaining({ id: 'parking-1-cancelled', status: 'canceled' }),
          expect.objectContaining({ id: 'parking-1-rejected', status: 'rejected' }),
        ]),
      );

      mockCurrentUserId = null;
      await expect(repository.getOwnerBookings()).resolves.toEqual([]);

      mockCurrentUserId = 'user-1';
      dispatch.mockResolvedValueOnce({ data: [] });
      await expect(repository.getOwnerBookings()).resolves.toEqual([]);

      dispatch.mockResolvedValueOnce({ error: { status: 500 } });
      await expect(repository.getOwnerBookings()).resolves.toEqual([]);

      dispatch.mockResolvedValueOnce({ data: undefined });
      await expect(repository.getOwnerBookings()).resolves.toEqual([]);

      dispatch.mockResolvedValueOnce({ data: [{ id: 'parking-1' }] });
      (
        repository as unknown as {
          fetchParkingBookings: (parkingId: string) => Promise<RawBackendBooking[]>;
        }
      ).fetchParkingBookings = jest.fn(async () => []);
      await expect(repository.getOwnerBookings()).resolves.toEqual([]);
    } finally {
      jest.useRealTimers();
    }
  });

  it('confirms and rejects owner bookings through RTK Query and surfaces errors', async () => {
    const action = { type: 'changeBookingStatus' };
    const initiateSpy = jest
      .spyOn(bookingApi.endpoints.changeBookingStatus, 'initiate')
      .mockReturnValue(action as never);
    const dispatch = dispatchMock(async () => ({}));
    const repository = new HttpBookingRepository(dispatch as never);

    await expect(repository.confirmBooking('booking-1')).resolves.toBeUndefined();
    expect(initiateSpy).toHaveBeenLastCalledWith({ bookingId: 'booking-1', status: 'active' });

    await expect(repository.rejectBooking('booking-2')).resolves.toBeUndefined();
    expect(initiateSpy).toHaveBeenLastCalledWith({ bookingId: 'booking-2', status: 'rejected' });

    dispatch.mockResolvedValueOnce({
      error: { status: 500, data: { message: 'No confirm' } },
    });
    await expect(repository.confirmBooking('booking-3')).rejects.toThrow('No confirm');

    dispatch.mockResolvedValueOnce({
      error: { status: 500, data: { message: 'No reject' } },
    });
    await expect(repository.rejectBooking('booking-4')).rejects.toThrow('No reject');
  });

  it('prefers the active booking that ends first and keeps later active bookings in the lower list', async () => {
    jest.useFakeTimers();
    jest.setSystemTime(new Date('2026-05-03T11:00:00.000Z'));

    try {
      const repository = new HttpBookingRepository(jest.fn() as never);

      (
        repository as unknown as {
          fetchAllUserBookings: () => Promise<RawBackendBooking[]>;
        }
      ).fetchAllUserBookings = jest.fn().mockResolvedValue([
        booking({
          id: 'active-long',
          parking_id: 'parking-long',
          status: 'active',
          start_time: '2026-05-03T06:00:00.000Z',
          end_time: '2026-12-03T11:00:00.000Z',
          total_price: 1200,
        }),
        booking({
          id: 'active-middle',
          parking_id: 'parking-middle',
          status: 'active',
          start_time: '2026-05-03T09:00:00.000Z',
          end_time: '2026-05-03T12:00:00.000Z',
          total_price: 36,
        }),
        booking({
          id: 'active-soon',
          parking_id: 'parking-soon',
          status: 'active',
          start_time: '2026-05-03T09:00:00.000Z',
          end_time: '2026-05-03T11:30:00.000Z',
          total_price: 24,
        }),
        booking({
          id: 'confirmed-next',
          parking_id: 'parking-next',
          status: 'active',
          start_time: '2026-05-03T13:00:00.000Z',
          end_time: '2026-05-03T14:00:00.000Z',
          total_price: 18,
        }),
      ]);

      (
        repository as unknown as {
          fetchParkingDetails: (parkingId: string) => Promise<ParkingSpotDetail>;
        }
      ).fetchParkingDetails = jest.fn(async (parkingId: string) => parking(parkingId));

      const active = await repository.getActiveBooking();
      const upcoming = await repository.getUpcomingBookings();

      expect(active?.id).toBe('active-soon');
      expect(upcoming.map(({ id, status }) => ({ id, status }))).toEqual([
        { id: 'active-middle', status: 'active' },
        { id: 'active-long', status: 'active' },
        { id: 'confirmed-next', status: 'confirmed' },
      ]);
    } finally {
      jest.useRealTimers();
    }
  });
});
