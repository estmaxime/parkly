import type { ActiveBooking, BookingRepository, PastBooking, UpcomingBooking } from './types';

const MOCK_DELAY_MS = 600;

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

function hoursFromNow(hours: number): string {
  return new Date(Date.now() + hours * 3_600_000).toISOString();
}

function daysAgo(days: number, hour = 10): string {
  const d = new Date();
  d.setDate(d.getDate() - days);
  d.setHours(hour, 0, 0, 0);
  return d.toISOString();
}

export class MockBookingRepository implements BookingRepository {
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
    };
  }

  async getUpcomingBookings(): Promise<UpcomingBooking[]> {
    await delay(MOCK_DELAY_MS);
    return [
      {
        id: 'upcoming-1',
        parkingId: 'parking-2',
        parkingTitle: 'Financial District Garage',
        addressShort: '555 California St',
        status: 'confirmed',
        startTime: hoursFromNow(26),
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
}
