import { trackParkingSearch, trackParkingSearchFailed } from '@/services/parking/analytics';
import { createRepositoryAccessor, withReportedServiceError } from '@/services/utils';

import { HttpParkingRepository } from './http-parking-repository';
import { MockParkingRepository } from './mock-parking-repository';
import type {
  CreateParkingListingInput,
  CreateParkingListingResult,
  CreateReviewInput,
  CreateReviewResult,
  ExploreParkingItem,
  ListOwnerParkingSpotsParams,
  OwnerParkingSpot,
  OwnerParkingSpotDetails,
  ParkingListingPhotoInput,
  ParkingPhotoMetadata,
  ParkingRepository,
  ParkingReview,
  ParkingSpotDetail,
  SearchParkingSpotsParams,
  UpdateOwnerParkingPricingInput,
  UpdateOwnerParkingRulesInput,
  UpdateParkingPhotoMetadataInput,
} from './types';

export type {
  CreateParkingListingInput,
  CreateParkingListingResult,
  CreateReviewInput,
  CreateReviewResult,
  ExploreParkingItem,
  GetParkingSpotsParams,
  ListOwnerParkingSpotsParams,
  OwnerParkingSpot,
  OwnerParkingSpotDetails,
  PaginationParams,
  ParkingFeature,
  ParkingFeatureKind,
  ParkingListingPhotoInput,
  ParkingListingSpotType,
  ParkingListingVehicleSize,
  ParkingPhotoMetadata,
  ParkingRepository,
  ParkingReview,
  ParkingReviewAuthor,
  ParkingSpotDetail,
  ParkingSpotOwner,
  SearchParkingSpotsParams,
  UpdateOwnerParkingPricingInput,
  UpdateOwnerParkingRulesInput,
  UpdateParkingPhotoMetadataInput,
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

export async function getOwnerParkingSpotDetails(
  parkingId: string,
): Promise<OwnerParkingSpotDetails> {
  return withReportedServiceError('parking/getOwnerParkingSpotDetails', () =>
    getParkingRepository().getOwnerParkingSpotDetails(parkingId),
  );
}

export async function updateOwnerParkingPricing(
  parkingId: string,
  input: UpdateOwnerParkingPricingInput,
): Promise<void> {
  return withReportedServiceError('parking/updateOwnerParkingPricing', () =>
    getParkingRepository().updateOwnerParkingPricing(parkingId, input),
  );
}

export async function updateOwnerParkingRules(
  parkingId: string,
  input: UpdateOwnerParkingRulesInput,
): Promise<void> {
  return withReportedServiceError('parking/updateOwnerParkingRules', () =>
    getParkingRepository().updateOwnerParkingRules(parkingId, input),
  );
}

export async function updateParkingPhotoMetadata(
  parkingId: string,
  input: UpdateParkingPhotoMetadataInput,
): Promise<void> {
  return withReportedServiceError('parking/updateParkingPhotoMetadata', () =>
    getParkingRepository().updateParkingPhotoMetadata(parkingId, input),
  );
}

export async function uploadParkingPhoto(
  parkingId: string,
  photo: ParkingListingPhotoInput,
): Promise<ParkingPhotoMetadata> {
  return withReportedServiceError('parking/uploadParkingPhoto', () =>
    getParkingRepository().uploadParkingPhoto(parkingId, photo),
  );
}

export async function deleteParkingPhoto(parkingId: string, photoId: string): Promise<void> {
  return withReportedServiceError('parking/deleteParkingPhoto', () =>
    getParkingRepository().deleteParkingPhoto(parkingId, photoId),
  );
}

export async function reorderParkingPhotos(parkingId: string, photoIds: string[]): Promise<void> {
  return withReportedServiceError('parking/reorderParkingPhotos', () =>
    getParkingRepository().reorderParkingPhotos(parkingId, photoIds),
  );
}

export async function deleteOwnerParkingListing(parkingId: string): Promise<void> {
  return withReportedServiceError('parking/deleteOwnerParkingListing', () =>
    getParkingRepository().deleteOwnerParkingListing(parkingId),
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

export async function createReview(input: CreateReviewInput): Promise<CreateReviewResult> {
  return withReportedServiceError('parking/createReview', () =>
    getParkingRepository().createReview(input),
  );
}

export async function listOwnerParkingSpots(
  ownerId: string,
  params?: ListOwnerParkingSpotsParams,
  forceRefetch?: boolean,
): Promise<OwnerParkingSpot[]> {
  return withReportedServiceError('parking/listOwnerParkingSpots', () =>
    getParkingRepository().listOwnerParkingSpots(ownerId, params, forceRefetch),
  );
}

/** For testing — allows injecting a fresh repository instance. */
export function _resetParkingRepository(): void {
  repositoryAccessor.reset();
}
