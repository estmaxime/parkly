import { act, renderHook, waitFor } from '@testing-library/react-native';
import React, { type PropsWithChildren } from 'react';

import { hydrateParkingReviewAuthors, useParkingReviews } from '@/hooks/use-parking-reviews';
import { useParkingSpotDetail } from '@/hooks/use-parking-spot-detail';
import type { ParkingReview, ParkingSpotDetail } from '@/services/parking';

const mockGetParkingReviews = jest.fn();
const mockGetParkingSpotDetail = jest.fn();
const mockDispatch = jest.fn((action: unknown) =>
  typeof action === 'function' ? (action as () => unknown)() : action,
);

jest.mock('@/services/parking', () => ({
  getParkingReviews: (...args: unknown[]) => mockGetParkingReviews(...args),
  getParkingSpotDetail: (...args: unknown[]) => mockGetParkingSpotDetail(...args),
}));

jest.mock('@/store/hooks', () => ({
  useAppDispatch: () => mockDispatch,
}));

const mockGetProfileInitiate = jest.fn((..._args: unknown[]) => async () => ({
  data: null as unknown,
}));
const mockGetAvatarDownloadUrlInitiate = jest.fn((..._args: unknown[]) => async () => ({
  data: '',
}));

jest.mock('@/store/api/profile-api', () => ({
  profileApi: {
    endpoints: {
      getProfile: {
        initiate: (...args: unknown[]) => mockGetProfileInitiate(...args),
      },
      getAvatarDownloadUrl: {
        initiate: (...args: unknown[]) => mockGetAvatarDownloadUrlInitiate(...args),
      },
    },
  },
}));

const detail: ParkingSpotDetail = {
  id: 'spot-1',
  title: 'Market Street Garage',
  addressShort: '10 Market St',
  addressFull: '10 Market St, San Francisco, CA',
  description: 'Secure downtown garage.',
  latitude: 37.7946,
  longitude: -122.3958,
  priceFrom: 12,
  pricingMode: 'per_hour',
  ratingAvg: 4.7,
  ratingCount: 18,
  distanceMeters: 250,
  photoUrls: [],
  owner: {
    id: 'owner-1',
    name: 'Alex Owner',
    avatarUrl: null,
    photoId: null,
    isOnline: true,
    statusLabel: 'Online now',
  },
  features: [],
  availabilityLabel: 'Available Now',
};

function makeReview(id: string, rating: number, createdAt: string): ParkingReview {
  return {
    id,
    parkingId: 'spot-1',
    rating,
    comment: `${id} comment`,
    createdAt,
    relativeTimeLabel: 'Recently',
    author: {
      id: `${id}-author`,
      name: `${id} author`,
      avatarUrl: null,
    },
    isVerified: true,
    tags: [],
  };
}

const reviews = [
  makeReview('review-1', 5, '2026-04-24T10:00:00.000Z'),
  makeReview('review-2', 4, '2026-04-23T10:00:00.000Z'),
  makeReview('review-3', 3, '2026-04-22T10:00:00.000Z'),
  makeReview('review-4', 5, '2026-04-21T10:00:00.000Z'),
  makeReview('review-5', 4, '2026-04-20T10:00:00.000Z'),
];

function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason?: unknown) => void;
  const promise = new Promise<T>((innerResolve, innerReject) => {
    resolve = innerResolve;
    reject = innerReject;
  });

  return { promise, reject, resolve };
}

function createHookWrapper() {
  return function Wrapper({ children }: PropsWithChildren) {
    return <>{children}</>;
  };
}

