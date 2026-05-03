import { createRepositoryAccessor, withReportedServiceError } from '@/services/utils';

import { HttpBookingRepository } from './http-bookings-repository';
import { MockBookingRepository } from './mock-bookings-repository';
import type {
  ActiveBooking,
  BookingDetails,
  BookingRepository,
  OwnerBooking,
  PastBooking,
  UpcomingBooking,
} from './types';

export type {
  ActiveBooking,
  BookingDetails,
  BookingRepository,
  BookingStatus,
  OwnerBooking,
  OwnerBookingStatus,
  PastBooking,
  PastBookingStatus,
  UpcomingBooking,
  UpcomingBookingStatus,
} from './types';

const repositoryAccessor = createRepositoryAccessor<BookingRepository>({
  createHttp: (dispatch) => new HttpBookingRepository(dispatch),
  createMock: () => new MockBookingRepository(),
});

export function getBookingRepository(): BookingRepository {
  return repositoryAccessor.get();
}

export async function getBookingDetails(bookingId: string): Promise<BookingDetails> {
  return withReportedServiceError('bookings/getBookingDetails', () =>
    getBookingRepository().getBookingDetails(bookingId),
  );
}

export async function getActiveBooking(): Promise<ActiveBooking | null> {
  return withReportedServiceError('bookings/getActiveBooking', () =>
    getBookingRepository().getActiveBooking(),
  );
}

export async function getUpcomingBookings(): Promise<UpcomingBooking[]> {
  return withReportedServiceError('bookings/getUpcomingBookings', () =>
    getBookingRepository().getUpcomingBookings(),
  );
}

export async function getPastBookings(): Promise<PastBooking[]> {
  return withReportedServiceError('bookings/getPastBookings', () =>
    getBookingRepository().getPastBookings(),
  );
}

export async function getOwnerBookings(): Promise<OwnerBooking[]> {
  return withReportedServiceError('bookings/getOwnerBookings', () =>
    getBookingRepository().getOwnerBookings(),
  );
}

export async function confirmOwnerBooking(bookingId: string): Promise<void> {
  return withReportedServiceError('bookings/confirmBooking', () =>
    getBookingRepository().confirmBooking(bookingId),
  );
}

export async function rejectOwnerBooking(bookingId: string): Promise<void> {
  return withReportedServiceError('bookings/rejectBooking', () =>
    getBookingRepository().rejectBooking(bookingId),
  );
}

export function _resetBookingRepository(): void {
  repositoryAccessor.reset();
}
