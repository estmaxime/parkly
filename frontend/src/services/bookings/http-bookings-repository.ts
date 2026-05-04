import type { ParkingSpotDetail } from '@/services/parking/types';
import { extractApiErrorMessage } from '@/services/utils';
import { bookingApi, type RawBackendBooking } from '@/store/api/booking-api';
import { parkingApi } from '@/store/api/parking-api';
import { profileApi } from '@/store/api/profile-api';
import type { AppDispatch } from '@/store/store';

import type {
  ActiveBooking,
  BookingDetails,
  BookingRepository,
  OwnerBooking,
  OwnerBookingStatus,
  PastBooking,
  PastBookingStatus,
  UpcomingBooking,
  UpcomingBookingStatus,
} from './types';

function loadCurrentUserId(): string | null {
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const { store } = require('@/store/store') as typeof import('@/store/store');
  const state = store.getState() as { auth?: { user?: { id?: string } | null } };
  return state.auth?.user?.id ?? null;
}

export function classifyBooking(b: RawBackendBooking, now: Date): 'active' | 'upcoming' | 'past' {
  const start = new Date(b.start_time);
  const end = new Date(b.end_time);
  const status = b.status.toLowerCase();

  if (status === 'cancelled' || status === 'canceled' || status === 'rejected') return 'past';
  if (status === 'completed') return 'past';

  if (status === 'active') {
    if (end < now) return 'past';
    if (start <= now) return 'active';
    return 'upcoming';
  }

  // Pending means awaiting owner approval, not accepted.
  if (status === 'pending') {
    if (end < now) return 'past';
    return 'upcoming';
  }

  if (Number.isFinite(start.getTime()) && Number.isFinite(end.getTime())) {
    if (end < now) return 'past';
    if (start > now) return 'upcoming';
    return 'active';
  }

  return 'past';
}

function classifyOwnerBooking(b: RawBackendBooking, now: Date): OwnerBookingStatus {
  const status = b.status.toLowerCase();

  if (status === 'rejected') {
    return 'rejected';
  }

  if (status === 'cancelled' || status === 'canceled') {
    return 'canceled';
  }

  if (status === 'completed') return 'completed';
  if (new Date(b.end_time) < now) return 'completed';
  if (status === 'pending') return 'pending';
  return 'confirmed';
}

export function mapBackendUpcomingStatus(
  status: RawBackendBooking['status'],
): UpcomingBookingStatus {
  return status.toLowerCase() === 'pending' ? 'pending' : 'confirmed';
}

function resolveCoordinate(
  bookingCoordinate: number | null | undefined,
  parkingCoordinate: number | null | undefined,
): number | null {
  if (
    typeof bookingCoordinate === 'number' &&
    Number.isFinite(bookingCoordinate) &&
    bookingCoordinate !== 0
  ) {
    return bookingCoordinate;
  }

  if (typeof parkingCoordinate === 'number' && Number.isFinite(parkingCoordinate)) {
    return parkingCoordinate;
  }

  if (typeof bookingCoordinate === 'number' && Number.isFinite(bookingCoordinate)) {
    return bookingCoordinate;
  }

  return null;
}

function mapBookingDetails(
  raw: RawBackendBooking,
  parking: ParkingSpotDetail | null,
): BookingDetails {
  return {
    id: raw.id,
    parkingId: raw.parking_id,
    parkingTitle: parking?.title ?? 'Parking spot',
    addressShort: parking?.addressShort ?? '',
    addressFull: parking?.addressFull ?? parking?.addressShort ?? '',
    accessInstructions: parking?.description || 'Host will share access details after booking.',
    entryCode: raw.entry_code ?? '',
    status: raw.status,
    startTime: raw.start_time,
    endTime: raw.end_time,
    totalPrice: raw.total_price,
    latitude: resolveCoordinate(raw.latitude, parking?.latitude),
    longitude: resolveCoordinate(raw.longitude, parking?.longitude),
    thumbnailUrl: parking?.photoUrls[0] ?? null,
    hostId: parking?.owner.id ?? null,
    hostName: parking?.owner.name ?? 'Host',
    hostAvatarUrl: parking?.owner.avatarUrl ?? null,
    hostIsOnline: parking?.owner.isOnline ?? false,
    hostStatusLabel: parking?.owner.statusLabel ?? 'Host',
    distanceMeters: parking?.distanceMeters ?? 0,
  };
}

export class HttpBookingRepository implements BookingRepository {
  constructor(private readonly dispatch: AppDispatch) {}

  // Helpers

  private async fetchAllUserBookings(): Promise<RawBackendBooking[]> {
    const userId = loadCurrentUserId();
    if (!userId) return [];

    const result = await this.dispatch(
      bookingApi.endpoints.getBookingsByUserId.initiate(
        { userId },
        { forceRefetch: true, subscribe: false },
      ),
    );

    if ('error' in result) {
      throw new Error(extractApiErrorMessage(result.error, 'Failed to fetch bookings'));
    }

    return result.data ?? [];
  }

  private async fetchBookingById(bookingId: string): Promise<RawBackendBooking> {
    const result = await this.dispatch(
      bookingApi.endpoints.getBookingById.initiate(bookingId, {
        forceRefetch: true,
        subscribe: false,
      }),
    );

    if ('error' in result) {
      throw new Error(extractApiErrorMessage(result.error, 'Failed to fetch booking'));
    }

    if (!result.data) {
      throw new Error('Booking details are unavailable.');
    }

    return result.data;
  }

