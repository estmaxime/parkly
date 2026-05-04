import {
  MOCK_DELAY_MS,
  MOCK_EXPLORE_ITEMS,
  MOCK_OWNER_PARKING_DETAILS,
  MOCK_OWNER_PARKING_ITEMS,
  MOCK_PARKING_DETAILS,
  MOCK_PARKING_REVIEWS,
} from './constants';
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

function filterIfVehicleTypesProvided(
  spots: ExploreParkingItem[],
  params?: SearchParkingSpotsParams,
): ExploreParkingItem[] {
  if (!params?.vehicleTypes?.length) {
    return spots;
  }

  const vehicleTypes = new Set(params.vehicleTypes);
  return spots.filter((spot) => spot.maxVehicleSize && vehicleTypes.has(spot.maxVehicleSize));
}

function applyPagination<T>(items: T[], params?: ListOwnerParkingSpotsParams): T[] {
  const offset = params?.offset ?? 0;
  const limit = params?.limit ?? items.length;

  return items.slice(offset, offset + limit);
}

export class MockParkingRepository implements ParkingRepository {
  private readonly ownerDetails: OwnerParkingSpotDetails[] = MOCK_OWNER_PARKING_DETAILS.map(
    (detail) => ({
      ...detail,
      photos: detail.photos.map((photo) => ({ ...photo })),
    }),
  );
  private readonly ownerSpots: OwnerParkingSpot[] = MOCK_OWNER_PARKING_ITEMS.map((spot) => ({
    ...spot,
  }));

  async createParkingListing(
    input: CreateParkingListingInput,
  ): Promise<CreateParkingListingResult> {
    await delay(MOCK_DELAY_MS);

    const parkingId = `mock-created-${Date.now()}`;
    const ownerSpot: OwnerParkingSpot = {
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
    };

    this.ownerSpots.unshift(ownerSpot);
    this.ownerDetails.unshift({
      ...MOCK_OWNER_PARKING_DETAILS[0],
      id: parkingId,
      title: input.title,
      addressShort: input.address,
      addressFull: input.address,
      description: input.description,
      latitude: input.latitude,
      longitude: input.longitude,
      priceFrom: input.hourlyRate,
      dailyRate: input.dailyRate,
      entryCode: input.entryCode ?? null,
      entryInstructions: input.entryInstructions ?? 'Park on the left side.',
      hourlyRate: input.hourlyRate,
      minimumBookingDurationHours: input.minimumBookingDurationHours ?? 1,
      noOvernightParking: input.noOvernightParking ?? false,
      overnightRemovalTime: input.overnightRemovalTime ?? null,
      photos:
        input.photos?.map((photo, index) => ({
          id: `${parkingId}-photo-${index + 1}`,
          isCover: index === 0,
          photoId: `${parkingId}-photo-${index + 1}`,
          sortOrder: index + 1,
          url: photo.uri,
        })) ?? [],
      requiresCallBeforeArrival: input.requiresCallBeforeArrival ?? false,
      requiresEntryCode: input.requiresEntryCode ?? false,
      totalBookings: 0,
    });

    return { parkingId };
  }

