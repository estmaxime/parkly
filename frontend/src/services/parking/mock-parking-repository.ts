import {
  MOCK_DELAY_MS,
  MOCK_EXPLORE_ITEMS,
  MOCK_OWNER_PARKING_ITEMS,
  MOCK_PARKING_DETAILS,
  MOCK_PARKING_REVIEWS,
} from './constants';
import type {
  CreateParkingListingInput,
  CreateParkingListingResult,
  ExploreParkingItem,
  OwnerParkingSpot,
  ParkingRepository,
  ParkingReview,
  ParkingSpotDetail,
  SearchParkingSpotsParams,
} from './types';
import { filterParkingSpotsByDistance } from './utils';

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

function hasSearchCenter(
  params: SearchParkingSpotsParams | undefined,
): params is SearchParkingSpotsParams & { latitude: number; longitude: number } {
  return params?.latitude != null && params.longitude != null;
}

function filterIfCenterProvided(
  spots: ExploreParkingItem[],
  params?: SearchParkingSpotsParams,
): ExploreParkingItem[] {
  if (!hasSearchCenter(params)) {
    return spots;
  }

  return filterParkingSpotsByDistance(
    spots,
    params.latitude,
    params.longitude,
    params.radiusMeters,
  );
}

export class MockParkingRepository implements ParkingRepository {
  private readonly createdOwnerSpots: OwnerParkingSpot[] = [];

  async createParkingListing(
    input: CreateParkingListingInput,
  ): Promise<CreateParkingListingResult> {
    await delay(MOCK_DELAY_MS);

    const parkingId = `mock-created-${Date.now()}`;
    this.createdOwnerSpots.unshift({
      id: parkingId,
      title: input.title,
      addressShort: input.address,
      searchText: `${input.title} ${input.address} ${input.spotType} ${input.maxVehicleSize}`,
      latitude: input.latitude,
      longitude: input.longitude,
      priceFrom: input.hourlyRate,
      pricingMode: 'per_hour',
      ratingAvg: 0,
      ratingCount: 0,
      distanceMeters: 0,
      coverPhotoId: null,
    });

    return { parkingId };
  }

  async searchParkingSpots(params?: SearchParkingSpotsParams): Promise<ExploreParkingItem[]> {
    await delay(MOCK_DELAY_MS);
    return filterIfCenterProvided(MOCK_EXPLORE_ITEMS, params);
  }

  async getParkingSpotDetail(parkingId: string): Promise<ParkingSpotDetail> {
    await delay(MOCK_DELAY_MS);

    const detail = MOCK_PARKING_DETAILS.find((item) => item.id === parkingId);
    if (!detail) {
      throw new Error('Parking spot not found');
    }

    return detail;
  }

  async getParkingReviews(parkingId: string): Promise<ParkingReview[]> {
    await delay(MOCK_DELAY_MS);

    return MOCK_PARKING_REVIEWS.filter((review) => review.parkingId === parkingId);
  }

  async listOwnerParkingSpots(_ownerId: string): Promise<OwnerParkingSpot[]> {
    await delay(MOCK_DELAY_MS);
    return [...this.createdOwnerSpots, ...MOCK_OWNER_PARKING_ITEMS];
  }
}
