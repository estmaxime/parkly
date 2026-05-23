import { sessionExpired } from '@/store/actions/auth-session-actions';
import {
  bookingReviewReducer,
  markBookingReviewedForUser,
  resetBookingReviewLedger,
  selectHasReviewedBooking,
} from '@/store/slices/booking-review-slice';
import {
  resetAppearancePreference,
  setAppearancePreference,
  themeReducer,
} from '@/store/slices/theme-slice';

describe('bookingReviewSlice', () => {
  it('marks bookings once per user and resets the ledger', () => {
    let state = bookingReviewReducer(
      undefined,
      markBookingReviewedForUser({ bookingId: 'booking-1', userId: 'user-1' }),
    );
    state = bookingReviewReducer(
      state,
      markBookingReviewedForUser({ bookingId: 'booking-1', userId: 'user-1' }),
    );

    expect(state.reviewedBookingIdsByUser['user-1']).toEqual(['booking-1']);
    expect(
      selectHasReviewedBooking(
        {
          auth: { user: { id: 'user-1' } },
          bookingReviews: state,
        },
        'booking-1',
      ),
    ).toBe(true);
    expect(
      selectHasReviewedBooking(
        {
          auth: { user: null },
          bookingReviews: state,
        },
        'booking-1',
      ),
    ).toBe(false);
    expect(
      selectHasReviewedBooking(
        {
          auth: { user: { id: 'user-1' } },
          bookingReviews: state,
        },
        null,
      ),
    ).toBe(false);
    expect(
      selectHasReviewedBooking(
        {
          auth: { user: { id: 'user-2' } },
          bookingReviews: state,
        },
        'booking-1',
      ),
    ).toBe(false);

    expect(bookingReviewReducer(state, resetBookingReviewLedger())).toEqual({
      reviewedBookingIdsByUser: {},
    });
  });
});

describe('themeSlice', () => {
  it('sets and resets appearance preferences', () => {
    const darkState = themeReducer(undefined, setAppearancePreference('dark'));

    expect(darkState).toEqual({
      appearancePreference: 'dark',
      hasCustomAppearancePreference: true,
    });
    expect(themeReducer(darkState, resetAppearancePreference())).toEqual({
      appearancePreference: 'dark',
      hasCustomAppearancePreference: false,
    });
  });

  it('resets appearance preferences on auth lifecycle reset actions', () => {
    const darkState = themeReducer(undefined, setAppearancePreference('dark'));

    expect(themeReducer(darkState, { type: 'auth/signOut/fulfilled' })).toEqual({
      appearancePreference: 'dark',
      hasCustomAppearancePreference: false,
    });
    expect(themeReducer(darkState, sessionExpired())).toEqual({
      appearancePreference: 'dark',
      hasCustomAppearancePreference: false,
    });
  });
});
