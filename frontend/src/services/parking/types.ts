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
  minimumBookingDurationHours?: number;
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

export interface PaginationParams {
  limit?: number;
  offset?: number;
}

export interface SearchParkingSpotsParams extends PaginationParams {
  latitude?: number;
  longitude?: number;
  radiusMeters?: number;
}

export type GetParkingSpotsParams = SearchParkingSpotsParams;

export type ListOwnerParkingSpotsParams = PaginationParams;

export interface ParkingRepository {
  searchParkingSpots(params?: SearchParkingSpotsParams): Promise<ExploreParkingItem[]>;
  getParkingSpotDetail(parkingId: string): Promise<ParkingSpotDetail>;
  getParkingReviews(parkingId: string): Promise<ParkingReview[]>;
  listOwnerParkingSpots(
    ownerId: string,
    params?: ListOwnerParkingSpotsParams,
  ): Promise<OwnerParkingSpot[]>;
}
