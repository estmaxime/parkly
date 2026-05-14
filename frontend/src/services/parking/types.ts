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
  maxVehicleSize?: ParkingListingVehicleSize | null;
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
  photoId: string | null;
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
  minimumBookingDurationHours?: number;
  coverPhotoId?: string | null;
  photoUrls: string[];
  owner: ParkingSpotOwner;
  features: ParkingFeature[];
  availabilityLabel: string;
}

export interface ParkingPhotoMetadata {
  id: string;
  isCover: boolean;
  localImage?: number;
  photoId: string | null;
  sortOrder: number;
  url: string | null;
}

export interface OwnerParkingSpotDetails extends ParkingSpotDetail {
  callBeforeArrivalMinutes: number | null;
  dailyRate: number;
  entryCode: string | null;
  entryInstructions: string;
  hourlyRate: number;
  minimumBookingDurationHours: number;
  noOvernightParking: boolean;
  overnightRemovalTime: string | null;
  photos: ParkingPhotoMetadata[];
  requiresCallBeforeArrival: boolean;
  requiresEntryCode: boolean;
  totalBookings: number;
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

export interface UpdateOwnerParkingPricingInput {
  dailyRate?: number;
  hourlyRate?: number;
  minimumBookingDurationHours?: number;
}

export interface UpdateOwnerParkingRulesInput {
  callBeforeArrivalMinutes?: number | null;
  entryCode?: string | null;
  entryInstructions?: string | null;
  noOvernightParking?: boolean;
  overnightRemovalTime?: string | null;
  requiresCallBeforeArrival?: boolean;
  requiresEntryCode?: boolean;
}

export interface UpdateParkingPhotoMetadataInput {
  isCover?: boolean;
  photoId: string;
  sortOrder?: number;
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

export interface CreateReviewInput {
  parkingId: string;
  rating: number;
  reviewText?: string;
  easyAccess: boolean;
  safe: boolean;
  accurateListing: boolean;
  greatHost: boolean;
  clean: boolean;
}

export interface CreateReviewResult {
  reviewId: string | null;
}

export interface PaginationParams {
  limit?: number;
  offset?: number;
}

export interface SearchParkingSpotsParams extends PaginationParams {
  desc?: boolean;
  latitude?: number;
  longitude?: number;
  radiusMeters?: number;
  sortBy?: 'price' | 'rating' | 'distance' | 'created_at';
  vehicleTypes?: ParkingListingVehicleSize[];
}

export type GetParkingSpotsParams = SearchParkingSpotsParams;

export type ListOwnerParkingSpotsParams = PaginationParams;

export interface ParkingRepository {
  createParkingListing(input: CreateParkingListingInput): Promise<CreateParkingListingResult>;
  createReview(input: CreateReviewInput): Promise<CreateReviewResult>;
  deleteOwnerParkingListing(parkingId: string): Promise<void>;
  deleteParkingPhoto(parkingId: string, photoId: string): Promise<void>;
  getOwnerParkingSpotDetails(parkingId: string): Promise<OwnerParkingSpotDetails>;
  reorderParkingPhotos(parkingId: string, photoIds: string[]): Promise<void>;
  searchParkingSpots(params?: SearchParkingSpotsParams): Promise<ExploreParkingItem[]>;
  getParkingSpotDetail(parkingId: string): Promise<ParkingSpotDetail>;
  getParkingReviews(parkingId: string): Promise<ParkingReview[]>;
  listOwnerParkingSpots(
    ownerId: string,
    params?: ListOwnerParkingSpotsParams,
    forceRefetch?: boolean,
  ): Promise<OwnerParkingSpot[]>;
  updateOwnerParkingPricing(
    parkingId: string,
    input: UpdateOwnerParkingPricingInput,
  ): Promise<void>;
  updateOwnerParkingRules(parkingId: string, input: UpdateOwnerParkingRulesInput): Promise<void>;
  updateParkingPhotoMetadata(
    parkingId: string,
    input: UpdateParkingPhotoMetadataInput,
  ): Promise<void>;
  uploadParkingPhoto(
    parkingId: string,
    photo: ParkingListingPhotoInput,
  ): Promise<ParkingPhotoMetadata>;
}
