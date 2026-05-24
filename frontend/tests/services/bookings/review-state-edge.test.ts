import type { BookingReviewState } from '@/store/slices/booking-review-slice';

type MockState = {
  auth: {
    user: {
      id: string | null;
    } | null;
  };
  bookingReviews: BookingReviewState;
};

describe('booking review state edge cases', () => {
  afterEach(() => {
    jest.resetModules();
    jest.dontMock('@/store/store');
  });

  function loadWithState(mockState: MockState) {
    jest.resetModules();
    jest.doMock('@/store/store', () => ({
      store: {
        dispatch: (action: unknown) => {
          const { bookingReviewReducer } = jest.requireActual(
            '@/store/slices/booking-review-slice',
          ) as typeof import('@/store/slices/booking-review-slice');

          mockState.bookingReviews = bookingReviewReducer(
            mockState.bookingReviews,
            action as never,
          );
          return action;
        },
        getState: () => mockState,
      },
    }));

    return jest.requireActual(
      '@/services/bookings/review-state',
    ) as typeof import('@/services/bookings/review-state');
  }

  it('returns fallback values when the store cannot be loaded', () => {
    jest.resetModules();
    jest.doMock('@/store/store', () => {
      throw new Error('store unavailable');
    });

    const { markBookingReviewed, resetBookingReviewState, resolveBookingHasUserReview } =
      jest.requireActual(
        '@/services/bookings/review-state',
      ) as typeof import('@/services/bookings/review-state');

    expect(resolveBookingHasUserReview('booking-1', true)).toBe(true);
    expect(resolveBookingHasUserReview('booking-1', false)).toBe(false);
    expect(() => markBookingReviewed('booking-1')).not.toThrow();
    expect(() => resetBookingReviewState()).not.toThrow();
  });

  it('does not persist fallback reviews when there is no authenticated user', () => {
    const state: MockState = {
      auth: { user: null },
      bookingReviews: { reviewedBookingIdsByUser: {} },
    };
    const { markBookingReviewed, resolveBookingHasUserReview } = loadWithState(state);

    expect(resolveBookingHasUserReview('booking-2')).toBe(false);
    expect(resolveBookingHasUserReview('booking-1', true)).toBe(true);
    markBookingReviewed('booking-1');
    expect(state.bookingReviews.reviewedBookingIdsByUser).toEqual({});
  });

  it('deduplicates remembered reviews already synced from persisted state', () => {
    const state: MockState = {
      auth: { user: { id: 'user-1' } },
      bookingReviews: { reviewedBookingIdsByUser: { 'user-1': ['booking-1'] } },
    };
    const { markBookingReviewed, resolveBookingHasUserReview } = loadWithState(state);

    expect(resolveBookingHasUserReview('booking-1', false)).toBe(true);
    markBookingReviewed('booking-1');
    expect(state.bookingReviews.reviewedBookingIdsByUser['user-1']).toEqual(['booking-1']);
  });
});
