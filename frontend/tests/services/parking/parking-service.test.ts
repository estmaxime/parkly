import {
  _resetParkingRepository,
  createParkingListing,
  createReview,
  deleteOwnerParkingListing,
  deleteParkingPhoto,
  getOwnerParkingSpotDetails,
  getParkingRepository,
  getParkingReviews,
  getParkingSpotDetail,
  getParkingSpots,
  listOwnerParkingSpots,
  reorderParkingPhotos,
  searchParkingSpots,
  updateOwnerParkingPricing,
  updateOwnerParkingRules,
  updateParkingPhotoMetadata,
  uploadParkingPhoto,
} from '@/services/parking';
import { trackParkingSearch, trackParkingSearchFailed } from '@/services/parking/analytics';
import {
  MOCK_EXPLORE_ITEMS,
  MOCK_OWNER_PARKING_ITEMS,
  MOCK_PARKING_DETAILS,
  MOCK_PARKING_REVIEWS,
} from '@/services/parking/constants';
import { HttpParkingRepository } from '@/services/parking/http-parking-repository';
import { MockParkingRepository } from '@/services/parking/mock-parking-repository';
import {
  parseOwnerParkingSpotDetails,
  parseParkingItems,
  parseParkingPhotoMetadata,
  parseParkingRecord,
  parseParkingReviews,
  parseParkingSpotDetail,
} from '@/services/parking/parsers';
import type {
  ExploreParkingItem,
  OwnerParkingSpot,
  OwnerParkingSpotDetails,
  ParkingPhotoMetadata,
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
const mockLogCustomEvent = jest.fn();

jest.mock('@/store/store', () => ({
  store: {
    dispatch: (...args: unknown[]) => mockStoreDispatch(...args),
  },
}));

jest.mock('@/services/firebase/analytics', () => ({
  logCustomEvent: (...args: unknown[]) => mockLogCustomEvent(...args),
}));

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_URL: 'https://api.parkly.test',
    EXPO_PUBLIC_API_MODE: 'mock',
  },
}));

const createListingInput = {
  title: 'Driveway near downtown',
  description: 'Wide driveway with easy access.',
  spotType: 'driveway' as const,
  maxVehicleSize: 'suv' as const,
  address: '128 Garden District, Toronto',
  latitude: 43.6532,
  longitude: -79.3832,
  hourlyRate: 5,
  dailyRate: 40,
};

type MutableMockParkingRepository = {
  deleteOwnerParkingListing: (parkingId: string) => Promise<void>;
  ownerDetails: OwnerParkingSpotDetails[];
  ownerSpots: OwnerParkingSpot[];
};

