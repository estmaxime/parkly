import type { BookingDetails } from '@/services/bookings';
import type { EffectiveStatus } from '@/types/booking-details';
import {
  formatBookingDateTime,
  formatBookingWindow,
  getAccessCopy,
  getEffectiveStatus,
  getPrimaryAction,
  getStatusMeta,
  getTimerDisplay,
  hasParkingCoordinate,
  normalizeStatus,
  secondsUntilTime,
  titleCaseStatus,
} from '@/utils/booking-details';

const NOW = new Date('2026-05-22T10:00:00.000Z').getTime();

const booking = (overrides: Partial<BookingDetails> = {}): BookingDetails => ({
  accessInstructions: 'Use the side gate',
  addressFull: 'Main St 1',
  addressShort: 'Main St',
  distanceMeters: 100,
  endTime: '2026-05-22T12:00:00.000Z',
  entryCode: ' 1234 ',
  hasUserReview: false,
  hostAvatarUrl: null,
  hostId: 'host-1',
  hostIsOnline: true,
  hostName: 'Host',
  hostStatusLabel: 'Online now',
  id: 'booking-1',
  latitude: 48.1486,
  longitude: 17.1077,
  parkingId: 'parking-1',
  parkingTitle: 'Garage',
  startTime: '2026-05-22T09:00:00.000Z',
  status: 'active',
  thumbnailUrl: null,
  totalPrice: 12,
  ...overrides,
});

describe('booking detail status helpers', () => {
  it('normalizes and title-cases status values', () => {
    expect(normalizeStatus('  ACTIVE_STATUS ')).toBe('active_status');
    expect(titleCaseStatus('active-status_value')).toBe('Active Status Value');
  });

  it.each([
    [booking({ status: 'rejected' }), 'rejected'],
    [booking({ status: 'cancelled' }), 'cancelled'],
    [booking({ status: 'canceled' }), 'cancelled'],
    [booking({ status: 'completed' }), 'completed'],
    [booking({ status: 'pending' }), 'pending'],
    [booking({ endTime: '2026-05-22T09:30:00.000Z', status: 'active' }), 'completed'],
    [booking({ startTime: '2026-05-22T10:30:00.000Z', status: 'active' }), 'confirmed'],
    [booking({ status: 'active' }), 'active'],
    [booking({ endTime: 'bad', startTime: 'bad', status: 'active' }), 'active'],
    [booking({ status: 'mystery' }), 'unknown'],
  ] satisfies [BookingDetails, EffectiveStatus][])(
    'gets effective status for %#',
    (value, status) => {
      expect(getEffectiveStatus(value, NOW)).toBe(status);
    },
  );

  it.each([
    ['active', 'Active'],
    ['confirmed', 'Confirmed'],
    ['pending', 'Pending'],
    ['completed', 'Completed'],
    ['cancelled', 'Canceled'],
    ['rejected', 'Rejected'],
  ] satisfies [EffectiveStatus, string][])('gets status metadata for %s', (status, label) => {
    expect(getStatusMeta(booking(), status)).toMatchObject({ label });
  });

  it('builds fallback metadata for unknown statuses', () => {
    expect(getStatusMeta(booking({ status: 'owner-review' }), 'unknown')).toMatchObject({
      icon: 'alert-circle',
      label: 'Owner Review',
    });
    expect(getStatusMeta(booking({ status: '   ' }), 'unknown')).toMatchObject({
      label: 'Unknown',
    });
  });
});

