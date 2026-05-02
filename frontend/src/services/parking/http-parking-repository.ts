import { assertApiSuccess, unwrapApiData } from '@/services/utils';
import { parkingApi } from '@/store/api/parking-api';
import type { AppDispatch } from '@/store/store';

import type {
  CreateParkingListingInput,
  CreateParkingListingResult,
  ExploreParkingItem,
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
import { filterParkingSpotsByDistance } from './utils';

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

export class HttpParkingRepository implements ParkingRepository {
  constructor(private readonly dispatch: AppDispatch) {}

  async createParkingListing(
    input: CreateParkingListingInput,
  ): Promise<CreateParkingListingResult> {
    const result = await this.dispatch(parkingApi.endpoints.createParkingListing.initiate(input));
    const created = unwrapApiData(result, 'Parking listing creation failed');
    const photos = input.photos?.slice(0, 5) ?? [];

    if (photos.length > 0) {
      if (!created.parkingId) {
        throw new Error('Parking listing was created, but the response did not include an ID.');
      }

      const uploadResult = await this.dispatch(
        parkingApi.endpoints.bulkUploadParkingPhotos.initiate({
          parkingId: created.parkingId,
          photos,
        }),
      );
      assertApiSuccess(uploadResult, 'Parking photo upload failed');
    }

    return created;
  }

  async searchParkingSpots(params?: SearchParkingSpotsParams): Promise<ExploreParkingItem[]> {
    const result = await this.dispatch(parkingApi.endpoints.searchParkingSpots.initiate(params));
    return filterIfCenterProvided(unwrapApiData(result, 'Parking fetch failed'), params);
  }

  async getOwnerParkingSpotDetails(parkingId: string): Promise<OwnerParkingSpotDetails> {
    const result = await this.dispatch(
      parkingApi.endpoints.getOwnerParkingSpotDetails.initiate(parkingId),
    );

    return unwrapApiData(result, 'Owner parking detail fetch failed');
  }

  async updateOwnerParkingPricing(
    parkingId: string,
    input: UpdateOwnerParkingPricingInput,
  ): Promise<void> {
    const result = await this.dispatch(
      parkingApi.endpoints.updateOwnerParkingPricing.initiate({ parkingId, input }),
    );
    assertApiSuccess(result, 'Parking pricing update failed');
  }

  async updateOwnerParkingRules(
    parkingId: string,
    input: UpdateOwnerParkingRulesInput,
  ): Promise<void> {
    const result = await this.dispatch(
      parkingApi.endpoints.updateOwnerParkingRules.initiate({ parkingId, input }),
    );
    assertApiSuccess(result, 'Parking rules update failed');
  }

  async updateParkingPhotoMetadata(
    parkingId: string,
    input: UpdateParkingPhotoMetadataInput,
  ): Promise<void> {
    const result = await this.dispatch(
      parkingApi.endpoints.updateParkingPhotoMetadata.initiate({ parkingId, input }),
    );
    assertApiSuccess(result, 'Parking photo update failed');
  }

  async uploadParkingPhoto(
    parkingId: string,
    photo: ParkingListingPhotoInput,
  ): Promise<ParkingPhotoMetadata> {
    const result = await this.dispatch(
      parkingApi.endpoints.uploadParkingPhoto.initiate({ parkingId, photo }),
    );
    return unwrapApiData(result, 'Parking photo upload failed');
  }

  async deleteParkingPhoto(parkingId: string, photoId: string): Promise<void> {
    const result = await this.dispatch(
      parkingApi.endpoints.deleteParkingPhoto.initiate({ parkingId, photoId }),
    );
    assertApiSuccess(result, 'Parking photo deletion failed');
  }

  async deleteOwnerParkingListing(parkingId: string): Promise<void> {
    const result = await this.dispatch(
      parkingApi.endpoints.deleteOwnerParkingListing.initiate(parkingId),
    );
    assertApiSuccess(result, 'Parking listing deletion failed');
  }

  async getParkingSpotDetail(parkingId: string): Promise<ParkingSpotDetail> {
    const result = await this.dispatch(
      parkingApi.endpoints.getParkingSpotDetail.initiate(parkingId),
    );

    return unwrapApiData(result, 'Parking detail fetch failed');
  }

  async getParkingReviews(parkingId: string): Promise<ParkingReview[]> {
    const result = await this.dispatch(parkingApi.endpoints.getParkingReviews.initiate(parkingId));
    return unwrapApiData(result, 'Parking reviews fetch failed');
  }

  async listOwnerParkingSpots(ownerId: string): Promise<OwnerParkingSpot[]> {
    const result = await this.dispatch(
      parkingApi.endpoints.listOwnerParkingSpots.initiate(ownerId),
    );
    return unwrapApiData(result, 'Owner parking fetch failed');
  }
}
