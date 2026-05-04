import { baseApi } from './base-api';

export type BackendBookingStatus =
  | 'pending'
  | 'active'
  | 'completed'
  | 'cancelled'
  | 'canceled'
  | 'rejected'
  | (string & {});

export interface RawBackendBooking {
  id: string;
  parking_id: string;
  review_id?: string | null;
  has_user_review?: boolean | null;
  renter_name?: string | null;
  user_id: string;
  status: BackendBookingStatus;
  start_time: string;
  end_time: string;
  total_price: number;
  entry_code?: string | null;
  latitude?: number | null;
  longitude?: number | null;
  created_at: string;
  updated_at: string;
}

export interface CreateBookingInput {
  parking_id: string;
  user_id: string;
  /** Format: "2006-01-02 15:04:05" */
  start_time: string;
  /** Format: "2006-01-02 15:04:05" */
  end_time: string;
  total_price: number;
}

export interface ChangeBookingStatusInput {
  bookingId: string;
  status: BackendBookingStatus;
}

export interface GetBookingsByUserParams {
  userId: string;
  limit?: number;
  offset?: number;
}

export interface GetBookingsByParkingParams {
  parkingId: string;
  limit?: number;
  offset?: number;
}

function unwrapAttached<T>(payload: unknown): T {
  if (payload && typeof payload === 'object' && 'attached' in (payload as object)) {
    return (payload as { attached: T }).attached;
  }
  return payload as T;
}

export const bookingApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    getBookingsByUserId: build.query<RawBackendBooking[], GetBookingsByUserParams>({
      query: ({ userId, limit, offset }) => ({
        url: `/bookings/user/${encodeURIComponent(userId)}`,
        method: 'GET',
        params: {
          ...(limit != null ? { limit } : {}),
          ...(offset != null ? { offset } : {}),
        },
      }),
      transformResponse: (payload: unknown) => {
        const data = unwrapAttached<unknown>(payload);
        return Array.isArray(data) ? (data as RawBackendBooking[]) : [];
      },
    }),

    getBookingById: build.query<RawBackendBooking, string>({
      query: (bookingId) => ({
        url: `/bookings/${encodeURIComponent(bookingId)}`,
        method: 'GET',
      }),
      transformResponse: (payload: unknown) => unwrapAttached<RawBackendBooking>(payload),
    }),

    getBookingsByParkingId: build.query<RawBackendBooking[], GetBookingsByParkingParams>({
      query: ({ parkingId, limit, offset }) => ({
        url: `/bookings/parking/${encodeURIComponent(parkingId)}`,
        method: 'GET',
        params: {
          ...(limit != null ? { limit } : {}),
          ...(offset != null ? { offset } : {}),
        },
      }),
      transformResponse: (payload: unknown) => {
        const data = unwrapAttached<unknown>(payload);
        return Array.isArray(data) ? (data as RawBackendBooking[]) : [];
      },
    }),

    createBooking: build.mutation<RawBackendBooking, CreateBookingInput>({
      query: (body) => ({
        url: '/bookings',
        method: 'POST',
        body,
      }),
      transformResponse: (payload: unknown) => unwrapAttached<RawBackendBooking>(payload),
    }),

    cancelBooking: build.mutation<void, string>({
      query: (bookingId) => ({
        url: `/bookings/${encodeURIComponent(bookingId)}/cancel`,
        method: 'PATCH',
      }),
      transformResponse: () => undefined,
    }),

    changeBookingStatus: build.mutation<void, ChangeBookingStatusInput>({
      query: ({ bookingId, status }) => ({
        url: `/bookings/${encodeURIComponent(bookingId)}/status`,
        method: 'PATCH',
        body: { status },
      }),
      transformResponse: () => undefined,
    }),

    deleteBooking: build.mutation<void, string>({
      query: (bookingId) => ({
        url: `/bookings/${encodeURIComponent(bookingId)}`,
        method: 'DELETE',
      }),
      transformResponse: () => undefined,
    }),
  }),
});
