import type { ExploreParkingItem } from './types';

export const PARKINGS_PATH = '/parkings';
export const DEFAULT_SEARCH_RADIUS_METERS = 1200;
export const DISTANCE_FALLBACK_LIMIT = 8;
export const MOCK_DELAY_MS = 800;

export const MOCK_EXPLORE_ITEMS: ExploreParkingItem[] = [
  {
    id: '1',
    title: 'Central Plaza Garage',
    addressShort: '123 Main St, Downtown',
    searchText: 'Central Plaza Garage 123 Main St Downtown San Francisco',
    latitude: 37.7761,
    longitude: -122.4189,
    priceFrom: 4.5,
    pricingMode: 'per_hour',
    ratingAvg: 4.8,
    ratingCount: 20,
    distanceMeters: 278,
    coverPhotoId: null,
  },
  {
    id: '2',
    title: 'City Center Parking',
    addressShort: '80 Market St, Downtown',
    searchText: 'City Center Parking 80 Market St Downtown San Francisco',
    latitude: 37.7773,
    longitude: -122.4159,
    priceFrom: 10,
    pricingMode: 'per_hour',
    ratingAvg: 4.5,
    ratingCount: 14,
    distanceMeters: 454,
    coverPhotoId: null,
  },
  {
    id: '3',
    title: 'Van Ness Lot',
    addressShort: '1100 Van Ness Ave',
    searchText: 'Van Ness Lot 1100 Van Ness Ave San Francisco',
    latitude: 37.7737,
    longitude: -122.4213,
    priceFrom: 6.5,
    pricingMode: 'per_hour',
    ratingAvg: 4.3,
    ratingCount: 9,
    distanceMeters: 212,
    coverPhotoId: null,
  },
  {
    id: '4',
    title: 'Mission Garage',
    addressShort: '450 Mission St',
    searchText: 'Mission Garage 450 Mission St San Francisco',
    latitude: 37.7732,
    longitude: -122.4177,
    priceFrom: 8,
    pricingMode: 'per_hour',
    ratingAvg: 4.6,
    ratingCount: 17,
    distanceMeters: 112,
    coverPhotoId: null,
  },
];
