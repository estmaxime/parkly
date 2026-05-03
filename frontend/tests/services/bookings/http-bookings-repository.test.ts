import {
  classifyBooking,
  mapBackendUpcomingStatus,
} from '@/services/bookings/http-bookings-repository';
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
});