describe('parking hooks', () => {
  beforeEach(() => {
    jest.useRealTimers();
    jest.clearAllMocks();
    mockDispatch.mockImplementation((action: unknown) =>
      typeof action === 'function' ? (action as () => unknown)() : action,
    );
    mockGetProfileInitiate.mockImplementation(() => async () => ({ data: null }));
    mockGetAvatarDownloadUrlInitiate.mockImplementation(() => async () => ({ data: '' }));
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('returns missing-id state for parking detail and reviews', async () => {
    const detailHook = renderHook(() => useParkingSpotDetail(null));
    const wrapper = createHookWrapper();
    const reviewsHook = renderHook(() => useParkingReviews(null), { wrapper });

    await waitFor(() => {
      expect(detailHook.result.current).toMatchObject({
        detail: null,
        errorMessage: 'Parking ID is missing.',
        isLoading: false,
      });
      expect(reviewsHook.result.current).toMatchObject({
        errorMessage: null,
        isLoading: false,
        reviewCount: 0,
      });
    });

    expect(mockGetParkingSpotDetail).not.toHaveBeenCalled();
    expect(mockGetParkingReviews).not.toHaveBeenCalled();
  });

  it('loads parking spot detail by id', async () => {
    mockGetParkingSpotDetail.mockResolvedValue(detail);

    const { result } = renderHook(() => useParkingSpotDetail('spot-1'));

    await waitFor(() => {
      expect(result.current.detail).toEqual(detail);
      expect(result.current.errorMessage).toBeNull();
      expect(result.current.isLoading).toBe(false);
    });

    expect(mockGetParkingSpotDetail).toHaveBeenCalledWith('spot-1');
  });

  it('retries parking spot detail loading and exposes errors', async () => {
    mockGetParkingSpotDetail
      .mockRejectedValueOnce(new Error('Detail failed'))
      .mockResolvedValueOnce(detail);

    const { result } = renderHook(() => useParkingSpotDetail('spot-1'));

    await waitFor(() => {
      expect(result.current.detail).toBeNull();
      expect(result.current.errorMessage).toBe('Detail failed');
      expect(result.current.isLoading).toBe(false);
    });

    act(() => {
      result.current.retry();
    });

    await waitFor(() => {
      expect(result.current.detail).toEqual(detail);
      expect(result.current.errorMessage).toBeNull();
      expect(result.current.isLoading).toBe(false);
    });

    expect(mockGetParkingSpotDetail).toHaveBeenCalledTimes(2);
  });

  it('ignores parking detail results after unmount', async () => {
    const pendingDetail = deferred<ParkingSpotDetail>();
    mockGetParkingSpotDetail.mockReturnValueOnce(pendingDetail.promise);

    const { unmount } = renderHook(() => useParkingSpotDetail('spot-1'));

    unmount();

    await act(async () => {
      pendingDetail.resolve(detail);
      await pendingDetail.promise;
    });

    const pendingError = deferred<ParkingSpotDetail>();
    mockGetParkingSpotDetail.mockReturnValueOnce(pendingError.promise);
    const next = renderHook(() => useParkingSpotDetail('spot-1'));

    next.unmount();

    await act(async () => {
      pendingError.reject(new Error('late failure'));
      await pendingError.promise.catch(() => undefined);
    });
  });

  it('loads, filters, sorts, and paginates parking reviews', async () => {
    mockGetParkingReviews.mockResolvedValue(reviews);
    const wrapper = createHookWrapper();

    const { result } = renderHook(() => useParkingReviews('spot-1'), { wrapper });

    await waitFor(() => {
      expect(result.current.reviewCount).toBe(5);
      expect(result.current.isLoading).toBe(false);
    });

    expect(mockGetParkingReviews).toHaveBeenCalledWith('spot-1');
    expect(result.current.averageRating).toBe(4.2);
    expect(result.current.visibleReviews.map((review) => review.id)).toEqual([
      'review-1',
      'review-2',
      'review-3',
      'review-4',
    ]);

    act(() => {
      result.current.loadMore();
    });

    expect(result.current.visibleReviews.map((review) => review.id)).toEqual([
      'review-1',
      'review-2',
      'review-3',
      'review-4',
      'review-5',
    ]);

    act(() => {
      result.current.setSelectedRating(4);
    });

    expect(result.current.visibleReviews.map((review) => review.id)).toEqual([
      'review-2',
      'review-5',
    ]);

    act(() => {
      result.current.loadMore();
    });

    expect(result.current.visibleReviews.map((review) => review.id)).toEqual([
      'review-2',
      'review-5',
    ]);

    act(() => {
      result.current.toggleSort();
    });

    expect(result.current.sortMode).toBe('rating');

    act(() => {
      result.current.toggleSort();
    });

    expect(result.current.sortMode).toBe('recent');
  });

  it('retries review loading and exposes errors', async () => {
    mockGetParkingReviews
      .mockResolvedValueOnce(reviews)
      .mockRejectedValueOnce(new Error('Reviews failed'));
    const wrapper = createHookWrapper();

    const { result } = renderHook(() => useParkingReviews('spot-1'), { wrapper });

    await waitFor(() => {
      expect(result.current.reviewCount).toBe(5);
    });

    act(() => {
      result.current.retry();
    });

    await waitFor(() => {
      expect(result.current.errorMessage).toBe('Reviews failed');
      expect(result.current.reviewCount).toBe(0);
      expect(result.current.isLoading).toBe(false);
    });

    mockGetParkingReviews.mockResolvedValueOnce(reviews);

    act(() => {
      result.current.refresh();
    });

    await waitFor(() => {
      expect(result.current.reviewCount).toBe(5);
      expect(result.current.errorMessage).toBeNull();
    });
  });

  it('hydrates review authors through the exported hydration helper', async () => {
    const dispatch = jest.fn((action: unknown) =>
      typeof action === 'function' ? (action as () => unknown)() : action,
    );
    mockGetProfileInitiate
      .mockReturnValueOnce(async () => ({
        data: {
          email: 'ada@example.com',
          firstname: 'Ada',
          lastname: 'Lovelace',
        },
      }))
      .mockReturnValueOnce(async () => ({
        data: {
          email: 'grace@example.com',
          firstname: '',
          lastname: '',
        },
      }));
    mockGetAvatarDownloadUrlInitiate
      .mockReturnValueOnce(async () => ({ data: 'https://example.com/ada.jpg' }))
      .mockReturnValueOnce(async () => ({ data: '' }));

    await expect(hydrateParkingReviewAuthors(dispatch, ['ada', 'grace'])).resolves.toEqual({
      ada: {
        avatarUrl: 'https://example.com/ada.jpg',
        loaded: true,
        name: 'Ada Lovelace',
      },
      grace: {
        avatarUrl: null,
        loaded: true,
        name: 'grace@example.com',
      },
    });
  });

  it('stores empty hydrated author data when helper hydration rejects', async () => {
    const dispatch = jest.fn().mockRejectedValueOnce(new Error('profile failed'));

    await expect(hydrateParkingReviewAuthors(dispatch, ['review-1-author'])).resolves.toEqual({
      'review-1-author': {
        avatarUrl: null,
        loaded: true,
        name: null,
      },
    });
  });

  it('stores empty hydrated author data when helper responses are malformed', async () => {
    const dispatch = jest.fn().mockResolvedValueOnce(null).mockResolvedValueOnce({});

    await expect(hydrateParkingReviewAuthors(dispatch, ['review-1-author'])).resolves.toEqual({
      'review-1-author': {
        avatarUrl: null,
        loaded: true,
        name: null,
      },
    });
  });

  it('prioritizes the current user review', async () => {
    mockGetParkingReviews.mockResolvedValue([
      makeReview('review-1', 5, '2026-04-24T10:00:00.000Z'),
      makeReview('review-5', 4, '2026-04-20T10:00:00.000Z'),
      {
        ...makeReview('anonymous', 3, '2026-04-22T10:00:00.000Z'),
        author: {
          avatarUrl: null,
          id: null,
          name: 'Anonymous',
        },
      },
    ]);
    const wrapper = createHookWrapper();

    const { result } = renderHook(() => useParkingReviews('spot-1', 'review-5-author'), {
      wrapper,
    });

    await waitFor(() => {
      expect(result.current.reviewCount).toBe(3);
      expect(result.current.visibleReviews[0]?.id).toBe('review-5');
    });

    expect(result.current.ownReview?.id).toBe('review-5');
    expect(result.current.reviews.find((review) => review.id === 'anonymous')?.author.name).toBe(
      'Anonymous',
    );
    expect(result.current.listData.map((item) => item.kind)).toEqual([
      'filters',
      'review',
      'review',
      'review',
    ]);
    expect(result.current.distribution.find((item) => item.stars === 5)?.count).toBe(1);
  });

  it('ignores review load and hydration results after unmount', async () => {
    const pendingReviews = deferred<ParkingReview[]>();
    mockGetParkingReviews.mockReturnValueOnce(pendingReviews.promise);
    const wrapper = createHookWrapper();

    const first = renderHook(() => useParkingReviews('spot-1'), { wrapper });
    first.unmount();

    await act(async () => {
      pendingReviews.resolve(reviews);
      await pendingReviews.promise;
    });

    const pendingError = deferred<ParkingReview[]>();
    mockGetParkingReviews.mockReturnValueOnce(pendingError.promise);
    const second = renderHook(() => useParkingReviews('spot-1'), { wrapper });
    second.unmount();

    await act(async () => {
      pendingError.reject(new Error('late reviews failure'));
      await pendingError.promise.catch(() => undefined);
    });

    const pendingProfile = deferred<{ data: null }>();
    mockGetParkingReviews.mockResolvedValueOnce([
      makeReview('review-1', 5, '2026-04-24T10:00:00.000Z'),
    ]);
    mockGetProfileInitiate.mockReturnValueOnce(async () => pendingProfile.promise);

    const third = renderHook(() => useParkingReviews('spot-1'), { wrapper });

    await waitFor(() => {
      expect(mockGetProfileInitiate).toHaveBeenCalledWith('review-1-author', {
        subscribe: false,
      });
    });

    third.unmount();

    await act(async () => {
      pendingProfile.resolve({ data: null });
      await pendingProfile.promise;
    });
  });
});
