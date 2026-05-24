import { DETAIL_DESCRIPTION_FALLBACK } from '@/constants/parking-detail';
import type { ParkingSpotDetail } from '@/services/parking';
import {
  buildFallbackDetailFromParams,
  formatDistanceLabel,
  getMapsUrl,
  getOwnerInitials,
  getOwnerPresenceLabel,
  mergeWithFallback,
  readDetailRouteStringParam,
} from '@/utils/parking-detail';

const detail = (overrides: Partial<ParkingSpotDetail> = {}): ParkingSpotDetail => ({
  addressFull: 'Main St 1, Bratislava',
  addressShort: 'Main St',
  availabilityLabel: 'Available Now',
  coverPhotoId: 'cover-1',
  description: 'Secure garage spot',
  distanceMeters: 1609.344,
  features: [{ id: 'camera', kind: 'camera', label: 'Camera' }],
  id: 'parking-1',
  latitude: 48.1486,
  longitude: 17.1077,
  owner: {
    avatarUrl: 'https://example.com/avatar.jpg',
    id: 'owner-1',
    isOnline: true,
    name: 'Ada Lovelace',
    photoId: 'photo-1',
    statusLabel: 'Online now',
  },
  photoUrls: ['https://example.com/photo.jpg'],
  priceFrom: 4,
  pricingMode: 'per_hour',
  ratingAvg: 4.8,
  ratingCount: 12,
  title: 'Central Garage',
  ...overrides,
});

describe('parking detail route fallbacks', () => {
  it('reads route string params from direct and array values', () => {
    expect(readDetailRouteStringParam(['parking-1'])).toBe('parking-1');
    expect(readDetailRouteStringParam([])).toBeNull();
    expect(readDetailRouteStringParam('parking-1')).toBe('parking-1');
    expect(readDetailRouteStringParam('   ')).toBeNull();
  });

  it('returns null when required fallback params are missing or invalid', () => {
    expect(buildFallbackDetailFromParams({ id: 'parking-1', latitude: '48' })).toBeNull();
    expect(
      buildFallbackDetailFromParams({
        id: 'parking-1',
        latitude: 'not a number',
        longitude: '17',
      }),
    ).toBeNull();
  });

  it('builds a fallback parking detail from route params with defaults', () => {
    expect(
      buildFallbackDetailFromParams({
        id: ['parking-1'],
        latitude: '48.1486',
        longitude: '17.1077',
      }),
    ).toMatchObject({
      addressShort: 'Address unavailable',
      id: 'parking-1',
      latitude: 48.1486,
      longitude: 17.1077,
      priceFrom: 0,
      title: 'Parking spot',
    });
  });

  it('builds a fallback parking detail from complete route params', () => {
    expect(
      buildFallbackDetailFromParams({
        addressShort: 'Main St',
        coverPhotoId: 'cover-1',
        distanceMeters: '100',
        id: 'parking-1',
        latitude: '48.1486',
        longitude: '17.1077',
        priceFrom: '4',
        ratingAvg: '4.5',
        ratingCount: '10',
        title: 'Central Garage',
      }),
    ).toMatchObject({
      addressFull: 'Main St',
      addressShort: 'Main St',
      coverPhotoId: 'cover-1',
      distanceMeters: 100,
      priceFrom: 4,
      ratingAvg: 4.5,
      ratingCount: 10,
      title: 'Central Garage',
    });
  });
});

describe('parking detail merging and formatting', () => {
  it('returns whichever detail is available when the other side is missing', () => {
    const fallback = detail({ id: 'fallback' });

    expect(mergeWithFallback(null, fallback)).toBe(fallback);
    expect(mergeWithFallback(fallback, null)).toBe(fallback);
  });

  it('fills placeholder detail fields from fallback data', () => {
    const merged = mergeWithFallback(
      detail({
        addressFull: 'Address unavailable',
        addressShort: 'Address unavailable',
        availabilityLabel: 'Available Now',
        coverPhotoId: null,
        description: DETAIL_DESCRIPTION_FALLBACK,
        distanceMeters: 0,
        features: [],
        owner: {
          avatarUrl: null,
          id: null,
          isOnline: false,
          name: 'Parking host',
          photoId: null,
          statusLabel: 'Parking host',
        },
        photoUrls: [],
        priceFrom: 0,
        ratingAvg: 0,
        ratingCount: 0,
        title: 'Parking spot',
      }),
      detail({
        availabilityLabel: 'Open weekends',
        owner: {
          avatarUrl: 'https://example.com/fallback-avatar.jpg',
          id: 'owner-fallback',
          isOnline: true,
          name: 'Fallback Host',
          photoId: 'fallback-photo',
          statusLabel: 'Usually replies fast',
        },
      }),
    );

    expect(merged).toMatchObject({
      addressFull: 'Main St 1, Bratislava',
      addressShort: 'Main St',
      availabilityLabel: 'Open weekends',
      coverPhotoId: 'cover-1',
      distanceMeters: 1609.344,
      owner: {
        avatarUrl: 'https://example.com/fallback-avatar.jpg',
        id: null,
        isOnline: true,
        name: 'Fallback Host',
        photoId: 'fallback-photo',
        statusLabel: 'Usually replies fast',
      },
      photoUrls: ['https://example.com/photo.jpg'],
      priceFrom: 4,
      ratingAvg: 4.8,
      ratingCount: 12,
      title: 'Central Garage',
    });
  });

  it('keeps real detail fields when fallback data is present', () => {
    const merged = mergeWithFallback(
      detail({ availabilityLabel: 'Open weekdays' }),
      detail({ availabilityLabel: 'Open weekends', id: 'fallback', priceFrom: 8 }),
    );

    expect(merged).toMatchObject({
      availabilityLabel: 'Open weekdays',
      id: 'parking-1',
      owner: {
        name: 'Ada Lovelace',
        statusLabel: 'Online now',
      },
      priceFrom: 4,
      title: 'Central Garage',
    });
  });

  it('formats distance, initials, and owner presence', () => {
    expect(formatDistanceLabel(0)).toBe('Nearby');
    expect(formatDistanceLabel(1609.344)).toBe('1.0 mi away');
    expect(getOwnerInitials('Ada Lovelace')).toBe('AL');
    expect(getOwnerInitials('   ')).toBe('P');
    expect(getOwnerPresenceLabel(true)).toBe('Online now');
    expect(getOwnerPresenceLabel(false)).toBe('Offline');
  });
});

describe('parking detail map URLs', () => {
  const originalURL = global.URL;

  afterEach(() => {
    global.URL = originalURL;
  });

  it('returns an empty URL for invalid coordinates', () => {
    expect(getMapsUrl(detail({ latitude: Number.NaN }))).toBe('');
    expect(getMapsUrl(detail({ latitude: 91 }))).toBe('');
    expect(getMapsUrl(detail({ longitude: 181 }))).toBe('');
  });

  it('builds a validated Google Maps search URL', () => {
    expect(getMapsUrl(detail())).toBe(
      'https://www.google.com/maps/search/?api=1&query=48.1486,17.1077',
    );
  });

  it('rejects unexpected parsed URL shapes and parser failures', () => {
    global.URL = jest.fn(
      () =>
        ({
          hostname: 'evil.example',
          pathname: '/bad',
          protocol: 'https:',
          searchParams: {
            get: jest.fn(() => 'bad'),
          },
        }) as unknown as URL,
    ) as unknown as typeof URL;

    expect(getMapsUrl(detail())).toBe('');

    global.URL = jest.fn(() => {
      throw new Error('parse failed');
    }) as unknown as typeof URL;

    expect(getMapsUrl(detail())).toBe('');
  });
});
