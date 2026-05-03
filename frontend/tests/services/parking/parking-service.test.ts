import {
  _resetParkingRepository,
  getParkingRepository,
  getParkingReviews,
  getParkingSpotDetail,
  getParkingSpots,
  searchParkingSpots,
} from '@/services/parking';
import {
  MOCK_EXPLORE_ITEMS,
  MOCK_PARKING_DETAILS,
  MOCK_PARKING_REVIEWS,
} from '@/services/parking/constants';
import { HttpParkingRepository } from '@/services/parking/http-parking-repository';
import { MockParkingRepository } from '@/services/parking/mock-parking-repository';
import { parseParkingItems, parseParkingSpotDetail } from '@/services/parking/parsers';
import type {
  ExploreParkingItem,
  ParkingReview,
  ParkingSpotDetail,
} from '@/services/parking/types';
import { buildParkingSearchRequestParams } from '@/store/api/parking-api';

const mockStoreDispatch = jest.fn();

jest.mock('@/store/store', () => ({
  store: {
    dispatch: (...args: unknown[]) => mockStoreDispatch(...args),
  },
}));

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_URL: 'https://api.parkly.test',
    EXPO_PUBLIC_API_MODE: 'mock',
  },
}));

describe('getParkingRepository — mode selection', () => {
  const envConfig = jest.requireMock('@/config/env').config as {
    EXPO_PUBLIC_API_MODE: 'mock' | 'http';
  };

  beforeEach(() => {
    _resetParkingRepository();
    envConfig.EXPO_PUBLIC_API_MODE = 'mock';
  });

  it('returns MockParkingRepository when mode is "mock"', () => {
    const repository = getParkingRepository();
    expect(repository).toBeInstanceOf(MockParkingRepository);
  });

  it('returns HttpParkingRepository when mode is "http"', () => {
    envConfig.EXPO_PUBLIC_API_MODE = 'http';

    const repository = getParkingRepository();
    expect(repository).toBeInstanceOf(HttpParkingRepository);
  });

  it('returns the same instance on repeated calls (singleton)', () => {
    const first = getParkingRepository();
    const second = getParkingRepository();
    expect(first).toBe(second);
  });

  it('returns a fresh instance after reset', () => {
    const first = getParkingRepository();
    _resetParkingRepository();
    const second = getParkingRepository();
    expect(first).not.toBe(second);
  });

  it('keeps getParkingSpots compatibility alias for searchParkingSpots', () => {
    expect(getParkingSpots).toBe(searchParkingSpots);
  });
});

