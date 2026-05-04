import type { RawBackendBooking } from '@/store/api/booking-api';

export const BOOKING_SLOT_MINUTES = 30;
export const BOOKING_DAY_START_MINUTES = 9 * 60;
export const BOOKING_DAY_END_MINUTES = 23 * 60;
export const DEFAULT_BOOKING_START_MINUTES = 10 * 60;
export const DEFAULT_BOOKING_END_MINUTES = 12 * 60;

export type BookingDateOption = {
  date: Date;
  id: string;
  label: string;
};

export type BookedWindow = Pick<RawBackendBooking, 'end_time' | 'start_time' | 'status'>;

function pad2(value: number): string {
  return String(value).padStart(2, '0');
}

export function readRouteStringParam(value: string | string[] | undefined): string | undefined {
  if (Array.isArray(value)) {
    return value[0];
  }

  return value;
}

export function readRouteNumberParam(value: string | string[] | undefined): number | undefined {
  const parsed = Number(readRouteStringParam(value));
  return Number.isFinite(parsed) ? parsed : undefined;
}

export function startOfLocalDay(value: Date): Date {
  const date = new Date(value);
  date.setHours(0, 0, 0, 0);
  return date;
}

export function addDays(value: Date, days: number): Date {
  const date = startOfLocalDay(value);
  date.setDate(date.getDate() + days);
  return date;
}

export function isSameLocalDay(a: Date, b: Date): boolean {
  return (
    a.getFullYear() === b.getFullYear() &&
    a.getMonth() === b.getMonth() &&
    a.getDate() === b.getDate()
  );
}

export function dateKey(value: Date): string {
  return `${value.getFullYear()}-${pad2(value.getMonth() + 1)}-${pad2(value.getDate())}`;
}

export function formatBookingDateOptionLabel(date: Date, today = new Date()): string {
  const todayStart = startOfLocalDay(today);

  if (isSameLocalDay(date, todayStart)) {
    return 'Today';
  }

  if (isSameLocalDay(date, addDays(todayStart, 1))) {
    return 'Tomorrow';
  }

  return date.toLocaleDateString('en-US', {
    day: 'numeric',
    month: 'short',
    weekday: 'short',
  });
}

export function buildBookingDateOptions(
  windowStart: Date,
  today = new Date(),
  count = 4,
): BookingDateOption[] {
  const firstDate = startOfLocalDay(windowStart);

  return Array.from({ length: count }, (_, index) => {
    const date = addDays(firstDate, index);

    return {
      date,
      id: dateKey(date),
      label: formatBookingDateOptionLabel(date, today),
    };
  });
}

export function minutesToTimeLabel(totalMinutes: number): string {
  const hours24 = Math.floor(totalMinutes / 60);
  const minutes = totalMinutes % 60;
  const suffix = hours24 >= 12 ? 'PM' : 'AM';
  const hours12 = hours24 % 12 || 12;

  return `${pad2(hours12)}:${pad2(minutes)} ${suffix}`;
}

export function buildLocalDateTime(date: Date, minutesFromMidnight: number): Date {
  const next = startOfLocalDay(date);
  next.setHours(Math.floor(minutesFromMidnight / 60), minutesFromMidnight % 60, 0, 0);
  return next;
}

export function roundDateUpToBookingSlotMinutes(value: Date): number {
  const elapsedMs = value.getTime() - startOfLocalDay(value).getTime();
  return Math.ceil(elapsedMs / (BOOKING_SLOT_MINUTES * 60 * 1000)) * BOOKING_SLOT_MINUTES;
}

export function getEarliestSelectableStartMinutes(date: Date, now = new Date()): number {
  if (!isSameLocalDay(date, now)) {
    return BOOKING_DAY_START_MINUTES;
  }

  return Math.max(BOOKING_DAY_START_MINUTES, roundDateUpToBookingSlotMinutes(now));
}

export function formatBackendTimestamp(value: Date): string {
  return value.toISOString();
}

export function parseBackendTimestamp(value: string): Date {
  const normalized = value.includes('T') ? value : value.replace(' ', 'T');
  const parsed = new Date(normalized);

  if (!Number.isNaN(parsed.getTime())) {
    return parsed;
  }

  return new Date(value);
}

export function bookingOverlapsWindow(booking: BookedWindow, start: Date, end: Date): boolean {
  if (booking.status === 'cancelled' || booking.status === 'completed') {
    return false;
  }

  const bookingStart = parseBackendTimestamp(booking.start_time);
  const bookingEnd = parseBackendTimestamp(booking.end_time);

  if (Number.isNaN(bookingStart.getTime()) || Number.isNaN(bookingEnd.getTime())) {
    return false;
  }

  return start < bookingEnd && end > bookingStart;
}

export function bookingWindowIsUnavailable(
  bookings: BookedWindow[],
  start: Date,
  end: Date,
): boolean {
  return bookings.some((booking) => bookingOverlapsWindow(booking, start, end));
}

export function getDurationHours(start: Date, end: Date): number {
  return Math.max(0, (end.getTime() - start.getTime()) / (60 * 60 * 1000));
}

export function normalizeMinimumBookingDurationHours(value: number | null | undefined): number {
  return typeof value === 'number' && Number.isFinite(value) && value > 0 ? value : 0;
}

export function getMinimumBookingDurationMinutes(value: number | null | undefined): number {
  const hours = normalizeMinimumBookingDurationHours(value);

  if (hours <= 0) {
    return 0;
  }

  return Math.ceil((hours * 60) / BOOKING_SLOT_MINUTES) * BOOKING_SLOT_MINUTES;
}

export function bookingDurationMeetsMinimum(
  start: Date,
  end: Date,
  minimumHours: number | null | undefined,
): boolean {
  const normalizedMinimum = normalizeMinimumBookingDurationHours(minimumHours);

  if (normalizedMinimum <= 0) {
    return true;
  }

  return getDurationHours(start, end) + Number.EPSILON >= normalizedMinimum;
}

export function formatDurationLabel(hours: number): string {
  const wholeHours = Math.floor(hours);
  const minutes = Math.round((hours - wholeHours) * 60);

  if (minutes === 0) {
    return `${wholeHours}h`;
  }

  if (wholeHours === 0) {
    return `${minutes}m`;
  }

  return `${wholeHours}h ${minutes}m`;
}

export function formatFullDateLabel(value: Date): string {
  return value.toLocaleDateString('en-US', {
    day: 'numeric',
    month: 'short',
    weekday: 'short',
    year: 'numeric',
  });
}

export function formatTimeRange(start: Date, end: Date): string {
  const startMinutes = start.getHours() * 60 + start.getMinutes();
  const endMinutes = end.getHours() * 60 + end.getMinutes();

  return `${minutesToTimeLabel(startMinutes)} - ${minutesToTimeLabel(endMinutes)}`;
}
