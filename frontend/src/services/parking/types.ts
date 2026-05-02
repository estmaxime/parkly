export interface ExploreParkingItem {
  id: string;
  title: string;
  addressShort: string;
  searchText?: string;
  latitude: number;
  longitude: number;
  priceFrom: number;
  pricingMode: string;
  ratingAvg: number;
  ratingCount: number;
  distanceMeters: number;
  coverPhotoId: string | null;
}

export type ParkingFeatureKind =
  | 'camera'
  | 'sun'
  | 'shield'
  | 'car'
  | 'key'
  | 'phone'
  | 'moon'
  | 'home';

export interface ParkingFeature {
  id: string;
  label: string;
  kind: ParkingFeatureKind;
}

export interface ParkingSpotOwner {
  id: string | null;
  name: string;
  avatarUrl: string | null;
  isOnline: boolean;
  statusLabel: string;
}

export interface ParkingSpotDetail {
  id: string;
  title: string;
  addressShort: string;
  addressFull: string;
  description: string;
  latitude: number;
  longitude: number;
  priceFrom: number;
  pricingMode: string;
  ratingAvg: number;
  ratingCount: number;
  distanceMeters: number;
  photoUrls: string[];
  owner: ParkingSpotOwner;
  features: ParkingFeature[];
  availabilityLabel: string;
}

export interface ParkingReviewAuthor {
  id: string | null;
  name: string;
  avatarUrl: string | null;
}

export interface ParkingReview {
  id: string;
  parkingId: string;
  rating: number;
  comment: string;
  createdAt: string | null;
  relativeTimeLabel: string;
  author: ParkingReviewAuthor;
  isVerified: boolean;
  tags: string[];
}

export interface OwnerParkingSpot extends ExploreParkingItem {
  localImage?: number;
}

export type ParkingListingSpotType = 'driveway' | 'garage' | 'street';
export type ParkingListingVehicleSize = 'compact' | 'suv' | 'van';

export interface ParkingListingPhotoInput {
  fileName?: string | null;
  mimeType?: string | null;
  name?: string | null;
  type?: string | null;
  uri: string;
}

export interface CreateParkingListingInput {
  address: string;
  callBeforeArrivalMinutes?: number | null;
  dailyRate: number;
  description: string;
  entryCode?: string | null;
  entryInstructions?: string | null;
  hourlyRate: number;
  latitude: number;
  longitude: number;
  maxVehicleSize: ParkingListingVehicleSize;
  minimumBookingDurationHours?: number;
  noOvernightParking?: boolean;
  overnightRemovalTime?: string | null;
  photos?: ParkingListingPhotoInput[];
  requiresCallBeforeArrival?: boolean;
  requiresEntryCode?: boolean;
  spotType: ParkingListingSpotType;
  title: string;
}

export interface CreateParkingListingResult {
  parkingId: string | null;
}

export interface SearchParkingSpotsParams {
  latitude?: number;
  longitude?: number;
  radiusMeters?: number;
}

export type GetParkingSpotsParams = SearchParkingSpotsParams;

export interface ParkingRepository {
  createParkingListing(input: CreateParkingListingInput): Promise<CreateParkingListingResult>;
  searchParkingSpots(params?: SearchParkingSpotsParams): Promise<ExploreParkingItem[]>;
  getParkingSpotDetail(parkingId: string): Promise<ParkingSpotDetail>;
  getParkingReviews(parkingId: string): Promise<ParkingReview[]>;
  listOwnerParkingSpots(ownerId: string): Promise<OwnerParkingSpot[]>;
}
