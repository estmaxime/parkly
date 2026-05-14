import {
  _resetParkingRepository,
  createParkingListing,
  getParkingRepository,
  getParkingReviews,
  getParkingSpotDetail,
  getParkingSpots,
  searchParkingSpots,
} from '@/services/parking';
import {
  MOCK_EXPLORE_ITEMS,
  MOCK_OWNER_PARKING_ITEMS,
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
import {
  buildCreateParkingListingRequestBody,
  buildParkingSearchRequestParams,
  buildReorderParkingPhotosRequestBody,
  buildUpdateOwnerParkingPricingRequestBody,
  buildUpdateOwnerParkingRulesRequestBody,
  buildUpdateParkingPhotoMetadataRequestBody,
  parseCreateParkingListingResponse,
} from '@/store/api/parking-api';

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

  it('throws a status-aware message when dispatch returns an error without body', async () => {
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
        photoId: null,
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

  it('creates a parking listing through the create endpoint', async () => {
    mockStoreDispatch.mockResolvedValueOnce({ data: { parkingId: 'created-1' } });

    const result = await repository.createParkingListing({
      title: 'Driveway near downtown',
      description: 'Wide driveway with easy access.',
      spotType: 'driveway',
      maxVehicleSize: 'suv',
      address: '128 Garden District, Toronto',
      latitude: 43.6532,
      longitude: -79.3832,
      hourlyRate: 5,
      dailyRate: 40,
    });

    expect(result).toEqual({ parkingId: 'created-1' });
    expect(mockStoreDispatch).toHaveBeenCalledTimes(1);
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
  it('uses the backend JSON field names for create listing requests', () => {
    expect(
      buildCreateParkingListingRequestBody({
        title: 'Driveway near downtown',
        description: 'Wide driveway with easy access.',
        spotType: 'driveway',
        maxVehicleSize: 'suv',
        address: '128 Garden District, Toronto',
        latitude: 43.6532,
        longitude: -79.3832,
        hourlyRate: 5,
        dailyRate: 120,
      }),
    ).toEqual({
      address: '128 Garden District, Toronto',
      daily_rate: 120,
      description: 'Wide driveway with easy access.',
      hourly_rate: 5,
      latitude: 43.6532,
      longitude: -79.3832,
      max_vehicle_size: 'suv',
      minimum_booking_duration_hours: 1,
      no_overnight_parking: false,
      requires_call_before_arrival: false,
      requires_entry_code: false,
      spot_type: 'driveway',
      title: 'Driveway near downtown',
    });
  });

  it('uses the Swagger explore query names for coordinate search', () => {
    expect(
      buildParkingSearchRequestParams({
        desc: true,
        latitude: 48.1486,
        longitude: 17.1077,
        radiusMeters: 600,
        sortBy: 'distance',
      }),
    ).toEqual({
      desc: 'true',
      latitude: '48.1486',
      longitude: '17.1077',
      radius_m: '600',
      sort_by: 'distance',
    });
  });

  it('serializes ascending explore sorting explicitly', () => {
    expect(
      buildParkingSearchRequestParams({
        desc: false,
        latitude: 48.1486,
        longitude: 17.1077,
        radiusMeters: 600,
        sortBy: 'price',
      }),
    ).toEqual({
      desc: 'false',
      latitude: '48.1486',
      longitude: '17.1077',
      radius_m: '600',
      sort_by: 'price',
    });
  });

  it('serializes multiple vehicle filters into the shared explore query param', () => {
    expect(
      buildParkingSearchRequestParams({
        latitude: 48.1486,
        longitude: 17.1077,
        radiusMeters: 600,
        vehicleTypes: ['compact', 'suv'],
      }),
    ).toEqual({
      latitude: '48.1486',
      longitude: '17.1077',
      radius_m: '600',
      vehicle_type: 'compact,suv',
    });
  });

  it('omits search params when no coordinate center is available', () => {
    expect(buildParkingSearchRequestParams()).toBeUndefined();
  });

  it('extracts created parking IDs from common Swagger response wrappers', () => {
    expect(
      parseCreateParkingListingResponse({
        attached: {
          parking: {
            parking_id: 'parking-123',
          },
        },
      }),
    ).toEqual({ parkingId: 'parking-123' });
  });

  it('uses the Swagger owner-management field names for pricing updates', () => {
    expect(
      buildUpdateOwnerParkingPricingRequestBody({
        dailyRate: 96,
        hourlyRate: 4,
        minimumBookingDurationHours: 2,
      }),
    ).toEqual({
      daily_rate: 96,
      hourly_rate: 4,
      minimum_booking_duration_hours: 2,
    });
  });

  it('uses the Swagger owner-management field names for rules updates', () => {
    expect(
      buildUpdateOwnerParkingRulesRequestBody({
        callBeforeArrivalMinutes: null,
        entryCode: null,
        entryInstructions: 'Use left side.',
        noOvernightParking: true,
        overnightRemovalTime: '08:00:00',
        requiresCallBeforeArrival: false,
        requiresEntryCode: false,
      }),
    ).toEqual({
      call_before_arrival_minutes: null,
      entry_code: null,
      entry_instructions: 'Use left side.',
      no_overnight_parking: true,
      overnight_removal_time: '08:00',
      requires_call_before_arrival: false,
      requires_entry_code: false,
    });
  });

  it('normalizes overnight removal time to HH:mm for create listing requests', () => {
    expect(
      buildCreateParkingListingRequestBody({
        title: 'Driveway near downtown',
        description: 'Wide driveway with easy access.',
        spotType: 'driveway',
        maxVehicleSize: 'suv',
        address: '128 Garden District, Toronto',
        latitude: 43.6532,
        longitude: -79.3832,
        hourlyRate: 5,
        dailyRate: 120,
        noOvernightParking: true,
        overnightRemovalTime: '08:00:00',
      }),
    ).toEqual({
      address: '128 Garden District, Toronto',
      daily_rate: 120,
      description: 'Wide driveway with easy access.',
      hourly_rate: 5,
      latitude: 43.6532,
      longitude: -79.3832,
      max_vehicle_size: 'suv',
      minimum_booking_duration_hours: 1,
      no_overnight_parking: true,
      overnight_removal_time: '08:00',
      requires_call_before_arrival: false,
      requires_entry_code: false,
      spot_type: 'driveway',
      title: 'Driveway near downtown',
    });
  });

  it('uses the Swagger parking photo metadata field names', () => {
    expect(
      buildUpdateParkingPhotoMetadataRequestBody({
        photoId: 'photo-1',
        isCover: true,
        sortOrder: 1,
      }),
    ).toEqual({
      photo_id: 'photo-1',
      is_cover: true,
      sort_order: 1,
    });
  });

  it('uses the Swagger parking photo reorder field names', () => {
    expect(buildReorderParkingPhotosRequestBody(['photo-2', 'photo-1'])).toEqual({
      photo_ids: ['photo-2', 'photo-1'],
    });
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

  it('parses owner full rows with backend hourly_rate fields', () => {
    expect(
      parseParkingItems({
        attached: [
          {
            id: 'parking-1',
            owner_id: 'owner-1',
            title: 'Simon New Parking',
            address: 'Kyiv',
            latitude: 50.4500336,
            longitude: 30.5241361,
            spot_type: 'garage',
            max_vehicle_size: 'van',
            hourly_rate: 5.6,
            daily_rate: 134.4,
          },
        ],
      }),
    ).toEqual([
      expect.objectContaining({
        addressShort: 'Kyiv',
        id: 'parking-1',
        maxVehicleSize: 'van',
        priceFrom: 5.6,
        title: 'Simon New Parking',
      }),
    ]);
  });

  it('parses explore rows that expose hourly and daily rate fields', () => {
    expect(
      parseParkingItems({
        attached: [
          {
            id: 'parking-1',
            title: 'Simon New Parking',
            address_short: 'Kyiv',
            lat: 50.4500336,
            lng: 30.5241361,
            hourly: 5.6,
            daily: 134.4,
          },
        ],
      }),
    ).toEqual([
      expect.objectContaining({
        addressShort: 'Kyiv',
        id: 'parking-1',
        priceFrom: 5.6,
        title: 'Simon New Parking',
      }),
    ]);
  });

  it('parses explore cover photos from IDs, URLs, and photo collections', () => {
    expect(
      parseParkingItems({
        attached: [
          {
            id: 'parking-cover-id',
            title: 'Cover ID Parking',
            address_short: 'Kyiv',
            lat: 50.4500336,
            lng: 30.5241361,
            hourly: 5.6,
            cover_photo_id: 'parking-photo-1',
          },
          {
            id: 'parking-direct-url',
            title: 'Direct URL Parking',
            address_short: 'Kyiv',
            lat: 50.4500336,
            lng: 30.5241361,
            hourly: 5.6,
            photo_url: 'https://cdn.parkly.test/direct.jpg',
          },
          {
            id: 'parking-photo-list',
            title: 'Photo List Parking',
            address_short: 'Kyiv',
            lat: 50.4500336,
            lng: 30.5241361,
            hourly: 5.6,
            photos: [
              { id: 'parking-photo-2', is_cover: false, sort_order: 2 },
              { id: 'parking-photo-3', is_cover: true, sort_order: 1 },
            ],
          },
        ],
      }).map((item) => item.coverPhotoId),
    ).toEqual(['parking-photo-1', 'https://cdn.parkly.test/direct.jpg', 'parking-photo-3']);
  });

  it('falls back to daily rates when an hourly rate is missing', () => {
    expect(
      parseParkingItems({
        attached: [
          {
            id: 'parking-1',
            title: 'Daily Only Parking',
            address: 'Kyiv',
            latitude: 50.4500336,
            longitude: 30.5241361,
            daily_rate: 120,
          },
        ],
      }),
    ).toEqual([
      expect.objectContaining({
        id: 'parking-1',
        priceFrom: 5,
        title: 'Daily Only Parking',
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

  it('parses nested owner details from parking details', () => {
    expect(
      parseParkingSpotDetail({
        attached: {
          id: 'parking-1',
          title: 'Old Town Garage',
          address: 'Main Square 1',
          latitude: '48.1486',
          longitude: '17.1077',
          hourly_rate: '4.5',
          owner: {
            id: 'owner-1',
            firstname: 'Dimon',
            lastname: 'Owner',
            avatar_url: 'https://cdn.parkly.test/owner.jpg',
          },
        },
      })?.owner,
    ).toEqual({
      id: 'owner-1',
      name: 'Dimon Owner',
      avatarUrl: 'https://cdn.parkly.test/owner.jpg',
      photoId: null,
      isOnline: false,
      statusLabel: 'Parking host',
    });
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

  it('filters mock explore items by selected vehicle sizes', async () => {
    const promise = repository.searchParkingSpots({
      vehicleTypes: ['compact', 'suv'],
    });
    await jest.runAllTimersAsync();

    await expect(promise).resolves.toEqual(
      expect.arrayContaining([
        expect.objectContaining({ id: '2', maxVehicleSize: 'compact' }),
        expect.objectContaining({ id: '3', maxVehicleSize: 'suv' }),
      ]),
    );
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

  it('adds created listings to the mock owner list', async () => {
    const createPromise = repository.createParkingListing({
      title: 'Fresh Listing',
      description: 'New mock listing.',
      spotType: 'garage',
      maxVehicleSize: 'compact',
      address: '10 Mock St',
      latitude: 10,
      longitude: 20,
      hourlyRate: 7,
      dailyRate: 50,
    });
    await jest.runOnlyPendingTimersAsync();

    const created = await createPromise;
    const listPromise = repository.listOwnerParkingSpots('owner-1');
    await jest.runOnlyPendingTimersAsync();

    await expect(listPromise).resolves.toEqual([
      expect.objectContaining({
        id: created.parkingId,
        title: 'Fresh Listing',
      }),
      ...MOCK_OWNER_PARKING_ITEMS,
    ]);
  });
});

describe('createParkingListing service helper', () => {
  beforeEach(() => {
    _resetParkingRepository();
  });

  it('uses the active repository mode for listing creation', async () => {
    const envConfig = jest.requireMock('@/config/env').config as {
      EXPO_PUBLIC_API_MODE: 'mock' | 'http';
    };
    envConfig.EXPO_PUBLIC_API_MODE = 'mock';

    jest.useFakeTimers();
    const promise = createParkingListing({
      title: 'Service Listing',
      description: 'Created through service helper.',
      spotType: 'driveway',
      maxVehicleSize: 'suv',
      address: '10 Service St',
      latitude: 10,
      longitude: 20,
      hourlyRate: 6,
      dailyRate: 44,
    });
    await jest.runAllTimersAsync();

    await expect(promise).resolves.toEqual({ parkingId: expect.stringContaining('mock-created-') });
    jest.useRealTimers();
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
