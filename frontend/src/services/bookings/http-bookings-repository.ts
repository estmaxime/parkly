import type { ParkingSpotDetail } from '@/services/parking/types';
import { extractApiErrorMessage } from '@/services/utils';
import { bookingApi, type RawBackendBooking } from '@/store/api/booking-api';
import { parkingApi } from '@/store/api/parking-api';
import type { AppDispatch } from '@/store/store';

import type {
  ActiveBooking,
  BookingRepository,
  PastBooking,
  PastBookingStatus,
  UpcomingBooking,
} from './types';

function loadCurrentUserId(): string | null {
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const { store } = require('@/store/store') as typeof import('@/store/store');
  const state = store.getState() as { auth?: { user?: { id?: string } | null } };
  return state.auth?.user?.id ?? null;
}

// A booking is "active" if the backend says so, or if it's pending but the
// session has started and not yet ended (handles stale backend status).
function classifyBooking(b: RawBackendBooking, now: Date): 'active' | 'upcoming' | 'past' {
  const start = new Date(b.start_time);
  const end = new Date(b.end_time);

  if (b.status === 'cancelled') return 'past';
  if (b.status === 'completed') return 'past';

  if (b.status === 'active') {
    return end < now ? 'past' : 'active';
  }

  // pending: determine by time
  if (b.status === 'pending') {
    if (end < now) return 'past';
    if (start <= now) return 'active';
    return 'upcoming';
  }

  return 'past';
}

export class HttpBookingRepository implements BookingRepository {
  constructor(private readonly dispatch: AppDispatch) {}

  private async fetchAllUserBookings(): Promise<RawBackendBooking[]> {
    const userId = loadCurrentUserId();
    if (!userId) return [];

    const result = await this.dispatch(
      bookingApi.endpoints.getBookingsByUserId.initiate({ userId }, { subscribe: false }),
    );

    if ('error' in result) {
      throw new Error(extractApiErrorMessage(result.error, 'Failed to fetch bookings'));
    }

    return result.data ?? [];
  }

  private async fetchParkingDetails(parkingId: string): Promise<ParkingSpotDetail | null> {
    try {
      const result = await this.dispatch(
        parkingApi.endpoints.getParkingSpotDetail.initiate(parkingId),
      );
      return 'data' in result ? (result.data ?? null) : null;
    } catch {
      return null;
    }
  }

  private async fetchParkingMap(
    parkingIds: string[],
  ): Promise<Record<string, ParkingSpotDetail | null>> {
    const unique = [...new Set(parkingIds)];
    const entries = await Promise.all(
      unique.map(async (id) => [id, await this.fetchParkingDetails(id)] as const),
    );
    return Object.fromEntries(entries);
  }

  async getActiveBooking(): Promise<ActiveBooking | null> {
    const now = new Date();
    const bookings = await this.fetchAllUserBookings();
    const raw = bookings.find((b) => classifyBooking(b, now) === 'active') ?? null;
    if (!raw) return null;

    const parking = await this.fetchParkingDetails(raw.parking_id);

    return {
      id: raw.id,
      parkingId: raw.parking_id,
      parkingTitle: parking?.title ?? 'Parking spot',
      addressShort: parking?.addressShort ?? '',
      addressDetail: '',
      entryCode: '',
      endTime: raw.end_time,
      latitude: parking?.latitude ?? null,
      longitude: parking?.longitude ?? null,
      thumbnailUrl: parking?.photoUrls[0] ?? null,
    };
  }

  async getUpcomingBookings(): Promise<UpcomingBooking[]> {
    const now = new Date();
    const bookings = await this.fetchAllUserBookings();
    const upcoming = bookings.filter((b) => classifyBooking(b, now) === 'upcoming');
    if (upcoming.length === 0) return [];

    const parkingMap = await this.fetchParkingMap(upcoming.map((b) => b.parking_id));

    return upcoming
      .sort((a, b) => new Date(a.start_time).getTime() - new Date(b.start_time).getTime())
      .map((b) => {
        const parking = parkingMap[b.parking_id];
        return {
          id: b.id,
          parkingId: b.parking_id,
          parkingTitle: parking?.title ?? 'Parking spot',
          addressShort: parking?.addressShort ?? '',
          // Backend 'pending' means the booking is confirmed and awaiting start time.
          // There is no manual owner-approval step, so we surface it as confirmed.
          status: 'confirmed' as const,
          startTime: b.start_time,
          price: b.total_price,
          thumbnailUrl: parking?.photoUrls[0] ?? null,
        };
      });
  }

  async getPastBookings(): Promise<PastBooking[]> {
    const now = new Date();
    const bookings = await this.fetchAllUserBookings();
    const past = bookings.filter((b) => classifyBooking(b, now) === 'past');
    if (past.length === 0) return [];

    const parkingMap = await this.fetchParkingMap(past.map((b) => b.parking_id));

    return past
      .sort((a, b) => new Date(b.start_time).getTime() - new Date(a.start_time).getTime())
      .map((b) => {
        const parking = parkingMap[b.parking_id];
        const status: PastBookingStatus = b.status === 'cancelled' ? 'canceled' : 'completed';
        return {
          id: b.id,
          parkingId: b.parking_id,
          parkingTitle: parking?.title ?? 'Parking spot',
          addressFull: parking?.addressFull ?? parking?.addressShort ?? '',
          status,
          startTime: b.start_time,
          endTime: b.end_time,
          thumbnailUrl: parking?.photoUrls[0] ?? null,
        };
      });
  }
}