  // Uses { subscribe: false } so RTK Query caches but does not hold a subscription open.
  private async fetchParkingDetails(parkingId: string): Promise<ParkingSpotDetail | null> {
    try {
      const result = await this.dispatch(
        parkingApi.endpoints.getParkingSpotDetail.initiate(parkingId, { subscribe: false }),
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

  private async fetchParkingBookings(parkingId: string): Promise<RawBackendBooking[]> {
    try {
      const result = await this.dispatch(
        bookingApi.endpoints.getBookingsByParkingId.initiate({ parkingId }, { subscribe: false }),
      );
      return 'data' in result ? (result.data ?? []) : [];
    } catch {
      return [];
    }
  }

  private async fetchRenterName(userId: string): Promise<string> {
    try {
      const result = await this.dispatch(
        profileApi.endpoints.getProfile.initiate(userId, {
          forceRefetch: true,
        }),
      );

      if ('data' in result && result.data) {
        const full = `${result.data.firstname ?? ''} ${result.data.lastname ?? ''}`.trim();

        return full || result.data.email || 'Unknown';
      }

      return 'Unknown';
    } catch {
      return 'Unknown';
    }
  }

  // Public API

  async getBookingDetails(bookingId: string): Promise<BookingDetails> {
    const raw = await this.fetchBookingById(bookingId);
    const parking = await this.fetchParkingDetails(raw.parking_id);
    return mapBookingDetails(raw, parking);
  }

  async getActiveBooking(): Promise<ActiveBooking | null> {
    const now = new Date();
    const bookings = await this.fetchAllUserBookings();
    const raw = bookings.find((b) => classifyBooking(b, now) === 'active') ?? null;
    if (!raw) return null;

    // The booking endpoint already returns entry_code, latitude, longitude.
    // We still fetch parking details for title, address and thumbnail.
    const parking = await this.fetchParkingDetails(raw.parking_id);

    return {
      id: raw.id,
      parkingId: raw.parking_id,
      parkingTitle: parking?.title ?? 'Parking spot',
      addressShort: parking?.addressShort ?? '',
      addressDetail: '',
      entryCode: raw.entry_code ?? '',
      endTime: raw.end_time,
      latitude: resolveCoordinate(raw.latitude, parking?.latitude),
      longitude: resolveCoordinate(raw.longitude, parking?.longitude),
      thumbnailUrl: parking?.photoUrls[0] ?? null,
      hostId: parking?.owner.id ?? null,
      hostName: parking?.owner.name ?? 'Host',
      hostAvatarUrl: parking?.owner.avatarUrl ?? null,
      hostIsOnline: parking?.owner.isOnline ?? false,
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
          status: mapBackendUpcomingStatus(b.status),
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
        const rawStatus = b.status.toLowerCase();
        const status: PastBookingStatus =
          rawStatus === 'rejected'
            ? 'rejected'
            : rawStatus === 'cancelled' || rawStatus === 'canceled'
              ? 'canceled'
              : 'completed';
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

  async getOwnerBookings(): Promise<OwnerBooking[]> {
    const ownerId = loadCurrentUserId();
    if (!ownerId) return [];

    const spotsResult = await this.dispatch(
      parkingApi.endpoints.listOwnerParkingSpots.initiate({ ownerId }, { subscribe: false }),
    );
    const spots = 'data' in spotsResult ? (spotsResult.data ?? []) : [];
    if (spots.length === 0) return [];

    // Fetch all bookings per parking spot and the parking detail map in parallel.
    const [allBookingsByParking, parkingMap] = await Promise.all([
      Promise.all(
        spots.map((s) =>
          this.fetchParkingBookings(s.id).then((b) => ({ parkingId: s.id, bookings: b })),
        ),
      ),
      this.fetchParkingMap(spots.map((s) => s.id)),
    ]);

    const allRaw = allBookingsByParking.flatMap(({ parkingId, bookings }) =>
      bookings.map((b) => ({ ...b, _parkingId: parkingId })),
    );
    if (allRaw.length === 0) return [];

    // Fetch renter display names in parallel (one request per unique user).
    const uniqueUserIds = [
      ...new Set(
        allRaw
          .filter((b) => !b.renter_name || b.renter_name.trim().length === 0)
          .map((b) => b.user_id),
      ),
    ];
    const renterNames: Record<string, string> = {};
    await Promise.all(
      uniqueUserIds.map(async (userId) => {
        renterNames[userId] = await this.fetchRenterName(userId);
      }),
    );

    const now = new Date();
    return allRaw.map((b) => {
      const parking = parkingMap[b._parkingId];
      return {
        id: b.id,
        parkingId: b._parkingId,
        parkingTitle: parking?.title ?? 'Parking spot',
        renterId: b.user_id,
        thumbnailUrl: parking?.photoUrls[0] ?? null,
        renterName: b.renter_name?.trim() || renterNames[b.user_id] || 'Unknown',
        startTime: b.start_time,
        endTime: b.end_time,
        price: b.total_price,
        status: classifyOwnerBooking(b, now),
      };
    });
  }

  async confirmBooking(bookingId: string): Promise<void> {
    const result = await this.dispatch(
      bookingApi.endpoints.changeBookingStatus.initiate({ bookingId, status: 'active' }),
    );
    if ('error' in result) {
      throw new Error(extractApiErrorMessage(result.error, 'Failed to confirm booking'));
    }
  }

  async rejectBooking(bookingId: string): Promise<void> {
    const result = await this.dispatch(
      bookingApi.endpoints.changeBookingStatus.initiate({ bookingId, status: 'rejected' }),
    );
    if ('error' in result) {
      throw new Error(extractApiErrorMessage(result.error, 'Failed to reject booking'));
    }
  }
}
