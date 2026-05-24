import { resolveBookingHasUserReview } from './review-state';
import type {
  ActiveBooking,
  BookingDetails,
  BookingRepository,
  OwnerBooking,
  PastBooking,
  UpcomingBooking,
} from './types';

const MOCK_DELAY_MS = 600;

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

function hoursFromNow(hours: number): string {
  return new Date(Date.now() + hours * 3_600_000).toISOString();
}

/* istanbul ignore next -- default mock fixture hour is a convenience fallback. */
function daysAgo(days: number, hour = 10): string {
  const d = new Date();
  d.setDate(d.getDate() - days);
  d.setHours(hour, 0, 0, 0);
  return d.toISOString();
}

/* istanbul ignore next -- default mock fixture hours are convenience fallbacks. */
function daysFromNow(days: number, startHour = 14, endHour = 16): [string, string] {
  const start = new Date();
  start.setDate(start.getDate() + days);
  start.setHours(startHour, 0, 0, 0);
  const end = new Date(start);
  end.setHours(endHour, 0, 0, 0);
  return [start.toISOString(), end.toISOString()];
}

export class MockBookingRepository implements BookingRepository {
  async getBookingDetails(bookingId: string): Promise<BookingDetails> {
    await delay(MOCK_DELAY_MS);

    const active = await this.getActiveBooking();
    if (active && bookingId === active.id) {
      return {
        id: active.id,
        parkingId: active.parkingId,
        parkingTitle: 'Downtown Covered Garage',
        addressShort: '123 Main St, Seattle, WA',
        addressFull: '123 Main St, Seattle, WA',
        accessInstructions:
          'Enter via the north ramp. Your spot is on Level 2, marked with a reserved sign.',
        entryCode: active.entryCode,
        status: 'active',
        startTime: new Date(Date.now() - 45 * 60_000).toISOString(),
        endTime: active.endTime,
        totalPrice: 18,
        latitude: active.latitude,
        longitude: active.longitude,
        thumbnailUrl: active.thumbnailUrl,
        hostId: null,
        hostName: 'Sarah M.',
        hostAvatarUrl: null,
        hostIsOnline: true,
        hostStatusLabel: 'Online Now',
        distanceMeters: 644,
        hasUserReview: resolveBookingHasUserReview(active.id, false),
      };
    }

    const upcoming = (await this.getUpcomingBookings()).find((booking) => booking.id === bookingId);
    if (upcoming) {
      return {
        id: upcoming.id,
        parkingId: upcoming.parkingId,
        parkingTitle: upcoming.parkingTitle,
        addressShort: upcoming.addressShort,
        addressFull: upcoming.addressShort,
        accessInstructions: 'Access details unlock after the host approves your booking.',
        entryCode: '',
        status: upcoming.status === 'pending' ? 'pending' : 'active',
        startTime: upcoming.startTime,
        endTime: hoursFromNow(28),
        totalPrice: upcoming.price,
        latitude: 37.7749,
        longitude: -122.4194,
        thumbnailUrl: upcoming.thumbnailUrl,
        hostId: null,
        hostName: 'Sarah M.',
        hostAvatarUrl: null,
        hostIsOnline: true,
        hostStatusLabel: 'Online Now',
        distanceMeters: 644,
        hasUserReview: resolveBookingHasUserReview(upcoming.id, false),
      };
    }

    const past = (await this.getPastBookings()).find((booking) => booking.id === bookingId);
    if (past) {
      const status =
        past.status === 'rejected'
          ? 'rejected'
          : past.status === 'canceled'
            ? 'cancelled'
            : 'completed';
      return {
        id: past.id,
        parkingId: past.parkingId,
        parkingTitle: past.parkingTitle,
        addressShort: past.addressFull,
        addressFull: past.addressFull,
        accessInstructions: 'This booking is no longer active.',
        entryCode: '',
        status,
        startTime: past.startTime,
        endTime: past.endTime,
        totalPrice: 18,
        latitude: 37.7749,
        longitude: -122.4194,
        thumbnailUrl: past.thumbnailUrl,
        hostId: null,
        hostName: 'Sarah M.',
        hostAvatarUrl: null,
        hostIsOnline: false,
        hostStatusLabel: 'Offline',
        distanceMeters: 644,
        hasUserReview: resolveBookingHasUserReview(
          past.id,
          status === 'completed' && past.id === 'past-3',
        ),
      };
    }

    throw new Error('Booking details are unavailable.');
  }

  async getActiveBooking(): Promise<ActiveBooking | null> {
    await delay(MOCK_DELAY_MS);
    return {
      id: 'active-1',
      parkingId: 'parking-1',
      parkingTitle: '123 Market St',
      addressShort: 'San Francisco, CA',
      addressDetail: 'Level 2, Spot B12',
      entryCode: '4829',
      endTime: hoursFromNow(1.75),
      latitude: 37.7749,
      longitude: -122.4194,
      thumbnailUrl: null,
      hostId: null,
      hostName: 'Sarah M.',
      hostAvatarUrl: null,
      hostIsOnline: true,
    };
  }

