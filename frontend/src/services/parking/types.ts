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

export interface SearchParkingSpotsParams {
  latitude?: number;
  longitude?: number;
  radiusMeters?: number;
}

export type GetParkingSpotsParams = SearchParkingSpotsParams;

export interface ParkingRepository {
  searchParkingSpots(params?: SearchParkingSpotsParams): Promise<ExploreParkingItem[]>;
}
