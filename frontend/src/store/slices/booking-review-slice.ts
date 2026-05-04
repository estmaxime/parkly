import { createSlice, type PayloadAction } from '@reduxjs/toolkit';

export interface BookingReviewState {
  reviewedBookingIdsByUser: Record<string, string[]>;
}

const initialState: BookingReviewState = {
  reviewedBookingIdsByUser: {},
};

function dedupeBookingIds(bookingIds: string[], bookingId: string): string[] {
  return bookingIds.includes(bookingId) ? bookingIds : [...bookingIds, bookingId];
}

const bookingReviewSlice = createSlice({
  name: 'bookingReviews',
  initialState,
  reducers: {
    markBookingReviewedForUser(
      state,
      action: PayloadAction<{ bookingId: string; userId: string }>,
    ) {
      const { bookingId, userId } = action.payload;
      const current = state.reviewedBookingIdsByUser[userId] ?? [];
      state.reviewedBookingIdsByUser[userId] = dedupeBookingIds(current, bookingId);
    },
    resetBookingReviewLedger() {
      return initialState;
    },
  },
});

type BookingReviewRootState = {
  auth?: {
    user?: {
      id?: string | null;
    } | null;
  };
  bookingReviews?: BookingReviewState;
};

export function selectHasReviewedBooking(
  state: BookingReviewRootState,
  bookingId: string | null | undefined,
): boolean {
  const userId = state.auth?.user?.id;
  if (!userId || !bookingId) {
    return false;
  }

  return state.bookingReviews?.reviewedBookingIdsByUser[userId]?.includes(bookingId) ?? false;
}

export const { markBookingReviewedForUser, resetBookingReviewLedger } = bookingReviewSlice.actions;
export const bookingReviewReducer = bookingReviewSlice.reducer;
