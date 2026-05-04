import {
  classifyBooking,
  HttpBookingRepository,
  mapBackendUpcomingStatus,
} from '@/services/bookings/http-bookings-repository';
import type { ParkingSpotDetail } from '@/services/parking/types';
import type { RawBackendBooking } from '@/store/api/booking-api';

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

describe('HTTP bookings repository booking status mapping', () => {
  const now = new Date('2026-05-03T11:00:00.000Z');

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
        { id: 'active-long', status: 'active' },
        { id: 'confirmed-next', status: 'confirmed' },
      ]);
    } finally {
      jest.useRealTimers();
    }
  });
});