describe('parking analytics', () => {
  beforeEach(() => {
    mockLogCustomEvent.mockReset();
  });

  it('tracks successful parking searches with and without coordinate centers', () => {
    trackParkingSearch({ latitude: 10, longitude: 20, radiusMeters: 500 }, 3);
    trackParkingSearch({ latitude: 10, radiusMeters: 250 }, 1);

    expect(mockLogCustomEvent).toHaveBeenNthCalledWith(1, 'parking_search', {
      has_location: true,
      radius_meters: 500,
      result_count: 3,
    });
    expect(mockLogCustomEvent).toHaveBeenNthCalledWith(2, 'parking_search', {
      has_location: false,
      radius_meters: 250,
      result_count: 1,
    });
  });

  it('tracks failed parking searches with nullable radius metadata', () => {
    trackParkingSearchFailed(undefined);
    trackParkingSearchFailed({ latitude: 10, longitude: 20 });

    expect(mockLogCustomEvent).toHaveBeenNthCalledWith(1, 'parking_search_failed', {
      has_location: false,
      radius_meters: null,
    });
    expect(mockLogCustomEvent).toHaveBeenNthCalledWith(2, 'parking_search_failed', {
      has_location: true,
      radius_meters: null,
    });
  });
});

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

  it('uses the generic parking fetch message for not found search responses', async () => {
    mockStoreDispatch.mockResolvedValueOnce({
      error: { status: 404, data: { message: 'Not Found' } },
    });

    await expect(repository.searchParkingSpots()).rejects.toThrow(
      'Unable to load parking spots right now. Please try again.',
    );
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

  it('returns an empty list when search dispatch succeeds without data', async () => {
    mockStoreDispatch.mockResolvedValueOnce({});

    await expect(repository.searchParkingSpots()).resolves.toEqual([]);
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

    const result = await repository.createParkingListing(createListingInput);

    expect(result).toEqual({ parkingId: 'created-1' });
    expect(mockStoreDispatch).toHaveBeenCalledTimes(1);
  });

  it('uploads at most five photos after creating a listing with photos', async () => {
    mockStoreDispatch.mockResolvedValueOnce({ data: { parkingId: 'created-with-photos' } });
    mockStoreDispatch.mockResolvedValueOnce({ data: undefined });

    await expect(
      repository.createParkingListing({
        ...createListingInput,
        photos: Array.from({ length: 6 }, (_, index) => ({
          uri: `file:///photo-${index + 1}.jpg`,
        })),
      }),
    ).resolves.toEqual({ parkingId: 'created-with-photos' });

    expect(mockStoreDispatch).toHaveBeenCalledTimes(2);
  });

  it('throws when a photo listing creation response omits the parking ID', async () => {
    mockStoreDispatch.mockResolvedValueOnce({ data: { parkingId: null } });

    await expect(
      repository.createParkingListing({
        ...createListingInput,
        photos: [{ uri: 'file:///photo.jpg' }],
      }),
    ).rejects.toThrow('Parking listing was created, but the response did not include an ID.');
  });

  it('delegates owner detail and mutation methods to their API endpoints', async () => {
    const ownerDetail = {
      ...MOCK_PARKING_DETAILS[0],
      callBeforeArrivalMinutes: 15,
      dailyRate: 40,
      entryCode: '1234',
      entryInstructions: 'Use gate.',
      hourlyRate: 5,
      minimumBookingDurationHours: 1,
      noOvernightParking: false,
      overnightRemovalTime: null,
      photos: [],
      requiresCallBeforeArrival: false,
      requiresEntryCode: true,
      totalBookings: 2,
    };
    const uploadedPhoto: ParkingPhotoMetadata = {
      id: 'photo-1',
      isCover: true,
      photoId: 'photo-1',
      sortOrder: 1,
      url: 'https://cdn.parkly.test/photo.jpg',
    };

    mockStoreDispatch
      .mockResolvedValueOnce({ data: ownerDetail })
      .mockResolvedValueOnce({ data: undefined })
      .mockResolvedValueOnce({ data: undefined })
      .mockResolvedValueOnce({ data: undefined })
      .mockResolvedValueOnce({ data: uploadedPhoto })
      .mockResolvedValueOnce({ data: undefined })
      .mockResolvedValueOnce({ data: undefined })
      .mockResolvedValueOnce({ data: undefined })
      .mockResolvedValueOnce({ data: { reviewId: 'review-1' } })
      .mockResolvedValueOnce({ data: [MOCK_OWNER_PARKING_ITEMS[0]] });

    await expect(repository.getOwnerParkingSpotDetails('owner-1')).resolves.toEqual(ownerDetail);
    await expect(repository.updateOwnerParkingPricing('owner-1', { hourlyRate: 7 })).resolves.toBe(
      undefined,
    );
    await expect(
      repository.updateOwnerParkingRules('owner-1', { requiresEntryCode: false }),
    ).resolves.toBe(undefined);
    await expect(
      repository.updateParkingPhotoMetadata('owner-1', { photoId: 'photo-1', isCover: true }),
    ).resolves.toBe(undefined);
    await expect(
      repository.uploadParkingPhoto('owner-1', { uri: 'file:///new.jpg' }),
    ).resolves.toBe(uploadedPhoto);
    await expect(repository.deleteParkingPhoto('owner-1', 'photo-1')).resolves.toBe(undefined);
    await expect(repository.reorderParkingPhotos('owner-1', ['photo-2', 'photo-1'])).resolves.toBe(
      undefined,
    );
    await expect(repository.deleteOwnerParkingListing('owner-1')).resolves.toBe(undefined);
    await expect(
      repository.createReview({
        parkingId: 'owner-1',
        rating: 5,
        reviewText: 'Great.',
        easyAccess: true,
        safe: true,
        accurateListing: true,
        greatHost: false,
        clean: true,
      }),
    ).resolves.toEqual({ reviewId: 'review-1' });
    await expect(repository.listOwnerParkingSpots('owner-1', { limit: 1 }, true)).resolves.toEqual([
      MOCK_OWNER_PARKING_ITEMS[0],
    ]);

    expect(mockStoreDispatch).toHaveBeenCalledTimes(10);
  });

  it('uses the default non-forced owner list query options', async () => {
    mockStoreDispatch.mockResolvedValueOnce({ data: [] });

    await expect(repository.listOwnerParkingSpots('owner-1')).resolves.toEqual([]);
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
    expect(spots[0]?.distanceMeters).toBeCloseTo(111, 0);
    expect(spots[1]?.distanceMeters).toBeCloseTo(556, 0);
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

  it('rejects invalid parking records and uses fallback defaults for sparse valid records', () => {
    expect(parseParkingRecord(null)).toBeNull();
    expect(parseParkingRecord({ id: 'missing-coordinates' })).toBeNull();
    expect(parseParkingRecord({ latitude: 10, longitude: 20 })).toBeNull();

    expect(parseParkingRecord({ latitude: 10, longitude: 20 }, 'fallback-id')).toEqual(
      expect.objectContaining({
        addressShort: 'Address unavailable',
        coverPhotoId: null,
        id: 'fallback-id',
        maxVehicleSize: null,
        priceFrom: 0,
        pricingMode: 'per_hour',
        ratingAvg: 0,
        ratingCount: 0,
        title: 'Parking spot',
      }),
    );

    expect(
      parseParkingRecord({ id: 'empty-address', address: {}, latitude: 10, longitude: 20 }),
    ).toEqual(
      expect.objectContaining({
        addressShort: 'Address unavailable',
      }),
    );
  });

  it('extracts explore records from direct arrays and ignores non-object payloads', () => {
    expect(parseParkingItems('not a payload')).toEqual([]);
    expect(parseParkingItems({ attached: null, data: {}, result: {} })).toEqual([]);
    expect(
      parseParkingItems([
        {
          ID: 99,
          name: 'Array Parking',
          address: {
            street: 'Stone Street',
            city: 'Old Town',
            country: 'Slovakia',
          },
          location: {
            lat: '48.1',
            lon: '17.2',
          },
          Rate: {
            DailyRate: 48,
          },
          rating_count: '11',
          distance_km: 1.25,
          maxVehicleSize: 'truck',
        },
      ]),
    ).toEqual([
      expect.objectContaining({
        addressShort: 'Stone Street, Old Town',
        distanceMeters: 1250,
        id: '99',
        maxVehicleSize: null,
        priceFrom: 2,
        searchText: expect.stringContaining('slovakia'),
      }),
    ]);
  });

  it('parses detail photos from strings, URL records, invalid records, and photo ID fallbacks', () => {
    const detail = parseParkingSpotDetail({
      data: {
        id: 'detail-with-photos',
        title: 'Photo Detail',
        address: {
          street: 'Photo Street',
          city: 'Gallery City',
          country: 'Slovakia',
        },
        location: {
          latitude: 48.1,
          longitude: 17.2,
        },
        pricing_details: {
          pricePerDay: '72',
        },
        photos: [
          ' https://cdn.parkly.test/cover.jpg ',
          null,
          {},
          {
            download_url: 'https://cdn.parkly.test/second.jpg',
            is_cover: 'false',
            sort_order: '2',
          },
        ],
      },
    });

    expect(detail).toEqual(
      expect.objectContaining({
        addressFull: 'Photo Street, Gallery City, Slovakia',
        addressShort: 'Photo Street, Gallery City',
        coverPhotoId: 'https://cdn.parkly.test/cover.jpg',
        photoUrls: ['https://cdn.parkly.test/cover.jpg', 'https://cdn.parkly.test/second.jpg'],
        priceFrom: 3,
      }),
    );

    expect(
      parseParkingSpotDetail({
        result: {
          id: 'detail-with-photo-ids',
          address: 'Photo IDs',
          latitude: 1,
          longitude: 2,
          photo_ids: ['photo-a', '', 'photo-b'],
        },
      }),
    ).toEqual(
      expect.objectContaining({
        coverPhotoId: 'photo-a',
        photoUrls: ['photo-a', 'photo-b'],
      }),
    );
  });

  it('normalizes feature labels and kinds from amenities, booleans, spot type, and vehicle size', () => {
    const detail = parseParkingSpotDetail({
      attached: {
        id: 'feature-rich',
        address: 'Feature Street',
        latitude: 1,
        longitude: 2,
        hourly_rate: 4,
        amenities: [
          'cctv',
          'camera security',
          'fits suv',
          'well_lit',
          'fits suvs',
          'van',
          'compact',
          'requires entry code',
          'requires call before arrival',
          'no overnight parking',
          'secure gate',
          'street parking',
          { label: 'Phone support' },
          {},
          null,
        ],
        cctv: 1,
        wellLit: 'online',
        gated: true,
        paved: 'yes',
        rules: {
          requires_entry_code: 'yes',
          requiresCallBeforeArrival: true,
          noOvernightParking: true,
        },
        spot_type: 'street',
        max_vehicle_size: 'compact',
      },
    });

    expect(detail?.features).toEqual([
      { id: 'cctv-24-7', label: 'CCTV 24/7', kind: 'camera' },
      { id: 'fits-suvs', label: 'Fits SUVs', kind: 'car' },
      { id: 'well-lit', label: 'Well Lit', kind: 'sun' },
      { id: 'fits-vans', label: 'Fits Vans', kind: 'car' },
    ]);

    for (const maxVehicleSize of ['suv', 'van', 'truck'] as const) {
      expect(
        parseParkingSpotDetail({
          attached: {
            id: `vehicle-${maxVehicleSize}`,
            address: 'Vehicle Street',
            latitude: 1,
            longitude: 2,
            max_vehicle_size: maxVehicleSize,
          },
        }),
      ).toEqual(expect.objectContaining({ id: `vehicle-${maxVehicleSize}` }));
    }
  });

  it('parses detail numeric IDs, online owner fallbacks, and distance kilometers', () => {
    expect(
      parseParkingSpotDetail({
        attached: {
          ID: 501,
          address: 'Numeric Street',
          latitude: 1,
          longitude: 2,
          distance_km: 2.5,
          owner: {
            id: 'owner-online',
            is_online: 1,
          },
        },
      }),
    ).toEqual(
      expect.objectContaining({
        distanceMeters: 2500,
        id: '501',
        owner: expect.objectContaining({
          isOnline: true,
          statusLabel: 'Online now',
        }),
      }),
    );

    expect(
      parseParkingSpotDetail({
        attached: {
          address: 'No ID Street',
          latitude: 1,
          longitude: 2,
        },
      }),
    ).toBeNull();

    expect(
      parseParkingSpotDetail({
        attached: {
          id: 'indeterminate-online',
          address: 'Indeterminate Street',
          latitude: 1,
          longitude: 2,
          owner: {
            online: 2,
          },
        },
      })?.owner,
    ).toEqual(
      expect.objectContaining({
        isOnline: false,
        name: 'Parking host',
      }),
    );
  });

  it('parses parking photo metadata wrappers and invalid metadata payloads', () => {
    expect(parseParkingPhotoMetadata(null, 'parking-1')).toBeNull();
    expect(parseParkingPhotoMetadata({ attached: {} }, 'parking-1')).toBeNull();
    expect(
      parseParkingPhotoMetadata(
        {
          attached: {
            downloadUrl: 'https://cdn.parkly.test/upload.jpg',
            cover: 0,
            order: '3',
          },
        },
        'parking-1',
      ),
    ).toEqual({
      id: 'parking-1-photo-3',
      isCover: false,
      photoId: null,
      sortOrder: 3,
      url: 'https://cdn.parkly.test/upload.jpg',
    });
    expect(parseParkingPhotoMetadata({ id: 'photo-id', sortOrder: 2 }, 'parking-1')).toEqual({
      id: 'photo-id',
      isCover: false,
      photoId: 'photo-id',
      sortOrder: 2,
      url: null,
    });
  });

  it('parses owner parking details with explicit fields and default fallbacks', () => {
    expect(parseOwnerParkingSpotDetails(null)).toBeNull();
    expect(parseOwnerParkingSpotDetails({ id: 'missing-coordinates' })).toBeNull();

    expect(
      parseOwnerParkingSpotDetails({
        details: {
          id: 'owner-detail-explicit',
          title: 'Owner Detail',
          address: 'Owner Street',
          latitude: 1,
          longitude: 2,
          hourly_rate: 6,
          daily_rate: 60,
          minimumBookingDurationHours: 3,
          requires_entry_code: 'true',
          entry_code: '4321',
          requires_call_before_arrival: 'false',
          call_before_arrival_minutes: '20',
          entry_instructions: 'Use the left bay.',
          no_overnight_parking: 'no',
          overnight_removal_time: '07:30',
          parking_photos: [{ photo_id: 'owner-photo-1' }],
          total_bookings: '9',
        },
      }),
    ).toEqual(
      expect.objectContaining({
        callBeforeArrivalMinutes: 20,
        dailyRate: 60,
        entryCode: '4321',
        entryInstructions: 'Use the left bay.',
        hourlyRate: 6,
        minimumBookingDurationHours: 3,
        noOvernightParking: false,
        overnightRemovalTime: '07:30',
        photos: [
          {
            id: 'owner-photo-1',
            isCover: true,
            photoId: 'owner-photo-1',
            sortOrder: 1,
            url: null,
          },
        ],
        requiresCallBeforeArrival: false,
        requiresEntryCode: true,
        totalBookings: 9,
      }),
    );

    expect(
      parseOwnerParkingSpotDetails({
        attached: {
          id: 'owner-detail-defaults',
          address: 'Default Street',
          latitude: 1,
          longitude: 2,
          price: 4,
        },
      }),
    ).toEqual(
      expect.objectContaining({
        dailyRate: 96,
        entryInstructions: 'Park on the left side, watch out for the low curb...',
        minimumBookingDurationHours: 1,
        noOvernightParking: false,
        requiresCallBeforeArrival: false,
        requiresEntryCode: false,
        totalBookings: 0,
      }),
    );

    expect(
      parseOwnerParkingSpotDetails({
        attached: {
          id: 'owner-detail-daily-only',
          address: 'Daily Only Street',
          latitude: 1,
          longitude: 2,
          daily_rate: 48,
          requires_entry_code: 'maybe',
        },
      }),
    ).toEqual(
      expect.objectContaining({
        dailyRate: 48,
        hourlyRate: 2,
        requiresEntryCode: false,
      }),
    );
  });

  it('parses parking reviews from supported wrappers and relative-time fallbacks', () => {
    const now = Date.parse('2026-05-22T12:00:00.000Z');
    jest.spyOn(Date, 'now').mockReturnValue(now);

    expect(parseParkingReviews('not a payload', 'parking-1')).toEqual([]);
    expect(parseParkingReviews({ attached: { ignored: true } }, 'parking-1')).toEqual([]);
    expect(parseParkingReviews([null, { id: 'missing-rating' }], 'parking-1')).toEqual([]);

    const reviews = parseParkingReviews(
      {
        data: {
          reviews: [
            {
              ID: 123,
              stars: '6',
              created_at: '2026-05-22T11:00:00.000Z',
              user_id: 'user-top-level',
              username: 'Top Level User',
              avatar_url: 'https://cdn.parkly.test/user.jpg',
              is_verified: 'yes',
              review_text: 'Great spot.',
              tags: ['Easy', { value: 'Covered' }, {}, null],
              easy_access: true,
              safe: true,
              accurateListing: true,
              greatHost: true,
              clean: true,
            },
            {
              review_id: 'review-low',
              rating: 0,
              date: '2026-05-21T12:00:00.000Z',
              parking_id: 'parking-from-record',
              reviewer: {
                id: 'reviewer-1',
                first_name: 'Nested',
                last_name: 'Reviewer',
              },
              verified: 0,
              body: 'Okay.',
            },
            {
              reviewId: 'review-days',
              score: 4.2,
              timestamp: '2026-05-19T12:00:00.000Z',
              author: {
                userId: 'author-1',
                display_name: 'Author Name',
              },
              booking_verified: 'no',
            },
            {
              id: 'review-weeks',
              rating_value: 4,
              createdAt: '2026-05-08T12:00:00.000Z',
              relative_time: 'Two weeks ago',
            },
            {
              id: 'review-one-week',
              rating: 5,
              createdAt: '2026-05-15T12:00:00.000Z',
            },
            {
              id: 'review-two-weeks',
              rating: 5,
              createdAt: '2026-05-08T12:00:00.000Z',
            },
            {
              id: 'review-one-month',
              rating: 5,
              createdAt: '2026-04-10T12:00:00.000Z',
            },
            {
              id: 'review-months',
              rating: 5,
              createdAt: '2026-02-01T12:00:00.000Z',
            },
            {
              id: 'review-invalid-date',
              rating: 5,
              createdAt: 'not a date',
            },
            {
              id: 'review-no-date',
              rating: 5,
            },
            {
              rating: 4,
              createdAt: '2026-05-22T10:00:00.000Z',
            },
          ],
        },
      },
      'parking-1',
    );

    expect(reviews).toEqual([
      expect.objectContaining({
        id: '123',
        rating: 5,
        relativeTimeLabel: 'Today',
        author: {
          id: 'user-top-level',
          name: 'Top Level User',
          avatarUrl: 'https://cdn.parkly.test/user.jpg',
        },
        isVerified: true,
        tags: ['Easy', 'Covered', 'Easy access', 'Safe', 'Accurate listing'],
      }),
      expect.objectContaining({
        id: 'review-low',
        parkingId: 'parking-from-record',
        rating: 1,
        relativeTimeLabel: '1 day ago',
        author: {
          id: 'reviewer-1',
          name: 'Nested Reviewer',
          avatarUrl: null,
        },
        isVerified: false,
      }),
      expect.objectContaining({
        id: 'review-days',
        relativeTimeLabel: '3 days ago',
      }),
      expect.objectContaining({
        id: 'review-weeks',
        relativeTimeLabel: 'Two weeks ago',
      }),
      expect.objectContaining({
        id: 'review-one-week',
        relativeTimeLabel: '1 week ago',
      }),
      expect.objectContaining({
        id: 'review-two-weeks',
        relativeTimeLabel: '2 weeks ago',
      }),
      expect.objectContaining({
        id: 'review-one-month',
        relativeTimeLabel: '1 month ago',
      }),
      expect.objectContaining({
        id: 'review-months',
        relativeTimeLabel: '3 months ago',
      }),
      expect.objectContaining({
        id: 'review-invalid-date',
        relativeTimeLabel: 'Recently',
      }),
      expect.objectContaining({
        id: 'review-no-date',
        relativeTimeLabel: 'Recently',
      }),
      expect.objectContaining({
        id: 'parking-1-review-10',
        relativeTimeLabel: 'Today',
      }),
    ]);

    jest.restoreAllMocks();
  });

  it('parses direct review arrays and direct review wrapper arrays', () => {
    expect(
      parseParkingReviews(
        {
          attached: [
            {
              id: 'direct-review',
              rating: 4,
              timeAgo: 'Yesterday',
            },
          ],
        },
        'parking-1',
      ),
    ).toEqual([
      expect.objectContaining({
        id: 'direct-review',
        relativeTimeLabel: 'Yesterday',
      }),
    ]);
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

  it('rejects missing parking details from the mock dataset', async () => {
    const promise = repository.getParkingSpotDetail('missing');
    const expectation = expect(promise).rejects.toThrow('Parking spot not found');
    await jest.runAllTimersAsync();

    await expectation;
  });

  it('resolves parking reviews from the mock dataset', async () => {
    const promise = repository.getParkingReviews('1');
    await jest.runAllTimersAsync();

    const reviews = await promise;
    expect(reviews).toEqual(MOCK_PARKING_REVIEWS.filter((review) => review.parkingId === '1'));
  });

  it('creates mock reviews with generated IDs', async () => {
    jest.setSystemTime(new Date('2026-05-22T12:00:00.000Z'));

    const promise = repository.createReview({
      parkingId: '1',
      rating: 5,
      reviewText: 'Great.',
      easyAccess: true,
      safe: true,
      accurateListing: true,
      greatHost: true,
      clean: true,
    });
    await jest.runAllTimersAsync();

    await expect(promise).resolves.toEqual({ reviewId: 'mock-review-1779451200800' });
  });

  it('adds created listings to the mock owner list', async () => {
    const createPromise = repository.createParkingListing({
      ...createListingInput,
      title: 'Fresh Listing',
      description: 'New mock listing.',
      spotType: 'garage',
      maxVehicleSize: 'compact',
      address: '10 Mock St',
      hourlyRate: 7,
      dailyRate: 50,
      entryCode: '2468',
      entryInstructions: 'Use the fresh side.',
      minimumBookingDurationHours: 2,
      noOvernightParking: true,
      overnightRemovalTime: '08:00',
      photos: [{ uri: 'file:///fresh-1.jpg' }, { uri: 'file:///fresh-2.jpg' }],
      requiresCallBeforeArrival: true,
      requiresEntryCode: true,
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

    const detailPromise = repository.getOwnerParkingSpotDetails(created.parkingId ?? '');
    await jest.runOnlyPendingTimersAsync();

    await expect(detailPromise).resolves.toEqual(
      expect.objectContaining({
        entryCode: '2468',
        entryInstructions: 'Use the fresh side.',
        minimumBookingDurationHours: 2,
        noOvernightParking: true,
        overnightRemovalTime: '08:00',
        photos: [
          expect.objectContaining({ isCover: true, url: 'file:///fresh-1.jpg' }),
          expect.objectContaining({ isCover: false, url: 'file:///fresh-2.jpg' }),
        ],
        requiresCallBeforeArrival: true,
        requiresEntryCode: true,
      }),
    );
  });

  it('returns cloned owner details and rejects missing owner details', async () => {
    const firstPromise = repository.getOwnerParkingSpotDetails('owner-1');
    await jest.runOnlyPendingTimersAsync();
    const first = await firstPromise;
    first.photos[0].isCover = false;

    const secondPromise = repository.getOwnerParkingSpotDetails('owner-1');
    await jest.runOnlyPendingTimersAsync();
    await expect(secondPromise).resolves.toEqual(
      expect.objectContaining({
        photos: [
          expect.objectContaining({ isCover: true }),
          expect.any(Object),
          expect.any(Object),
        ],
      }),
    );

    const missingPromise = repository.getOwnerParkingSpotDetails('missing');
    const missingExpectation = expect(missingPromise).rejects.toThrow('Parking spot not found');
    await jest.runOnlyPendingTimersAsync();
    await missingExpectation;
  });

  it('paginates owner spots', async () => {
    const promise = repository.listOwnerParkingSpots('owner-1', { limit: 1, offset: 1 });
    await jest.runOnlyPendingTimersAsync();

    await expect(promise).resolves.toEqual([MOCK_OWNER_PARKING_ITEMS[1]]);
  });

  it('updates mock owner pricing and keeps owner list pricing in sync', async () => {
    const promise = repository.updateOwnerParkingPricing('owner-1', {
      hourlyRate: 9,
      dailyRate: 72,
      minimumBookingDurationHours: 3,
    });
    await jest.runOnlyPendingTimersAsync();
    await jest.runOnlyPendingTimersAsync();
    await expect(promise).resolves.toBe(undefined);

    const detailPromise = repository.getOwnerParkingSpotDetails('owner-1');
    await jest.runOnlyPendingTimersAsync();
    await expect(detailPromise).resolves.toEqual(
      expect.objectContaining({
        dailyRate: 72,
        hourlyRate: 9,
        minimumBookingDurationHours: 3,
        priceFrom: 9,
      }),
    );

    const listPromise = repository.listOwnerParkingSpots('owner-1', { limit: 1 });
    await jest.runOnlyPendingTimersAsync();
    await expect(listPromise).resolves.toEqual([expect.objectContaining({ priceFrom: 9 })]);
  });

  it('keeps previous pricing values when pricing updates are omitted', async () => {
    const promise = repository.updateOwnerParkingPricing('owner-1', {});
    await jest.runOnlyPendingTimersAsync();
    await jest.runOnlyPendingTimersAsync();
    await expect(promise).resolves.toBe(undefined);

    const detailPromise = repository.getOwnerParkingSpotDetails('owner-1');
    await jest.runOnlyPendingTimersAsync();
    await expect(detailPromise).resolves.toEqual(
      expect.objectContaining({
        dailyRate: MOCK_OWNER_PARKING_ITEMS[0].priceFrom * 8,
        hourlyRate: MOCK_OWNER_PARKING_ITEMS[0].priceFrom,
        minimumBookingDurationHours: 1,
      }),
    );
  });

  it('rejects pricing updates when the stored detail disappears after lookup', async () => {
    const mutableRepository = repository as unknown as MutableMockParkingRepository;
    jest
      .spyOn(repository, 'getOwnerParkingSpotDetails')
      .mockResolvedValueOnce(mutableRepository.ownerDetails[0]);
    mutableRepository.ownerDetails = [];

    const promise = repository.updateOwnerParkingPricing('owner-1', { hourlyRate: 9 });
    const expectation = expect(promise).rejects.toThrow('Parking spot not found');
    await jest.runOnlyPendingTimersAsync();

    await expectation;
  });

  it('updates pricing even when the summary spot is missing', async () => {
    const mutableRepository = repository as unknown as MutableMockParkingRepository;
    mutableRepository.ownerSpots = [];

    const promise = repository.updateOwnerParkingPricing('owner-1', { hourlyRate: 11 });
    await jest.runOnlyPendingTimersAsync();
    await jest.runOnlyPendingTimersAsync();

    await expect(promise).resolves.toBe(undefined);
  });

  it('updates mock owner rules and preserves omitted values', async () => {
    const preservePromise = repository.updateOwnerParkingRules('owner-1', {});
    await jest.runOnlyPendingTimersAsync();
    await expect(preservePromise).resolves.toBe(undefined);

    const updatePromise = repository.updateOwnerParkingRules('owner-1', {
      callBeforeArrivalMinutes: null,
      entryCode: null,
      entryInstructions: null,
      noOvernightParking: false,
      overnightRemovalTime: null,
      requiresCallBeforeArrival: false,
      requiresEntryCode: false,
    });
    await jest.runOnlyPendingTimersAsync();
    await expect(updatePromise).resolves.toBe(undefined);

    const detailPromise = repository.getOwnerParkingSpotDetails('owner-1');
    await jest.runOnlyPendingTimersAsync();
    await expect(detailPromise).resolves.toEqual(
      expect.objectContaining({
        callBeforeArrivalMinutes: null,
        entryCode: null,
        entryInstructions: '',
        noOvernightParking: false,
        overnightRemovalTime: null,
        requiresCallBeforeArrival: false,
        requiresEntryCode: false,
      }),
    );

    const missingPromise = repository.updateOwnerParkingRules('missing', {});
    const missingExpectation = expect(missingPromise).rejects.toThrow('Parking spot not found');
    await jest.runOnlyPendingTimersAsync();
    await missingExpectation;
  });

  it('updates mock parking photo metadata and rejects missing photos', async () => {
    const coverPromise = repository.updateParkingPhotoMetadata('owner-1', {
      photoId: 'owner-1-photo-2',
      isCover: true,
      sortOrder: 0,
    });
    await jest.runOnlyPendingTimersAsync();
    await expect(coverPromise).resolves.toBe(undefined);

    const sortOnlyPromise = repository.updateParkingPhotoMetadata('owner-1', {
      photoId: 'owner-1-photo-2',
      sortOrder: 2,
    });
    await jest.runOnlyPendingTimersAsync();
    await expect(sortOnlyPromise).resolves.toBe(undefined);

    const nullCoverPromise = repository.updateParkingPhotoMetadata('owner-1', {
      photoId: 'owner-1-photo-2',
      isCover: null as never,
    });
    await jest.runOnlyPendingTimersAsync();
    await expect(nullCoverPromise).resolves.toBe(undefined);

    const detailPromise = repository.getOwnerParkingSpotDetails('owner-1');
    await jest.runOnlyPendingTimersAsync();
    await expect(detailPromise).resolves.toEqual(
      expect.objectContaining({
        photos: [
          expect.objectContaining({ photoId: 'owner-1-photo-1', sortOrder: 1 }),
          expect.objectContaining({ photoId: 'owner-1-photo-2', sortOrder: 2 }),
          expect.objectContaining({ photoId: 'owner-1-photo-3', sortOrder: 3 }),
        ],
      }),
    );

    const missingPromise = repository.updateParkingPhotoMetadata('owner-1', {
      photoId: 'missing-photo',
      isCover: true,
    });
    const missingExpectation = expect(missingPromise).rejects.toThrow('Parking photo not found');
    await jest.runOnlyPendingTimersAsync();
    await missingExpectation;
  });

  it('uploads photos, marks the first empty-list upload as cover, and rejects missing spots', async () => {
    const createPromise = repository.createParkingListing({
      ...createListingInput,
      title: 'Photo Upload Listing',
    });
    await jest.runOnlyPendingTimersAsync();
    const created = await createPromise;

    jest.setSystemTime(new Date('2026-05-22T12:00:00.000Z'));
    const firstUploadPromise = repository.uploadParkingPhoto(created.parkingId ?? '', {
      uri: 'file:///first-upload.jpg',
    });
    await jest.runOnlyPendingTimersAsync();
    await expect(firstUploadPromise).resolves.toEqual(
      expect.objectContaining({
        isCover: true,
        photoId: expect.stringContaining(`${created.parkingId}-photo-`),
        sortOrder: 1,
        url: 'file:///first-upload.jpg',
      }),
    );

    const existingUploadPromise = repository.uploadParkingPhoto('owner-1', {
      uri: 'file:///existing-upload.jpg',
    });
    await jest.runOnlyPendingTimersAsync();
    await expect(existingUploadPromise).resolves.toEqual(
      expect.objectContaining({
        isCover: false,
        sortOrder: 4,
        url: 'file:///existing-upload.jpg',
      }),
    );

    const missingPromise = repository.uploadParkingPhoto('missing', {
      uri: 'file:///missing.jpg',
    });
    const missingExpectation = expect(missingPromise).rejects.toThrow('Parking spot not found');
    await jest.runOnlyPendingTimersAsync();
    await missingExpectation;
  });

  it('deletes parking photos and resequences remaining photos', async () => {
    const promise = repository.deleteParkingPhoto('owner-1', 'owner-1-photo-1');
    await jest.runOnlyPendingTimersAsync();
    await expect(promise).resolves.toBe(undefined);

    const detailPromise = repository.getOwnerParkingSpotDetails('owner-1');
    await jest.runOnlyPendingTimersAsync();
    await expect(detailPromise).resolves.toEqual(
      expect.objectContaining({
        photos: [
          expect.objectContaining({
            isCover: true,
            photoId: 'owner-1-photo-2',
            sortOrder: 1,
          }),
          expect.objectContaining({
            isCover: false,
            photoId: 'owner-1-photo-3',
            sortOrder: 2,
          }),
        ],
      }),
    );

    const missingPromise = repository.deleteParkingPhoto('missing', 'photo-1');
    const missingExpectation = expect(missingPromise).rejects.toThrow('Parking spot not found');
    await jest.runOnlyPendingTimersAsync();
    await missingExpectation;
  });

  it('reorders parking photos and rejects incomplete or invalid orders', async () => {
    const promise = repository.reorderParkingPhotos('owner-1', [
      'owner-1-photo-3',
      'owner-1-photo-2',
      'owner-1-photo-1',
    ]);
    await jest.runOnlyPendingTimersAsync();
    await expect(promise).resolves.toBe(undefined);

    const detailPromise = repository.getOwnerParkingSpotDetails('owner-1');
    await jest.runOnlyPendingTimersAsync();
    await expect(detailPromise).resolves.toEqual(
      expect.objectContaining({
        photos: [
          expect.objectContaining({
            isCover: true,
            photoId: 'owner-1-photo-3',
            sortOrder: 1,
          }),
          expect.objectContaining({
            isCover: false,
            photoId: 'owner-1-photo-2',
            sortOrder: 2,
          }),
          expect.objectContaining({
            isCover: false,
            photoId: 'owner-1-photo-1',
            sortOrder: 3,
          }),
        ],
      }),
    );

    const invalidPhotoPromise = repository.reorderParkingPhotos('owner-1', [
      'owner-1-photo-1',
      'missing-photo',
      'owner-1-photo-3',
    ]);
    const invalidPhotoExpectation =
      expect(invalidPhotoPromise).rejects.toThrow('Parking photo not found');
    await jest.runOnlyPendingTimersAsync();
    await invalidPhotoExpectation;

    const incompletePromise = repository.reorderParkingPhotos('owner-1', ['owner-1-photo-1']);
    const incompleteExpectation = expect(incompletePromise).rejects.toThrow(
      'Parking photo order must include every photo',
    );
    await jest.runOnlyPendingTimersAsync();
    await incompleteExpectation;

    const missingSpotPromise = repository.reorderParkingPhotos('missing', []);
    const missingSpotExpectation =
      expect(missingSpotPromise).rejects.toThrow('Parking spot not found');
    await jest.runOnlyPendingTimersAsync();
    await missingSpotExpectation;
  });

  it('deletes owner listings and rejects missing summary/detail pairs', async () => {
    const promise = repository.deleteOwnerParkingListing('owner-1');
    await jest.runOnlyPendingTimersAsync();
    await expect(promise).resolves.toBe(undefined);

    const listPromise = repository.listOwnerParkingSpots('owner-1');
    await jest.runOnlyPendingTimersAsync();
    await expect(listPromise).resolves.not.toEqual(
      expect.arrayContaining([expect.objectContaining({ id: 'owner-1' })]),
    );

    const missingDetailPromise = repository.deleteOwnerParkingListing('missing');
    const missingDetailExpectation =
      expect(missingDetailPromise).rejects.toThrow('Parking spot not found');
    await jest.runOnlyPendingTimersAsync();
    await missingDetailExpectation;

    const partialRepository =
      new MockParkingRepository() as unknown as MutableMockParkingRepository;
    partialRepository.ownerSpots = [];
    const missingSpotPromise = partialRepository.deleteOwnerParkingListing('owner-1');
    const missingSpotExpectation =
      expect(missingSpotPromise).rejects.toThrow('Parking spot not found');
    await jest.runOnlyPendingTimersAsync();
    await missingSpotExpectation;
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

describe('parking service helper wrappers', () => {
  const envConfig = jest.requireMock('@/config/env').config as {
    EXPO_PUBLIC_API_MODE: 'mock' | 'http';
  };

  beforeEach(() => {
    _resetParkingRepository();
    envConfig.EXPO_PUBLIC_API_MODE = 'mock';
    mockLogCustomEvent.mockReset();
    mockStoreDispatch.mockReset();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('runs successful mock repository operations through every service helper', async () => {
    jest.useFakeTimers();

    const searchPromise = searchParkingSpots({ latitude: 37.7761, longitude: -122.4189 });
    await jest.runAllTimersAsync();
    const spots = await searchPromise;
    expect(spots.length).toBeGreaterThan(0);
    expect(mockLogCustomEvent).toHaveBeenCalledWith('parking_search', {
      has_location: true,
      radius_meters: null,
      result_count: spots.length,
    });

    const detailPromise = getOwnerParkingSpotDetails('owner-1');
    await jest.runAllTimersAsync();
    await expect(detailPromise).resolves.toEqual(expect.objectContaining({ id: 'owner-1' }));

    const pricingPromise = updateOwnerParkingPricing('owner-1', { hourlyRate: 10 });
    await jest.runAllTimersAsync();
    await expect(pricingPromise).resolves.toBe(undefined);

    const rulesPromise = updateOwnerParkingRules('owner-1', { requiresEntryCode: false });
    await jest.runAllTimersAsync();
    await expect(rulesPromise).resolves.toBe(undefined);

    const metadataPromise = updateParkingPhotoMetadata('owner-1', {
      photoId: 'owner-1-photo-2',
      isCover: true,
    });
    await jest.runAllTimersAsync();
    await expect(metadataPromise).resolves.toBe(undefined);

    const reorderPromise = reorderParkingPhotos('owner-1', [
      'owner-1-photo-2',
      'owner-1-photo-1',
      'owner-1-photo-3',
    ]);
    await jest.runAllTimersAsync();
    await expect(reorderPromise).resolves.toBe(undefined);

    const deletePhotoPromise = deleteParkingPhoto('owner-1', 'owner-1-photo-3');
    await jest.runAllTimersAsync();
    await expect(deletePhotoPromise).resolves.toBe(undefined);

    const uploadPromise = uploadParkingPhoto('owner-1', { uri: 'file:///service-upload.jpg' });
    await jest.runAllTimersAsync();
    await expect(uploadPromise).resolves.toEqual(
      expect.objectContaining({ url: 'file:///service-upload.jpg' }),
    );

    const reviewPromise = createReview({
      parkingId: '1',
      rating: 5,
      reviewText: 'Great.',
      easyAccess: true,
      safe: true,
      accurateListing: true,
      greatHost: true,
      clean: true,
    });
    await jest.runAllTimersAsync();
    await expect(reviewPromise).resolves.toEqual({
      reviewId: expect.stringContaining('mock-review-'),
    });

    const listPromise = listOwnerParkingSpots('owner-1', { limit: 2 }, true);
    await jest.runAllTimersAsync();
    await expect(listPromise).resolves.toHaveLength(2);

    const deleteListingPromise = deleteOwnerParkingListing('owner-2');
    await jest.runAllTimersAsync();
    await expect(deleteListingPromise).resolves.toBe(undefined);
  });

  it('reports failed parking searches through the service helper error callback', async () => {
    envConfig.EXPO_PUBLIC_API_MODE = 'http';
    mockStoreDispatch.mockResolvedValueOnce({
      error: { status: 500, data: { message: 'Search failed' } },
    });

    await expect(searchParkingSpots({ radiusMeters: 900 })).rejects.toThrow('Search failed');
    expect(mockLogCustomEvent).toHaveBeenCalledWith('parking_search_failed', {
      has_location: false,
      radius_meters: 900,
    });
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
