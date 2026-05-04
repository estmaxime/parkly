import { configureStore } from '@reduxjs/toolkit';
import { act, renderHook, waitFor } from '@testing-library/react-native';
import React, { type PropsWithChildren } from 'react';
import { Provider } from 'react-redux';

import { useParkingReviews } from '@/hooks/use-parking-reviews';
import { useParkingSpotDetail } from '@/hooks/use-parking-spot-detail';
import type { ParkingReview, ParkingSpotDetail } from '@/services/parking';

const mockGetParkingReviews = jest.fn();
const mockGetParkingSpotDetail = jest.fn();

jest.mock('@/services/parking', () => ({
  getParkingReviews: (...args: unknown[]) => mockGetParkingReviews(...args),
  getParkingSpotDetail: (...args: unknown[]) => mockGetParkingSpotDetail(...args),
}));

const mockGetProfileInitiate = jest.fn(() => async () => ({ data: null }));
const mockGetAvatarDownloadUrlInitiate = jest.fn(() => async () => ({ data: '' }));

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

function createHookWrapper() {
  const store = configureStore({
    reducer: (state = {}) => state,
  });

  return function Wrapper({ children }: PropsWithChildren) {
    return React.createElement(Provider, { store }, children);
  };
}

describe('parking hooks', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockGetProfileInitiate.mockImplementation(() => async () => ({ data: null }));
    mockGetAvatarDownloadUrlInitiate.mockImplementation(() => async () => ({ data: '' }));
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
      result.current.toggleSort();
    });

    expect(result.current.sortMode).toBe('rating');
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
  });
});