describe('booking detail time helpers', () => {
  it('formats dates, windows, and remaining seconds', () => {
    expect(secondsUntilTime(NOW + 12_345, NOW)).toBe(12);
    expect(secondsUntilTime(NOW - 1, NOW)).toBe(0);
    expect(formatBookingDateTime('bad')).toBe('Unavailable');
    expect(formatBookingDateTime('2026-05-22T10:00:00.000Z')).toContain('May');
    expect(formatBookingWindow('bad', '2026-05-22T10:00:00.000Z')).toContain('Unavailable');
  });

  it.each([
    [
      booking({ endTime: '2026-05-22T10:01:01.000Z', status: 'active' }),
      'active',
      { isCountdown: true, label: 'Remaining Time', value: '00:01:01' },
    ],
    [
      booking({ startTime: '2026-05-22T10:30:00.000Z', status: 'active' }),
      'confirmed',
      { isCountdown: true, label: 'Starts In', value: '00:30:00' },
    ],
    [
      booking({ startTime: '2026-05-22T10:15:00.000Z', status: 'pending' }),
      'pending',
      { isCountdown: true, label: 'Awaiting Approval', value: '00:15:00' },
    ],
    [
      booking({ startTime: '2026-05-22T09:00:00.000Z', status: 'pending' }),
      'pending',
      { isCountdown: false, label: 'Awaiting Approval', value: 'Pending' },
    ],
    [
      booking({ endTime: '2026-05-22T09:00:00.000Z', status: 'completed' }),
      'completed',
      { isCountdown: false, label: 'Completed Booking' },
    ],
    [
      booking({ startTime: '2026-05-22T09:00:00.000Z', status: 'cancelled' }),
      'cancelled',
      { isCountdown: false, label: 'Canceled Booking' },
    ],
    [
      booking({ startTime: '2026-05-22T09:00:00.000Z', status: 'rejected' }),
      'rejected',
      { isCountdown: false, label: 'Rejected Booking' },
    ],
    [
      booking({ endTime: 'bad', startTime: 'bad', status: 'active' }),
      'active',
      { isCountdown: false, label: 'Booking Window', value: 'Unavailable' },
    ],
  ] satisfies [BookingDetails, EffectiveStatus, Partial<ReturnType<typeof getTimerDisplay>>][])(
    'gets timer display for %#',
    (value, status, expected) => {
      expect(getTimerDisplay(value, status, NOW)).toMatchObject(expected);
    },
  );
});

describe('booking detail access and actions', () => {
  it('detects valid and invalid parking coordinates', () => {
    expect(hasParkingCoordinate(booking())).toBe(true);
    expect(hasParkingCoordinate(booking({ latitude: null }))).toBe(false);
    expect(hasParkingCoordinate(booking({ latitude: Number.NaN }))).toBe(false);
    expect(hasParkingCoordinate(booking({ latitude: 91 }))).toBe(false);
    expect(hasParkingCoordinate(booking({ longitude: null }))).toBe(false);
    expect(hasParkingCoordinate(booking({ longitude: Number.NaN }))).toBe(false);
    expect(hasParkingCoordinate(booking({ longitude: 181 }))).toBe(false);
  });

  it.each([
    ['active', { code: '1234', title: 'Park in assigned space' }],
    ['pending', { code: '----', title: 'Pending approval' }],
    ['confirmed', { code: '----', title: 'Confirmed booking' }],
    ['completed', { code: '----', title: 'Booking completed' }],
    ['cancelled', { code: '----', title: 'Booking canceled' }],
    ['rejected', { code: '----', title: 'Booking rejected' }],
    ['unknown', { code: '1234', title: 'Booking details' }],
  ] satisfies [EffectiveStatus, Partial<ReturnType<typeof getAccessCopy>>][])(
    'gets access copy for %s',
    (status, expected) => {
      expect(getAccessCopy(booking(), status)).toMatchObject(expected);
    },
  );

  it('falls back when an access code is blank', () => {
    expect(getAccessCopy(booking({ entryCode: '   ' }), 'active').code).toBe('----');
    expect(getAccessCopy(booking({ entryCode: '   ' }), 'unknown').code).toBe('----');
  });

  it.each([
    ['active', false, { label: 'End Booking', mode: 'complete' }],
    ['pending', false, { label: 'Cancel Booking', mode: 'cancel' }],
    ['confirmed', false, { label: 'Cancel Booking', mode: 'cancel' }],
    ['completed', false, { label: 'Leave a Review', mode: 'review' }],
    ['completed', true, null],
    ['cancelled', false, null],
  ] satisfies [
    EffectiveStatus,
    boolean,
    Partial<NonNullable<ReturnType<typeof getPrimaryAction>>> | null,
  ][])('gets primary action for %s with review=%s', (status, hasUserReview, expected) => {
    expect(getPrimaryAction(booking({ hasUserReview }), status)).toEqual(
      expected === null ? null : expect.objectContaining(expected),
    );
  });
});
