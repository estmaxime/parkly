import type { ExploreParkingItem, ParkingSpotDetail } from './types';

export const PARKINGS_PATH = '/parkings';
export const DEFAULT_SEARCH_RADIUS_METERS = 1200;
export const DISTANCE_FALLBACK_LIMIT = 8;
export const MOCK_DELAY_MS = 800;

export const MOCK_PARKING_DETAILS: ParkingSpotDetail[] = [
  {
    id: '1',
    title: 'Secure Driveway near Stadium',
    addressShort: '123 Main St, Downtown',
    addressFull: '123 Main St, Downtown, San Francisco, CA',
    description:
      'Spacious spot available for weekends and game days. Fits large SUVs and trucks easily. Just a 5 minute walk to the stadium entrance. The area is quiet and safe.',
    latitude: 37.7761,
    longitude: -122.4189,
    priceFrom: 5,
    pricingMode: 'per_hour',
    ratingAvg: 4.8,
    ratingCount: 124,
    distanceMeters: 278,
    photoUrls: [],
    owner: {
      id: 'owner-1',
      name: 'Sarah M.',
      avatarUrl: null,
      isOnline: true,
      statusLabel: 'Online now',
    },
    features: [
      { id: 'cctv-24-7', label: 'CCTV 24/7', kind: 'camera' },
      { id: 'well-lit', label: 'Well Lit', kind: 'sun' },
      { id: 'gated', label: 'Gated', kind: 'shield' },
      { id: 'paved', label: 'Paved', kind: 'car' },
    ],
    availabilityLabel: 'Available Now',
  },
  {
    id: '2',
    title: 'City Center Parking',
    addressShort: '80 Market St, Downtown',
    addressFull: '80 Market St, Downtown, San Francisco, CA',
    description:
      'Covered parking close to offices and restaurants. Best for weekday parking, compact cars, and quick access to the financial district.',
    latitude: 37.7773,
    longitude: -122.4159,
    priceFrom: 10,
    pricingMode: 'per_hour',
    ratingAvg: 4.5,
    ratingCount: 14,
    distanceMeters: 454,
    photoUrls: [],
    owner: {
      id: 'owner-2',
      name: 'Michael T.',
      avatarUrl: null,
      isOnline: false,
      statusLabel: 'Usually responds within 10 min',
    },
    features: [
      { id: 'garage', label: 'Garage', kind: 'home' },
      { id: 'entry-code', label: 'Entry Code', kind: 'key' },
      { id: 'compact', label: 'Compact Cars', kind: 'car' },
      { id: 'well-lit', label: 'Well Lit', kind: 'sun' },
    ],
    availabilityLabel: 'Available Today',
  },
  {
    id: '3',
    title: 'Van Ness Lot',
    addressShort: '1100 Van Ness Ave',
    addressFull: '1100 Van Ness Ave, San Francisco, CA',
    description:
      'Open-air lot with wide turning radius and easy in-out access. Great for larger vehicles and evening events in the neighborhood.',
    latitude: 37.7737,
    longitude: -122.4213,
    priceFrom: 6.5,
    pricingMode: 'per_hour',
    ratingAvg: 4.3,
    ratingCount: 9,
    distanceMeters: 212,
    photoUrls: [],
    owner: {
      id: 'owner-3',
      name: 'Ava R.',
      avatarUrl: null,
      isOnline: true,
      statusLabel: 'Online now',
    },
    features: [
      { id: 'paved', label: 'Paved', kind: 'car' },
      { id: 'suv', label: 'Fits SUVs', kind: 'car' },
      { id: 'call-ahead', label: 'Call Ahead', kind: 'phone' },
      { id: 'well-lit', label: 'Well Lit', kind: 'sun' },
    ],
    availabilityLabel: 'Available Now',
  },
  {
    id: '4',
    title: 'Mission Garage',
    addressShort: '450 Mission St',
    addressFull: '450 Mission St, San Francisco, CA',
    description:
      'Private garage with secure access and overnight restrictions. Works well for game days, downtown appointments, and late evening parking.',
    latitude: 37.7732,
    longitude: -122.4177,
    priceFrom: 8,
    pricingMode: 'per_hour',
    ratingAvg: 4.6,
    ratingCount: 17,
    distanceMeters: 112,
    photoUrls: [],
    owner: {
      id: 'owner-4',
      name: 'Jordan K.',
      avatarUrl: null,
      isOnline: false,
      statusLabel: 'Usually responds within 30 min',
    },
    features: [
      { id: 'garage', label: 'Garage', kind: 'home' },
      { id: 'gated', label: 'Gated', kind: 'shield' },
      { id: 'no-overnight', label: 'No Overnight', kind: 'moon' },
      { id: 'entry-code', label: 'Entry Code', kind: 'key' },
    ],
    availabilityLabel: 'Available Today',
  },
];

export const MOCK_EXPLORE_ITEMS: ExploreParkingItem[] = MOCK_PARKING_DETAILS.map((detail) => ({
  id: detail.id,
  title: detail.title,
  addressShort: detail.addressShort,
  searchText: `${detail.title} ${detail.addressFull}`.toLowerCase(),
  latitude: detail.latitude,
  longitude: detail.longitude,
  priceFrom: detail.priceFrom,
  pricingMode: detail.pricingMode,
  ratingAvg: detail.ratingAvg,
  ratingCount: detail.ratingCount,
  distanceMeters: detail.distanceMeters,
  coverPhotoId: null,
}));
