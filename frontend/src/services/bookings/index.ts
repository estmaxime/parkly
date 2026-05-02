import { createRepositoryAccessor, withReportedServiceError } from '@/services/utils';

import { HttpBookingRepository } from './http-bookings-repository';
import { MockBookingRepository } from './mock-bookings-repository';
import type { ActiveBooking, BookingRepository, PastBooking, UpcomingBooking } from './types';

export type {
  ActiveBooking,
  BookingRepository,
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

export function _resetBookingRepository(): void {
  repositoryAccessor.reset();
}
