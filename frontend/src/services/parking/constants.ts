import type {
  ExploreParkingItem,
  OwnerParkingSpot,
  OwnerParkingSpotDetails,
  ParkingReview,
  ParkingSpotDetail,
} from './types';

export const PARKINGS_PATH = '/parkings';
export const REVIEWS_PATH = '/reviews';
export const OWNER_PARKINGS_PATH = `${PARKINGS_PATH}/owner/full`;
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
      photoId: null,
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
      photoId: null,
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
      photoId: null,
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
      photoId: null,
      isOnline: false,
      statusLabel: 'Usually responds within 30 min',
    },
    features: [
      { id: 'garage', label: 'Garage', kind: 'home' },
      { id: 'gated', label: 'Gated', kind: 'shield' },
      { id: 'no-overnight', label: 'No Overnight', kind: 'moon' },
      { id: 'entry-code', label: 'Entry Code', kind: 'key' },
      { id: 'van', label: 'Fits Vans', kind: 'car' },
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
  maxVehicleSize:
    detail.features.find((feature) => feature.id === 'compact') != null
      ? 'compact'
      : detail.features.find((feature) => feature.id === 'suv') != null
        ? 'suv'
        : detail.features.find((feature) => feature.id === 'van') != null
          ? 'van'
          : null,
}));

export const MOCK_PARKING_REVIEWS: ParkingReview[] = [
  {
    id: 'review-1',
    parkingId: '1',
    rating: 5,
    comment:
      'Super easy to access. The code worked perfectly and the spot was wide enough for my SUV. The lighting is great, felt very safe parking here late at night.',
    createdAt: '2026-04-22T10:00:00.000Z',
    relativeTimeLabel: '2 days ago',
    author: {
      id: 'user-alex',
      name: 'Alex D.',
      avatarUrl: null,
    },
    isVerified: true,
    tags: ['Easy to find', 'Well lit'],
  },
  {
    id: 'review-2',
    parkingId: '1',
    rating: 4,
    comment:
      'Great location but a bit tight to get into if you have a larger truck. The app instructions were clear though.',
    createdAt: '2026-04-17T12:00:00.000Z',
    relativeTimeLabel: '1 week ago',
    author: {
      id: 'user-sarah',
      name: 'Sarah M.',
      avatarUrl: null,
    },
    isVerified: true,
    tags: ['Clean'],
  },
  {
    id: 'review-3',
    parkingId: '1',
    rating: 5,
    comment:
      'Perfect for game day parking. Will definitely book again! Much cheaper than the stadium lots.',
    createdAt: '2026-04-10T08:00:00.000Z',
    relativeTimeLabel: '2 weeks ago',
    author: {
      id: 'user-mike',
      name: 'Mike R.',
      avatarUrl: null,
    },
    isVerified: false,
    tags: ['Cheap', 'Convenient'],
  },
  {
    id: 'review-4',
    parkingId: '1',
    rating: 3,
    comment:
      'It was okay, but the lighting was a bit dim at night. Felt a bit spooky walking to the elevator.',
    createdAt: '2026-03-24T14:00:00.000Z',
    relativeTimeLabel: '1 month ago',
    author: {
      id: 'user-jessica',
      name: 'Jessica T.',
      avatarUrl: null,
    },
    isVerified: true,
    tags: [],
  },
  {
    id: 'review-5',
    parkingId: '1',
    rating: 5,
    comment:
      'Wide entrance, clear signage, and the host responded quickly when I had a question before arriving.',
    createdAt: '2026-03-18T09:30:00.000Z',
    relativeTimeLabel: '1 month ago',
    author: {
      id: 'user-nina',
      name: 'Nina K.',
      avatarUrl: null,
    },
    isVerified: true,
    tags: ['Responsive host', 'Wide spot'],
  },
  {
    id: 'review-6',
    parkingId: '1',
    rating: 4,
    comment:
      'Solid option downtown. The ramp is narrow, but the price and distance to the venue made it worth it.',
    createdAt: '2026-03-02T15:30:00.000Z',
    relativeTimeLabel: '2 months ago',
    author: {
      id: 'user-omar',
      name: 'Omar P.',
      avatarUrl: null,
    },
    isVerified: false,
    tags: ['Good value'],
  },
  {
    id: 'review-7',
    parkingId: '1',
    rating: 5,
    comment: 'Clean garage and easy exit after the event. I would use this spot again.',
    createdAt: '2026-02-21T18:15:00.000Z',
    relativeTimeLabel: '2 months ago',
    author: {
      id: 'user-emma',
      name: 'Emma L.',
      avatarUrl: null,
    },
    isVerified: true,
    tags: ['Clean', 'Easy exit'],
  },
  {
    id: 'review-8',
    parkingId: '1',
    rating: 5,
    comment:
      'The listing was accurate and the entry code worked on the first try. Very convenient.',
    createdAt: '2026-02-08T11:20:00.000Z',
    relativeTimeLabel: '3 months ago',
    author: {
      id: 'user-dan',
      name: 'Dan W.',
      avatarUrl: null,
    },
    isVerified: true,
    tags: ['Accurate listing', 'Convenient'],
  },
  {
    id: 'review-9',
    parkingId: '2',
    rating: 5,
    comment: 'Quick walk to the office and simple instructions.',
    createdAt: '2026-04-15T09:00:00.000Z',
    relativeTimeLabel: '1 week ago',
    author: {
      id: 'user-lena',
      name: 'Lena S.',
      avatarUrl: null,
    },
    isVerified: true,
    tags: ['Easy to find'],
  },
  {
    id: 'review-10',
    parkingId: '2',
    rating: 4,
    comment: 'Compact but clean. Best for smaller cars.',
    createdAt: '2026-03-29T09:00:00.000Z',
    relativeTimeLabel: '4 weeks ago',
    author: {
      id: 'user-chris',
      name: 'Chris B.',
      avatarUrl: null,
    },
    isVerified: false,
    tags: ['Clean'],
  },
];

