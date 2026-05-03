import {
  bookingDurationMeetsMinimum,
  getMinimumBookingDurationMinutes,
} from '@/utils/booking-flow';

describe('booking flow duration rules', () => {
  it('rounds owner minimum duration up to the booking slot size', () => {
    expect(getMinimumBookingDurationMinutes(1)).toBe(60);
    expect(getMinimumBookingDurationMinutes(1.25)).toBe(90);
    expect(getMinimumBookingDurationMinutes(undefined)).toBe(0);
  });

  it('rejects bookings shorter than the owner minimum duration', () => {
    const start = new Date('2026-05-03T10:00:00.000Z');
    const thirtyMinutes = new Date('2026-05-03T10:30:00.000Z');
    const oneHour = new Date('2026-05-03T11:00:00.000Z');

    expect(bookingDurationMeetsMinimum(start, thirtyMinutes, 1)).toBe(false);
    expect(bookingDurationMeetsMinimum(start, oneHour, 1)).toBe(true);
  });
});
