import {
  _resetParkingRepository,
  getParkingRepository,
  getParkingSpotDetail,
  getParkingSpots,
  searchParkingSpots,
} from '@/services/parking';
import { MOCK_EXPLORE_ITEMS, MOCK_PARKING_DETAILS } from '@/services/parking/constants';
import { HttpParkingRepository } from '@/services/parking/http-parking-repository';
import { MockParkingRepository } from '@/services/parking/mock-parking-repository';
import type { ExploreParkingItem, ParkingSpotDetail } from '@/services/parking/types';

const mockStoreDispatch = jest.fn();

jest.mock('@/store/store', () => ({
  store: {
    dispatch: (...args: unknown[]) => mockStoreDispatch(...args),
  },
}));

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_URL: 'https://api.parkly.test',
    EXPO_PUBLIC_AUTH_MODE: 'http',
    EXPO_PUBLIC_PARKING_MODE: 'mock',
    EXPO_PUBLIC_GOOGLE_OAUTH_EXCHANGE_PATH: undefined,
  },
}));

describe('getParkingRepository — mode selection', () => {
  const envConfig = jest.requireMock('@/config/env').config as {
    EXPO_PUBLIC_PARKING_MODE: 'mock' | 'http';
  };

  beforeEach(() => {
    _resetParkingRepository();
    envConfig.EXPO_PUBLIC_PARKING_MODE = 'mock';
  });

  it('returns MockParkingRepository when mode is "mock"', () => {
    const repository = getParkingRepository();
    expect(repository).toBeInstanceOf(MockParkingRepository);
  });

  it('returns HttpParkingRepository when mode is "http"', () => {
    envConfig.EXPO_PUBLIC_PARKING_MODE = 'http';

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

    await expect(repository.searchParkingSpots()).rejects.toThrow('Parking fetch failed');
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
});

describe('getParkingSpotDetail service helper', () => {
  beforeEach(() => {
    _resetParkingRepository();
  });

  it('uses the active repository mode for parking details', async () => {
    const envConfig = jest.requireMock('@/config/env').config as {
      EXPO_PUBLIC_PARKING_MODE: 'mock' | 'http';
    };
    envConfig.EXPO_PUBLIC_PARKING_MODE = 'mock';

    jest.useFakeTimers();
    const promise = getParkingSpotDetail('1');
    await jest.runAllTimersAsync();

    await expect(promise).resolves.toEqual(MOCK_PARKING_DETAILS[0]);
    jest.useRealTimers();
  });
});