export const MOCK_OWNER_PARKING_ITEMS: OwnerParkingSpot[] = [
  {
    id: 'owner-1',
    title: 'Downtown Private Garage',
    addressShort: '123 Main St, Seattle WA',
    searchText: 'Downtown Private Garage 123 Main St Seattle WA',
    latitude: 47.6062,
    longitude: -122.3321,
    priceFrom: 5,
    pricingMode: 'per_hour',
    ratingAvg: 4.8,
    ratingCount: 12,
    distanceMeters: 0,
    coverPhotoId: null,
    localImage: require('@/assets/images/garage-spot.png'),
  },
  {
    id: 'owner-2',
    title: 'Secure Basement Spot',
    addressShort: '789 Oak Ln, Bellevue WA',
    searchText: 'Secure Basement Spot 789 Oak Ln Bellevue WA',
    latitude: 47.6101,
    longitude: -122.2015,
    priceFrom: 8,
    pricingMode: 'per_hour',
    ratingAvg: 5,
    ratingCount: 3,
    distanceMeters: 0,
    coverPhotoId: null,
    localImage: require('@/assets/images/parking-spot.png'),
  },
  {
    id: 'owner-3',
    title: 'Commercial Lot #42',
    addressShort: '100 Market St, Seattle WA',
    searchText: 'Commercial Lot 42 100 Market St Seattle WA',
    latitude: 47.6097,
    longitude: -122.3425,
    priceFrom: 12,
    pricingMode: 'per_hour',
    ratingAvg: 4.2,
    ratingCount: 28,
    distanceMeters: 0,
    coverPhotoId: null,
    localImage: require('@/assets/images/driveway.png'),
  },
];

export const MOCK_OWNER_PARKING_DETAILS: OwnerParkingSpotDetails[] = MOCK_OWNER_PARKING_ITEMS.map(
  (spot, index) => {
    const baseDetail = MOCK_PARKING_DETAILS[index % MOCK_PARKING_DETAILS.length];

    return {
      ...baseDetail,
      id: spot.id,
      title: spot.title,
      addressShort: spot.addressShort,
      addressFull: spot.addressShort,
      latitude: spot.latitude,
      longitude: spot.longitude,
      priceFrom: spot.priceFrom,
      ratingAvg: spot.ratingAvg,
      ratingCount: spot.ratingCount,
      callBeforeArrivalMinutes: 15,
      dailyRate: Number((spot.priceFrom * 8).toFixed(2)),
      entryCode: '8391',
      entryInstructions: 'Park on the left side, watch out for the low curb...',
      hourlyRate: spot.priceFrom,
      minimumBookingDurationHours: 1,
      noOvernightParking: index === 0,
      overnightRemovalTime: '08:00:00',
      photos: [
        {
          id: `${spot.id}-photo-1`,
          isCover: true,
          localImage: spot.localImage,
          photoId: `${spot.id}-photo-1`,
          sortOrder: 1,
          url: null,
        },
        {
          id: `${spot.id}-photo-2`,
          isCover: false,
          localImage: require('@/assets/images/parking-spot.png'),
          photoId: `${spot.id}-photo-2`,
          sortOrder: 2,
          url: null,
        },
        {
          id: `${spot.id}-photo-3`,
          isCover: false,
          localImage: require('@/assets/images/driveway.png'),
          photoId: `${spot.id}-photo-3`,
          sortOrder: 3,
          url: null,
        },
      ],
      requiresCallBeforeArrival: true,
      requiresEntryCode: true,
      totalBookings: spot.ratingCount,
    };
  },
);
