import type { BookingReviewState } from '@/store/slices/booking-review-slice';

type MockState = {
  auth: {
    user: {
      id: string;
    };
  };
  bookingReviews: BookingReviewState;
};

let mockState: MockState;

jest.mock('@/store/store', () => ({
  store: {
    dispatch: (action: unknown) => {
      const { bookingReviewReducer: mockBookingReviewReducer } = jest.requireActual(
        '@/store/slices/booking-review-slice',
      ) as typeof import('@/store/slices/booking-review-slice');

      mockState = {
        ...mockState,
        bookingReviews: mockBookingReviewReducer(mockState.bookingReviews, action as never),
      };
      return action;
    },
    getState: () => mockState,
  },
}));

function loadReviewStateModule() {
  return jest.requireActual(
    '@/services/bookings/review-state',
  ) as typeof import('@/services/bookings/review-state');
}

describe('booking review state', () => {
  beforeEach(() => {
    jest.resetModules();
    mockState = {
      auth: {
        user: {
          id: 'user-1',
        },
      },
      bookingReviews: {
        reviewedBookingIdsByUser: {},
      },
    };
  });

  it('persists locally submitted reviews per booking', () => {
    const { markBookingReviewed, resolveBookingHasUserReview } = loadReviewStateModule();

    markBookingReviewed('booking-1');

    expect(resolveBookingHasUserReview('booking-1', false)).toBe(true);
    expect(mockState.bookingReviews.reviewedBookingIdsByUser['user-1']).toEqual(['booking-1']);
  });

  it('remembers backend-confirmed reviews even when later fallbacks are false', () => {
    const { resolveBookingHasUserReview } = loadReviewStateModule();

    expect(resolveBookingHasUserReview('booking-2', true)).toBe(true);
    expect(resolveBookingHasUserReview('booking-2', false)).toBe(true);
    expect(mockState.bookingReviews.reviewedBookingIdsByUser['user-1']).toEqual(['booking-2']);
  });

  it('can reset the local review ledger', () => {
    const { markBookingReviewed, resetBookingReviewState, resolveBookingHasUserReview } =
      loadReviewStateModule();

    markBookingReviewed('booking-3');
    resetBookingReviewState();

    expect(resolveBookingHasUserReview('booking-3', false)).toBe(false);
    expect(mockState.bookingReviews.reviewedBookingIdsByUser).toEqual({});
  });
});
