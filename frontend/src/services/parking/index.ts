import { trackParkingSearch, trackParkingSearchFailed } from '@/services/parking/analytics';
import { createRepositoryAccessor, withReportedServiceError } from '@/services/utils';

import { HttpParkingRepository } from './http-parking-repository';
import { MockParkingRepository } from './mock-parking-repository';
import type {
  ExploreParkingItem,
  ListOwnerParkingSpotsParams,
  OwnerParkingSpot,
  ParkingRepository,
  ParkingReview,
  ParkingSpotDetail,
  SearchParkingSpotsParams,
} from './types';

export type {
  ExploreParkingItem,
  GetParkingSpotsParams,
  ListOwnerParkingSpotsParams,
  OwnerParkingSpot,
  PaginationParams,
  ParkingFeature,
  ParkingFeatureKind,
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

export async function listOwnerParkingSpots(
  ownerId: string,
  params?: ListOwnerParkingSpotsParams,
): Promise<OwnerParkingSpot[]> {
  return withReportedServiceError('parking/listOwnerParkingSpots', () =>
    getParkingRepository().listOwnerParkingSpots(ownerId, params),
  );
}

/** For testing — allows injecting a fresh repository instance. */
export function _resetParkingRepository(): void {
  repositoryAccessor.reset();
}