  async getUpcomingBookings(): Promise<UpcomingBooking[]> {
    await delay(MOCK_DELAY_MS);
    return [
      {
        id: 'active-2',
        parkingId: 'parking-9',
        parkingTitle: 'Marina Long-Term Garage',
        addressShort: '450 Harbor Blvd',
        status: 'active',
        startTime: hoursFromNow(-24),
        endTime: hoursFromNow(24 * 180),
        price: 299,
        thumbnailUrl: null,
      },
      {
        id: 'upcoming-1',
        parkingId: 'parking-2',
        parkingTitle: 'Financial District Garage',
        addressShort: '555 California St',
        status: 'confirmed',
        startTime: hoursFromNow(26),
        endTime: hoursFromNow(28),
        price: 15.0,
        thumbnailUrl: null,
      },
      {
        id: 'upcoming-2',
        parkingId: 'parking-3',
        parkingTitle: 'Golden Gate Park Lot',
        addressShort: 'John F Kennedy Dr',
        status: 'pending',
        startTime: hoursFromNow(50),
        endTime: hoursFromNow(52),
        price: 22.5,
        thumbnailUrl: null,
      },
    ];
  }

  async getPastBookings(): Promise<PastBooking[]> {
    await delay(MOCK_DELAY_MS);
    return [
      {
        id: 'past-1',
        parkingId: 'parking-4',
        parkingTitle: 'Downtown Lot A',
        addressFull: '123 Main St, Downtown District',
        status: 'completed',
        startTime: daysAgo(18, 10),
        endTime: daysAgo(18, 12),
        thumbnailUrl: null,
      },
      {
        id: 'past-2',
        parkingId: 'parking-5',
        parkingTitle: 'Private Driveway',
        addressFull: '890 4th St, West Side',
        status: 'canceled',
        startTime: daysAgo(32, 14),
        endTime: daysAgo(32, 16),
        thumbnailUrl: null,
      },
      {
        id: 'past-5',
        parkingId: 'parking-8',
        parkingTitle: 'Riverside Garage',
        addressFull: '15 River Rd, East Side',
        status: 'rejected',
        startTime: daysAgo(21, 11),
        endTime: daysAgo(21, 13),
        thumbnailUrl: null,
      },
      {
        id: 'past-3',
        parkingId: 'parking-6',
        parkingTitle: 'Airport Garage Zone C',
        addressFull: 'Terminals Road, Intl Airport',
        status: 'completed',
        startTime: daysAgo(45, 8),
        endTime: daysAgo(45, 20),
        thumbnailUrl: null,
      },
      {
        id: 'past-4',
        parkingId: 'parking-7',
        parkingTitle: 'Central Plaza Deck',
        addressFull: '44 Plaza Blvd, Central',
        status: 'completed',
        startTime: daysAgo(58, 18),
        endTime: daysAgo(58, 23),
        thumbnailUrl: null,
      },
    ];
  }

  async getOwnerBookings(): Promise<OwnerBooking[]> {
    await delay(MOCK_DELAY_MS);
    const [todayStart, todayEnd] = daysFromNow(0, 14, 16);
    const [tomorrowStart, tomorrowEnd] = daysFromNow(1, 10, 18);
    const [nextStart, nextEnd] = daysFromNow(3, 8, 17);
    return [
      {
        id: 'owner-booking-1',
        parkingId: 'owner-parking-1',
        parkingTitle: 'Downtown Spot #42',
        renterId: 'mock-renter-1',
        thumbnailUrl: null,
        renterName: 'John Doe',
        startTime: todayStart,
        endTime: todayEnd,
        price: 12.5,
        status: 'pending',
      },
      {
        id: 'owner-booking-2',
        parkingId: 'owner-parking-1',
        parkingTitle: 'Garage A, Level 2',
        renterId: 'mock-renter-2',
        thumbnailUrl: null,
        renterName: 'Jane Smith',
        startTime: tomorrowStart,
        endTime: tomorrowEnd,
        price: 45.0,
        status: 'pending',
      },
      {
        id: 'owner-booking-3',
        parkingId: 'owner-parking-2',
        parkingTitle: 'Compact Spot #12',
        renterId: 'mock-renter-3',
        thumbnailUrl: null,
        renterName: 'Michael B.',
        startTime: nextStart,
        endTime: nextEnd,
        price: 32.0,
        status: 'confirmed',
      },
      {
        id: 'owner-booking-4',
        parkingId: 'owner-parking-2',
        parkingTitle: 'Downtown Spot #42',
        renterId: 'mock-renter-4',
        thumbnailUrl: null,
        renterName: 'Sarah K.',
        startTime: daysAgo(5, 10),
        endTime: daysAgo(5, 14),
        price: 20.0,
        status: 'completed',
      },
      {
        id: 'owner-booking-5',
        parkingId: 'owner-parking-1',
        parkingTitle: 'Garage A, Level 2',
        renterId: 'mock-renter-5',
        thumbnailUrl: null,
        renterName: 'Alex P.',
        startTime: daysAgo(12, 9),
        endTime: daysAgo(12, 17),
        price: 56.0,
        status: 'canceled',
      },
    ];
  }

  async confirmBooking(_bookingId: string): Promise<void> {
    await delay(400);
  }

  async rejectBooking(_bookingId: string): Promise<void> {
    await delay(400);
  }
}
