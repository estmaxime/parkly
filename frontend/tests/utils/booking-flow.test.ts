import {
  addDays,
  bookingDurationMeetsMinimum,
  bookingOverlapsWindow,
  bookingWindowIsUnavailable,
  buildBookingDateOptions,
  buildLocalDateTime,
  dateKey,
  formatBackendTimestamp,
  formatBookingDateOptionLabel,
  formatDurationLabel,
  formatFullDateLabel,
  formatTimeRange,
  getEarliestSelectableStartMinutes,
  getMinimumBookingDurationMinutes,
  isSameLocalDay,
  minutesToTimeLabel,
  parseBackendTimestamp,
  readRouteNumberParam,
  readRouteStringParam,
  roundDateUpToBookingSlotMinutes,
  startOfLocalDay,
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
    expect(bookingDurationMeetsMinimum(start, thirtyMinutes, undefined)).toBe(true);
  });
});

describe('booking flow route params', () => {
  it('reads string and number params from route values', () => {
    expect(readRouteStringParam(['parking-1', 'parking-2'])).toBe('parking-1');
    expect(readRouteStringParam('parking-1')).toBe('parking-1');
    expect(readRouteNumberParam(['42'])).toBe(42);
    expect(readRouteNumberParam('nope')).toBeUndefined();
  });
});

describe('booking flow date helpers', () => {
  const today = new Date(2026, 4, 22, 10, 10);

  it('normalizes local days and date keys', () => {
    const start = startOfLocalDay(today);

    expect(start.getHours()).toBe(0);
    expect(addDays(today, 2).getDate()).toBe(24);
    expect(isSameLocalDay(today, new Date(2026, 4, 22, 22, 30))).toBe(true);
    expect(isSameLocalDay(today, new Date(2026, 4, 23))).toBe(false);
    expect(dateKey(today)).toBe('2026-05-22');
  });

  it('formats date option labels and date option lists', () => {
    expect(formatBookingDateOptionLabel(today, today)).toBe('Today');
    expect(formatBookingDateOptionLabel(addDays(today, 1), today)).toBe('Tomorrow');
    expect(formatBookingDateOptionLabel(addDays(today, 2), today)).toContain('May');

    expect(buildBookingDateOptions(today, today, 2).map((option) => option.label)).toEqual([
      'Today',
      'Tomorrow',
    ]);
  });

  it('uses current date defaults for date options and earliest start', () => {
    jest.useFakeTimers();
    jest.setSystemTime(today);

    expect(formatBookingDateOptionLabel(today)).toBe('Today');
    expect(buildBookingDateOptions(today)).toHaveLength(4);
    expect(getEarliestSelectableStartMinutes(addDays(today, 1))).toBe(540);

    jest.useRealTimers();
  });

  it('builds local date times and booking slot boundaries', () => {
    const dateTime = buildLocalDateTime(today, 13 * 60 + 30);

    expect(dateTime.getHours()).toBe(13);
    expect(dateTime.getMinutes()).toBe(30);
    expect(roundDateUpToBookingSlotMinutes(new Date(2026, 4, 22, 10, 1))).toBe(630);
    expect(getEarliestSelectableStartMinutes(addDays(today, 1), today)).toBe(540);
    expect(getEarliestSelectableStartMinutes(today, today)).toBe(630);
  });

  it('formats time and duration labels', () => {
    expect(minutesToTimeLabel(0)).toBe('12:00 AM');
    expect(minutesToTimeLabel(12 * 60)).toBe('12:00 PM');
    expect(formatDurationLabel(2)).toBe('2h');
    expect(formatDurationLabel(0.5)).toBe('30m');
    expect(formatDurationLabel(1.5)).toBe('1h 30m');
    expect(formatFullDateLabel(today)).toContain('2026');
    expect(formatTimeRange(new Date(2026, 4, 22, 9), new Date(2026, 4, 22, 10, 30))).toBe(
      '09:00 AM - 10:30 AM',
    );
  });
});

describe('booking flow backend windows', () => {
  const start = new Date('2026-05-22T10:00:00.000Z');
  const end = new Date('2026-05-22T11:00:00.000Z');

  it('parses backend timestamps in ISO and SQL-ish formats', () => {
    expect(formatBackendTimestamp(start)).toBe('2026-05-22T10:00:00.000Z');
    expect(parseBackendTimestamp('2026-05-22T10:00:00.000Z').toISOString()).toBe(
      '2026-05-22T10:00:00.000Z',
    );
    expect(parseBackendTimestamp('2026-05-22 10:00:00').getTime()).not.toBeNaN();
    expect(parseBackendTimestamp('not a date').getTime()).toBeNaN();
  });

  it('detects unavailable booking windows', () => {
    expect(
      bookingOverlapsWindow(
        {
          end_time: '2026-05-22T10:30:00.000Z',
          start_time: '2026-05-22T09:30:00.000Z',
          status: 'active',
        },
        start,
        end,
      ),
    ).toBe(true);
    expect(
      bookingOverlapsWindow(
        {
          end_time: '2026-05-22T09:30:00.000Z',
          start_time: '2026-05-22T09:00:00.000Z',
          status: 'active',
        },
        start,
        end,
      ),
    ).toBe(false);
    expect(
      bookingOverlapsWindow(
        {
          end_time: '2026-05-22T10:30:00.000Z',
          start_time: '2026-05-22T09:30:00.000Z',
          status: 'cancelled',
        },
        start,
        end,
      ),
    ).toBe(false);
    expect(
      bookingOverlapsWindow(
        {
          end_time: '2026-05-22T10:30:00.000Z',
          start_time: '2026-05-22T09:30:00.000Z',
          status: 'completed',
        },
        start,
        end,
      ),
    ).toBe(false);
    expect(
      bookingOverlapsWindow(
        {
          end_time: '2026-05-22T10:30:00.000Z',
          start_time: 'not a date',
          status: 'active',
        },
        start,
        end,
      ),
    ).toBe(false);
    expect(
      bookingOverlapsWindow(
        {
          end_time: 'not a date',
          start_time: '2026-05-22T09:30:00.000Z',
          status: 'active',
        },
        start,
        end,
      ),
    ).toBe(false);
  });

  it('checks a list of bookings for unavailable windows', () => {
    expect(
      bookingWindowIsUnavailable(
        [
          {
            end_time: '2026-05-22T10:30:00.000Z',
            start_time: '2026-05-22T09:30:00.000Z',
            status: 'active',
          },
        ],
        start,
        end,
      ),
    ).toBe(true);
    expect(bookingWindowIsUnavailable([], start, end)).toBe(false);
  });
});