  async searchParkingSpots(params?: SearchParkingSpotsParams): Promise<ExploreParkingItem[]> {
    await delay(MOCK_DELAY_MS);
    return applyPagination(
      filterIfCenterProvided(filterIfVehicleTypesProvided(MOCK_EXPLORE_ITEMS, params), params),
      params,
    );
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

  async createReview(_input: CreateReviewInput): Promise<CreateReviewResult> {
    await delay(MOCK_DELAY_MS);

    return { reviewId: `mock-review-${Date.now()}` };
  }

  async getOwnerParkingSpotDetails(parkingId: string): Promise<OwnerParkingSpotDetails> {
    await delay(MOCK_DELAY_MS);

    const detail = this.ownerDetails.find((item) => item.id === parkingId);
    if (!detail) {
      throw new Error('Parking spot not found');
    }

    return {
      ...detail,
      photos: detail.photos.map((photo) => ({ ...photo })),
    };
  }

  async listOwnerParkingSpots(
    _ownerId: string,
    params?: ListOwnerParkingSpotsParams,
  ): Promise<OwnerParkingSpot[]> {
    await delay(MOCK_DELAY_MS);
    return applyPagination(
      this.ownerSpots.map((spot) => ({ ...spot })),
      params,
    );
  }

  async updateOwnerParkingPricing(
    parkingId: string,
    input: UpdateOwnerParkingPricingInput,
  ): Promise<void> {
    await delay(MOCK_DELAY_MS);

    const detail = await this.getOwnerParkingSpotDetails(parkingId);
    const storedDetail = this.ownerDetails.find((item) => item.id === parkingId);
    const storedSpot = this.ownerSpots.find((item) => item.id === parkingId);

    if (!storedDetail) {
      throw new Error('Parking spot not found');
    }

    storedDetail.hourlyRate = input.hourlyRate ?? detail.hourlyRate;
    storedDetail.dailyRate = input.dailyRate ?? detail.dailyRate;
    storedDetail.minimumBookingDurationHours =
      input.minimumBookingDurationHours ?? detail.minimumBookingDurationHours;
    storedDetail.priceFrom = storedDetail.hourlyRate;

    if (storedSpot) {
      storedSpot.priceFrom = storedDetail.hourlyRate;
    }
  }

  async updateOwnerParkingRules(
    parkingId: string,
    input: UpdateOwnerParkingRulesInput,
  ): Promise<void> {
    await delay(MOCK_DELAY_MS);

    const detail = this.ownerDetails.find((item) => item.id === parkingId);
    if (!detail) {
      throw new Error('Parking spot not found');
    }

    detail.callBeforeArrivalMinutes =
      input.callBeforeArrivalMinutes === undefined
        ? detail.callBeforeArrivalMinutes
        : input.callBeforeArrivalMinutes;
    detail.entryCode = input.entryCode === undefined ? detail.entryCode : input.entryCode;
    detail.entryInstructions =
      input.entryInstructions === undefined
        ? detail.entryInstructions
        : (input.entryInstructions ?? '');
    detail.noOvernightParking =
      input.noOvernightParking === undefined ? detail.noOvernightParking : input.noOvernightParking;
    detail.overnightRemovalTime =
      input.overnightRemovalTime === undefined
        ? detail.overnightRemovalTime
        : input.overnightRemovalTime;
    detail.requiresCallBeforeArrival =
      input.requiresCallBeforeArrival === undefined
        ? detail.requiresCallBeforeArrival
        : input.requiresCallBeforeArrival;
    detail.requiresEntryCode =
      input.requiresEntryCode === undefined ? detail.requiresEntryCode : input.requiresEntryCode;
  }

  async updateParkingPhotoMetadata(
    parkingId: string,
    input: UpdateParkingPhotoMetadataInput,
  ): Promise<void> {
    await delay(MOCK_DELAY_MS);

    const detail = this.ownerDetails.find((item) => item.id === parkingId);
    const photo = detail?.photos.find((item) => item.photoId === input.photoId);

    if (!detail || !photo) {
      throw new Error('Parking photo not found');
    }

    if (input.isCover !== undefined) {
      detail.photos.forEach((item) => {
        item.isCover = item.photoId === input.photoId ? (input.isCover ?? false) : false;
      });
    }

    if (input.sortOrder !== undefined) {
      photo.sortOrder = input.sortOrder;
    }

    detail.photos.sort((a, b) => a.sortOrder - b.sortOrder);
  }

  async uploadParkingPhoto(
    parkingId: string,
    photo: ParkingListingPhotoInput,
  ): Promise<ParkingPhotoMetadata> {
    await delay(MOCK_DELAY_MS);

    const detail = this.ownerDetails.find((item) => item.id === parkingId);
    if (!detail) {
      throw new Error('Parking spot not found');
    }

    const photoId = `${parkingId}-photo-${Date.now()}`;
    const uploaded: ParkingPhotoMetadata = {
      id: photoId,
      isCover: detail.photos.length === 0,
      photoId,
      sortOrder: detail.photos.length + 1,
      url: photo.uri,
    };
    detail.photos.push(uploaded);

    return { ...uploaded };
  }

  async deleteParkingPhoto(parkingId: string, photoId: string): Promise<void> {
    await delay(MOCK_DELAY_MS);

    const detail = this.ownerDetails.find((item) => item.id === parkingId);
    if (!detail) {
      throw new Error('Parking spot not found');
    }

    detail.photos = detail.photos.filter((photo) => photo.photoId !== photoId);
    detail.photos.forEach((photo, index) => {
      photo.sortOrder = index + 1;
      photo.isCover = index === 0;
    });
  }

  async reorderParkingPhotos(parkingId: string, photoIds: string[]): Promise<void> {
    await delay(MOCK_DELAY_MS);

    const detail = this.ownerDetails.find((item) => item.id === parkingId);
    if (!detail) {
      throw new Error('Parking spot not found');
    }

    const photosById = new Map(detail.photos.map((photo) => [photo.photoId, photo]));
    const orderedPhotos = photoIds.map((photoId, index) => {
      const photo = photosById.get(photoId);
      if (!photo) {
        throw new Error('Parking photo not found');
      }
      return {
        ...photo,
        isCover: index === 0,
        sortOrder: index + 1,
      };
    });

    if (orderedPhotos.length !== detail.photos.length) {
      throw new Error('Parking photo order must include every photo');
    }

    detail.photos = orderedPhotos;
  }

  async deleteOwnerParkingListing(parkingId: string): Promise<void> {
    await delay(MOCK_DELAY_MS);

    const detailIndex = this.ownerDetails.findIndex((item) => item.id === parkingId);
    const spotIndex = this.ownerSpots.findIndex((item) => item.id === parkingId);

    if (detailIndex === -1 || spotIndex === -1) {
      throw new Error('Parking spot not found');
    }

    this.ownerDetails.splice(detailIndex, 1);
    this.ownerSpots.splice(spotIndex, 1);
  }
}