describe('HttpParkingRepository — contract', () => {
  let repository: HttpParkingRepository;

  beforeEach(() => {
    mockStoreDispatch.mockReset();
    repository = new HttpParkingRepository(mockStoreDispatch as never);
  });

  it('throws a fallback message when dispatch returns an error without body', async () => {
    mockStoreDispatch.mockResolvedValueOnce({ error: { status: 500 } });

    await expect(repository.searchParkingSpots()).rejects.toThrow(
      'Unable to load parking spots right now. Please try again.',
    );
  });

  it('throws with backend message when dispatch returns error.data.message', async () => {
    mockStoreDispatch.mockResolvedValueOnce({
      error: { status: 500, data: { message: 'Backend failure' } },
    });

    await expect(repository.searchParkingSpots()).rejects.toThrow('Backend failure');
  });

  it('returns payload data when dispatch succeeds with no search params', async () => {
    const payload: ExploreParkingItem[] = [
      {
        id: 'ok-1',
        title: 'OK Parking',
        addressShort: '1 Main St',
        latitude: 10,
        longitude: 20,
        priceFrom: 3,
        pricingMode: 'per_hour',
        ratingAvg: 4.1,
        ratingCount: 5,
        distanceMeters: 100,
        coverPhotoId: null,
      },
    ];

    mockStoreDispatch.mockResolvedValueOnce({ data: payload });

    const spots = await repository.searchParkingSpots();
    expect(spots).toEqual(payload);
  });

  it('returns a parking detail record when the detail dispatch succeeds', async () => {
    const payload: ParkingSpotDetail = {
      id: 'detail-1',
      title: 'Detailed Parking',
      addressShort: '1 Main St',
      addressFull: '1 Main St, San Francisco, CA',
      description: 'Secure parking near downtown.',
      latitude: 10,
      longitude: 20,
      priceFrom: 6,
      pricingMode: 'per_hour',
      ratingAvg: 4.4,
      ratingCount: 12,
      distanceMeters: 200,
      photoUrls: [],
      owner: {
        id: 'owner-1',
        name: 'Owner',
        avatarUrl: null,
        isOnline: false,
        statusLabel: 'Parking host',
      },
      features: [],
      availabilityLabel: 'Available Now',
    };

    mockStoreDispatch.mockResolvedValueOnce({ data: payload });

    const detail = await repository.getParkingSpotDetail('detail-1');
    expect(detail).toEqual(payload);
  });

  it('returns parking reviews when the reviews dispatch succeeds', async () => {
    const payload: ParkingReview[] = [
      {
        id: 'review-1',
        parkingId: 'detail-1',
        rating: 5,
        comment: 'Easy access.',
        createdAt: '2026-04-20T10:00:00.000Z',
        relativeTimeLabel: '4 days ago',
        author: {
          id: 'user-1',
          name: 'Ava R.',
          avatarUrl: null,
        },
        isVerified: true,
        tags: ['Easy to find'],
      },
    ];

    mockStoreDispatch.mockResolvedValueOnce({ data: payload });

    const reviews = await repository.getParkingReviews('detail-1');
    expect(reviews).toEqual(payload);
  });

  it('applies distance filtering when search params are provided', async () => {
    const payload: ExploreParkingItem[] = [
      {
        id: 'a',
        title: 'A',
        addressShort: 'A',
        latitude: 0,
        longitude: 0.001,
        priceFrom: 1,
        pricingMode: 'per_hour',
        ratingAvg: 0,
        ratingCount: 0,
        distanceMeters: 0,
        coverPhotoId: null,
      },
      {
        id: 'b',
        title: 'B',
        addressShort: 'B',
        latitude: 0,
        longitude: 0.005,
        priceFrom: 1,
        pricingMode: 'per_hour',
        ratingAvg: 0,
        ratingCount: 0,
        distanceMeters: 0,
        coverPhotoId: null,
      },
      {
        id: 'c',
        title: 'C',
        addressShort: 'C',
        latitude: 0,
        longitude: 0.01,
        priceFrom: 1,
        pricingMode: 'per_hour',
        ratingAvg: 0,
        ratingCount: 0,
        distanceMeters: 0,
        coverPhotoId: null,
      },
    ];

    mockStoreDispatch.mockResolvedValueOnce({ data: payload });

    const spots = await repository.searchParkingSpots({
      latitude: 0,
      longitude: 0,
      radiusMeters: 600,
    });

    expect(spots.map((spot) => spot.id)).toEqual(['a', 'b']);
  });
});

describe('parking API request mapping', () => {
  it('uses the Swagger explore query names for coordinate search', () => {
    expect(
      buildParkingSearchRequestParams({
        latitude: 48.1486,
        longitude: 17.1077,
        radiusMeters: 600,
      }),
    ).toEqual({
      latitude: '48.1486',
      longitude: '17.1077',
      radius_m: '600',
    });
  });

  it('omits search params when no coordinate center is available', () => {
    expect(buildParkingSearchRequestParams()).toBeUndefined();
  });
});

