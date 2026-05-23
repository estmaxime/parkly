import {
  type BookingReviewState,
  markBookingReviewedForUser,
  resetBookingReviewLedger,
} from '@/store/slices/booking-review-slice';

type StoreModule = typeof import('@/store/store');
type ReviewStateStore = {
  auth?: {
    user?: {
      id?: string | null;
    } | null;
  };
  bookingReviews?: BookingReviewState;
};

const transientReviewedBookingsByUser = new Map<string, Set<string>>();

function getStoreModule(): StoreModule | null {
  try {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    return require('@/store/store') as StoreModule;
  } catch {
    return null;
  }
}

function getCurrentUserId(state: ReviewStateStore | null | undefined): string | null {
  return state?.auth?.user?.id ?? null;
}

function getReviewedBookingSet(userId: string): Set<string> {
  const existing = transientReviewedBookingsByUser.get(userId);
  if (existing) {
    return existing;
  }

  const next = new Set<string>();
  transientReviewedBookingsByUser.set(userId, next);
  return next;
}

function syncTransientReviewState(): { state: ReviewStateStore | null; userId: string | null } {
  const storeModule = getStoreModule();
  if (!storeModule) {
    return { state: null, userId: null };
  }

  const state = storeModule.store.getState() as ReviewStateStore;
  const userId = getCurrentUserId(state);

  if (!userId) {
    return { state, userId: null };
  }

  const reviewedBookingIds = state.bookingReviews?.reviewedBookingIdsByUser[userId] ?? [];
  const reviewedBookingSet = getReviewedBookingSet(userId);
  for (const bookingId of reviewedBookingIds) {
    reviewedBookingSet.add(bookingId);
  }

  return { state, userId };
}

function rememberReviewedBooking(bookingId: string, userId: string, persist = true): void {
  const reviewedBookingSet = getReviewedBookingSet(userId);
  if (reviewedBookingSet.has(bookingId)) {
    return;
  }

  reviewedBookingSet.add(bookingId);

  /* istanbul ignore next -- internal non-persistent writes are reserved for future call sites. */
  if (!persist) {
    return;
  }

  const storeModule = getStoreModule();
  /* istanbul ignore next -- store availability is already checked before a user-scoped write. */
  if (!storeModule) {
    return;
  }

  storeModule.store.dispatch(markBookingReviewedForUser({ bookingId, userId }));
}

export function resolveBookingHasUserReview(bookingId: string, fallback = false): boolean {
  const { userId } = syncTransientReviewState();
  if (userId && getReviewedBookingSet(userId).has(bookingId)) {
    return true;
  }

  if (fallback && userId) {
    rememberReviewedBooking(bookingId, userId);
    return true;
  }

  return fallback;
}

export function markBookingReviewed(bookingId: string): void {
  const { userId } = syncTransientReviewState();
  if (!userId) {
    return;
  }

  rememberReviewedBooking(bookingId, userId);
}

export function resetBookingReviewState(): void {
  transientReviewedBookingsByUser.clear();
  const storeModule = getStoreModule();
  storeModule?.store.dispatch(resetBookingReviewLedger());
}
