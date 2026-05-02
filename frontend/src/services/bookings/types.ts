export type UpcomingBookingStatus = 'confirmed' | 'pending';
export type PastBookingStatus = 'completed' | 'canceled';

export interface ActiveBooking {
  id: string;
  parkingId: string;
  parkingTitle: string;
  addressShort: string;
  addressDetail: string;
  entryCode: string;
  endTime: string;
  latitude: number | null;
  longitude: number | null;
  thumbnailUrl: string | null;
}

export interface UpcomingBooking {
  id: string;
  parkingId: string;
  parkingTitle: string;
  addressShort: string;
  status: UpcomingBookingStatus;
  startTime: string;
  price: number;
  thumbnailUrl: string | null;
}

export interface PastBooking {
  id: string;
  parkingId: string;
  parkingTitle: string;
  addressFull: string;
  status: PastBookingStatus;
  startTime: string;
  endTime: string;
  thumbnailUrl: string | null;
}

export interface BookingRepository {
  getActiveBooking(): Promise<ActiveBooking | null>;
  getUpcomingBookings(): Promise<UpcomingBooking[]>;
  getPastBookings(): Promise<PastBooking[]>;
}