describe('parking response parsing', () => {
  it('accepts empty explore responses as a valid empty result', () => {
    expect(parseParkingItems({ attached: [] })).toEqual([]);
    expect(parseParkingItems({ attached: { items: [] } })).toEqual([]);
  });

  it('parses wrapped explore rows with parking records and distance metadata', () => {
    expect(
      parseParkingItems({
        attached: {
          records: [
            {
              distance_m: 128.5,
              parking: {
                id: 'parking-1',
                title: 'Old Town Garage',
                address: 'Main Square 1',
                latitude: '48.1486',
                longitude: '17.1077',
                hourly_rate: '4.5',
              },
            },
          ],
        },
      }),
    ).toEqual([
      expect.objectContaining({
        addressShort: 'Main Square 1',
        distanceMeters: 128.5,
        id: 'parking-1',
        latitude: 48.1486,
        longitude: 17.1077,
        priceFrom: 4.5,
        title: 'Old Town Garage',
      }),
    ]);
  });

  it('parses minimum booking duration from parking details', () => {
    expect(
      parseParkingSpotDetail({
        attached: {
          id: 'parking-1',
          title: 'Old Town Garage',
          address: 'Main Square 1',
          latitude: '48.1486',
          longitude: '17.1077',
          hourly_rate: '4.5',
          minimum_booking_duration_hours: 1,
        },
      }),
    ).toEqual(
      expect.objectContaining({
        id: 'parking-1',
        minimumBookingDurationHours: 1,
      }),
    );
  });
});

describe('MockParkingRepository', () => {
  let repository: MockParkingRepository;

  beforeEach(() => {
    repository = new MockParkingRepository();
    jest.useFakeTimers();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('resolves with mock explore items', async () => {
    const promise = repository.searchParkingSpots();
    await jest.runAllTimersAsync();

    const spots = await promise;
    expect(spots).toEqual(MOCK_EXPLORE_ITEMS);
  });

  it('returns nearest spots when radius has no matches', async () => {
    const promise = repository.searchParkingSpots({
      latitude: 0,
      longitude: 0,
      radiusMeters: 10,
    });
    await jest.runAllTimersAsync();

    const spots = await promise;
    expect(spots.length).toBeGreaterThan(0);
    expect(spots.length).toBeLessThanOrEqual(8);
  });

  it('resolves parking details from the mock dataset', async () => {
    const promise = repository.getParkingSpotDetail('1');
    await jest.runAllTimersAsync();

    const detail = await promise;
    expect(detail).toEqual(MOCK_PARKING_DETAILS[0]);
  });

  it('resolves parking reviews from the mock dataset', async () => {
    const promise = repository.getParkingReviews('1');
    await jest.runAllTimersAsync();

    const reviews = await promise;
    expect(reviews).toEqual(MOCK_PARKING_REVIEWS.filter((review) => review.parkingId === '1'));
  });
});

describe('getParkingSpotDetail service helper', () => {
  beforeEach(() => {
    _resetParkingRepository();
  });

  it('uses the active repository mode for parking details', async () => {
    const envConfig = jest.requireMock('@/config/env').config as {
      EXPO_PUBLIC_API_MODE: 'mock' | 'http';
    };
    envConfig.EXPO_PUBLIC_API_MODE = 'mock';

    jest.useFakeTimers();
    const promise = getParkingSpotDetail('1');
    await jest.runAllTimersAsync();

    await expect(promise).resolves.toEqual(MOCK_PARKING_DETAILS[0]);
    jest.useRealTimers();
  });
});

describe('getParkingReviews service helper', () => {
  beforeEach(() => {
    _resetParkingRepository();
  });

  it('uses the active repository mode for parking reviews', async () => {
    const envConfig = jest.requireMock('@/config/env').config as {
      EXPO_PUBLIC_API_MODE: 'mock' | 'http';
    };
    envConfig.EXPO_PUBLIC_API_MODE = 'mock';

    jest.useFakeTimers();
    const promise = getParkingReviews('1');
    await jest.runAllTimersAsync();

    await expect(promise).resolves.toEqual(
      MOCK_PARKING_REVIEWS.filter((review) => review.parkingId === '1'),
    );
    jest.useRealTimers();
  });
});
