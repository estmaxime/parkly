import { trackParkingSearch, trackParkingSearchFailed } from '@/services/parking/analytics';
import { createRepositoryAccessor, withReportedServiceError } from '@/services/utils';

import { HttpParkingRepository } from './http-parking-repository';
import { MockParkingRepository } from './mock-parking-repository';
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

export type {
  CreateParkingListingInput,
  CreateParkingListingResult,
  ExploreParkingItem,
  GetParkingSpotsParams,
  OwnerParkingSpot,
  ParkingFeature,
  ParkingFeatureKind,
  ParkingListingPhotoInput,
  ParkingListingSpotType,
  ParkingListingVehicleSize,
  ParkingRepository,
  ParkingReview,
  ParkingReviewAuthor,
  ParkingSpotDetail,
  ParkingSpotOwner,
  SearchParkingSpotsParams,
} from './types';

const repositoryAccessor = createRepositoryAccessor<ParkingRepository>({
  createHttp: (dispatch) => new HttpParkingRepository(dispatch),
  createMock: () => new MockParkingRepository(),
});

export function getParkingRepository(): ParkingRepository {
  return repositoryAccessor.get();
}

export async function searchParkingSpots(
  params?: SearchParkingSpotsParams,
): Promise<ExploreParkingItem[]> {
  return withReportedServiceError(
    'parking/searchParkingSpots',
    async () => {
      const spots = await getParkingRepository().searchParkingSpots(params);
      trackParkingSearch(params, spots.length);
      return spots;
    },
    () => trackParkingSearchFailed(params),
  );
}

export const getParkingSpots = searchParkingSpots;

export async function createParkingListing(
  input: CreateParkingListingInput,
): Promise<CreateParkingListingResult> {
  return withReportedServiceError('parking/createParkingListing', () =>
    getParkingRepository().createParkingListing(input),
  );
}

export async function getParkingSpotDetail(parkingId: string): Promise<ParkingSpotDetail> {
  return withReportedServiceError('parking/getParkingSpotDetail', () =>
    getParkingRepository().getParkingSpotDetail(parkingId),
  );
}

export async function getParkingReviews(parkingId: string): Promise<ParkingReview[]> {
  return withReportedServiceError('parking/getParkingReviews', () =>
    getParkingRepository().getParkingReviews(parkingId),
  );
}

export async function listOwnerParkingSpots(ownerId: string): Promise<OwnerParkingSpot[]> {
  return withReportedServiceError('parking/listOwnerParkingSpots', () =>
    getParkingRepository().listOwnerParkingSpots(ownerId),
  );
}

/** For testing — allows injecting a fresh repository instance. */
export function _resetParkingRepository(): void {
  repositoryAccessor.reset();
}
