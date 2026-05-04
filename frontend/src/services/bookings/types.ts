export type UpcomingBookingStatus = 'active' | 'confirmed' | 'pending';
export type PastBookingStatus = 'completed' | 'canceled' | 'rejected';
export type BookingStatus =
  | 'pending'
  | 'active'
  | 'completed'
  | 'cancelled'
  | 'canceled'
  | 'rejected'
  | (string & {});
export type OwnerBookingStatus = 'pending' | 'confirmed' | 'completed' | 'canceled' | 'rejected';

export type ActiveBooking = {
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
  hostId: string | null;
  hostName: string;
  hostAvatarUrl: string | null;
  hostIsOnline: boolean;
};

export interface BookingDetails {
  id: string;
  parkingId: string;
  parkingTitle: string;
  addressShort: string;
  addressFull: string;
  accessInstructions: string;
  entryCode: string;
  status: BookingStatus;
  startTime: string;
  endTime: string;
  totalPrice: number;
  latitude: number | null;
  longitude: number | null;
  thumbnailUrl: string | null;
  hostId: string | null;
  hostName: string;
  hostAvatarUrl: string | null;
  hostIsOnline: boolean;
  hostStatusLabel: string;
  distanceMeters: number;
  hasUserReview: boolean;
}

export interface OwnerBooking {
  id: string;
  parkingId: string;
  parkingTitle: string;
  renterId: string;
  thumbnailUrl: string | null;
  renterName: string;
  startTime: string;
  endTime: string;
  price: number;
  status: OwnerBookingStatus;
}

export interface UpcomingBooking {
  id: string;
  parkingId: string;
  parkingTitle: string;
  addressShort: string;
  status: UpcomingBookingStatus;
  startTime: string;
  endTime: string;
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
  getBookingDetails(bookingId: string): Promise<BookingDetails>;
  getActiveBooking(): Promise<ActiveBooking | null>;
  getUpcomingBookings(): Promise<UpcomingBooking[]>;
  getPastBookings(): Promise<PastBooking[]>;
  getOwnerBookings(): Promise<OwnerBooking[]>;
  confirmBooking(bookingId: string): Promise<void>;
  rejectBooking(bookingId: string): Promise<void>;
}
