import {
  DEFAULT_SEARCH_RADIUS_METERS,
  OWNER_PARKINGS_PATH,
  PARKINGS_PATH,
  REVIEWS_PATH,
} from '@/services/parking/constants';
import {
  parseOwnerParkingSpotDetails,
  parseParkingItems,
  parseParkingPhotoMetadata,
  parseParkingReviews,
  parseParkingSpotDetail,
} from '@/services/parking/parsers';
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
  ParkingReview,
  ParkingSpotDetail,
  SearchParkingSpotsParams,
  UpdateOwnerParkingPricingInput,
  UpdateOwnerParkingRulesInput,
  UpdateParkingPhotoMetadataInput,
} from '@/services/parking/types';
import { inferImageName, inferImageType } from '@/utils/avatar-image';

import { baseApi } from './base-api';

type ApiRecord = Record<string, unknown>;

function isRecord(value: unknown): value is ApiRecord {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}

export type CreateParkingListingRequestBody = {
  address: string;
  call_before_arrival_minutes?: number;
  daily_rate: number;
  description?: string;
  entry_code?: string;
  entry_instructions?: string;
  hourly_rate: number;
  latitude: number;
  longitude: number;
  max_vehicle_size: string;
  minimum_booking_duration_hours: number;
  no_overnight_parking: boolean;
  overnight_removal_time?: string;
  requires_call_before_arrival: boolean;
  requires_entry_code: boolean;
  spot_type: string;
  title: string;
};

export type UpdateOwnerParkingPricingRequestBody = {
  daily_rate?: number;
  hourly_rate?: number;
  minimum_booking_duration_hours?: number;
};

export type UpdateOwnerParkingRulesRequestBody = {
  call_before_arrival_minutes?: number | null;
  entry_code?: string | null;
  entry_instructions?: string | null;
  no_overnight_parking?: boolean;
  overnight_removal_time?: string | null;
  requires_call_before_arrival?: boolean;
  requires_entry_code?: boolean;
};

export type UpdateParkingPhotoMetadataRequestBody = {
  is_cover?: boolean;
  photo_id: string;
  sort_order?: number;
};

export type ReorderParkingPhotosRequestBody = {
  photo_ids: string[];
};

export type CreateReviewRequestBody = {
  parking_id: string;
  rating: number;
  review_text?: string;
  easy_access: boolean;
  safe: boolean;
  accurate_listing: boolean;
  great_host: boolean;
  clean: boolean;
};

export function buildCreateReviewRequestBody(input: CreateReviewInput): CreateReviewRequestBody {
  const body: CreateReviewRequestBody = {
    parking_id: input.parkingId,
    rating: input.rating,
    easy_access: input.easyAccess,
    safe: input.safe,
    accurate_listing: input.accurateListing,
    great_host: input.greatHost,
    clean: input.clean,
  };

  const reviewText = input.reviewText?.trim();
  if (reviewText) {
    body.review_text = reviewText;
  }

  return body;
}

function parseCreateReviewResult(payload: unknown): CreateReviewResult {
  const root = isRecord(payload) ? payload : {};
  const attached = isRecord(root.attached) ? root.attached : root;
  const id =
    (typeof attached.id === 'string' ? attached.id : null) ??
    (typeof attached.review_id === 'string' ? attached.review_id : null);
  return { reviewId: id };
}

type ListOwnerParkingSpotsRequest = {
  ownerId: string;
  params?: ListOwnerParkingSpotsParams;
};

function readStringField(record: ApiRecord, keys: string[]): string | null {
  for (const key of keys) {
    const value = record[key];
    if (typeof value === 'string' && value.trim()) {
      return value;
    }
  }

  return null;
}

function normalizeOvernightRemovalTime(value: string | null | undefined): string | null {
  const trimmedValue = value?.trim();
  if (!trimmedValue) {
    return null;
  }

  const hhMmSsMatch = trimmedValue.match(/^(\d{2}:\d{2})(:\d{2})$/);
  if (hhMmSsMatch) {
    return hhMmSsMatch[1];
  }

  return trimmedValue;
}

function readPhotoDownloadUrl(payload: unknown): string {
  if (typeof payload === 'string' && payload.trim()) {
    return payload;
  }

  const root = isRecord(payload) ? payload : {};
  const attached = isRecord(root.attached) ? root.attached : root.attached;

  if (typeof attached === 'string' && attached.trim()) {
    return attached;
  }

  const records = [
    isRecord(root.attached) ? root.attached : null,
    isRecord(root.data) ? root.data : null,
    isRecord(root.result) ? root.result : null,
    root,
  ].filter((record): record is ApiRecord => record !== null);

  for (const record of records) {
    const url = readStringField(record, [
      'download_url',
      'downloadUrl',
      'url',
      'signed_url',
      'signedUrl',
      'public_url',
      'publicUrl',
      'photo_url',
      'photoUrl',
    ]);

    if (url) {
      return url;
    }
  }

  return '';
}

function findParkingId(value: unknown, depth = 0): string | null {
  if (depth > 3) {
    return null;
  }

  if (typeof value === 'string' && value.trim()) {
    return value;
  }

  if (Array.isArray(value)) {
    for (const item of value) {
      const id = findParkingId(item, depth + 1);
      if (id) {
        return id;
      }
    }
    return null;
  }

  if (!isRecord(value)) {
    return null;
  }

  const directId = readStringField(value, ['parking_id', 'parkingId', 'id', 'uuid']);
  if (directId) {
    return directId;
  }

  for (const key of ['attached', 'data', 'result', 'parking', 'parking_spot', 'listing', 'item']) {
    const id = findParkingId(value[key], depth + 1);
    if (id) {
      return id;
    }
  }

  return null;
}

export function parseCreateParkingListingResponse(payload: unknown): CreateParkingListingResult {
  return {
    parkingId: findParkingId(payload),
  };
}

export function buildCreateParkingListingRequestBody(
  input: CreateParkingListingInput,
): CreateParkingListingRequestBody {
  const body: CreateParkingListingRequestBody = {
    address: input.address,
    daily_rate: input.dailyRate,
    hourly_rate: input.hourlyRate,
    latitude: input.latitude,
    longitude: input.longitude,
    max_vehicle_size: input.maxVehicleSize,
    minimum_booking_duration_hours: 1,
    no_overnight_parking: input.noOvernightParking ?? false,
    requires_call_before_arrival: input.requiresCallBeforeArrival ?? false,
    requires_entry_code: input.requiresEntryCode ?? false,
    spot_type: input.spotType,
    title: input.title,
  };

  if (input.callBeforeArrivalMinutes != null) {
    body.call_before_arrival_minutes = input.callBeforeArrivalMinutes;
  }

  const description = input.description.trim();
  if (description) {
    body.description = description;
  }

  const entryCode = input.entryCode?.trim();
  if (entryCode) {
    body.entry_code = entryCode;
  }

  const entryInstructions = input.entryInstructions?.trim();
  if (entryInstructions) {
    body.entry_instructions = entryInstructions;
  }

  const overnightRemovalTime = normalizeOvernightRemovalTime(input.overnightRemovalTime);
  if (overnightRemovalTime) {
    body.overnight_removal_time = overnightRemovalTime;
  }

  return body;
}

export function buildParkingPhotosFormData(photos: ParkingListingPhotoInput[]): FormData {
  const body = new FormData();

  photos.forEach((photo) => {
    body.append('images', {
      uri: photo.uri,
      name: inferImageName(photo),
      type: inferImageType(photo),
    } as unknown as Blob);
  });

  return body;
}

export function buildParkingPhotoFormData(photo: ParkingListingPhotoInput): FormData {
  const body = new FormData();

  body.append('image', {
    uri: photo.uri,
    name: inferImageName(photo),
    type: inferImageType(photo),
  } as unknown as Blob);

  return body;
}

export function buildUpdateOwnerParkingPricingRequestBody(
  input: UpdateOwnerParkingPricingInput,
): UpdateOwnerParkingPricingRequestBody {
  const body: UpdateOwnerParkingPricingRequestBody = {};

  if (input.dailyRate != null) {
    body.daily_rate = input.dailyRate;
  }

  if (input.hourlyRate != null) {
    body.hourly_rate = input.hourlyRate;
  }

  if (input.minimumBookingDurationHours != null) {
    body.minimum_booking_duration_hours = input.minimumBookingDurationHours;
  }

  return body;
}

export function buildUpdateOwnerParkingRulesRequestBody(
  input: UpdateOwnerParkingRulesInput,
): UpdateOwnerParkingRulesRequestBody {
  const body: UpdateOwnerParkingRulesRequestBody = {};

  if (input.callBeforeArrivalMinutes !== undefined) {
    body.call_before_arrival_minutes = input.callBeforeArrivalMinutes;
  }

  if (input.entryCode !== undefined) {
    body.entry_code = input.entryCode?.trim() || null;
  }

  if (input.entryInstructions !== undefined) {
    body.entry_instructions = input.entryInstructions?.trim() || null;
  }

  if (input.noOvernightParking !== undefined) {
    body.no_overnight_parking = input.noOvernightParking;
  }

  if (input.overnightRemovalTime !== undefined) {
    body.overnight_removal_time = normalizeOvernightRemovalTime(input.overnightRemovalTime);
  }

  if (input.requiresCallBeforeArrival !== undefined) {
    body.requires_call_before_arrival = input.requiresCallBeforeArrival;
  }

  if (input.requiresEntryCode !== undefined) {
    body.requires_entry_code = input.requiresEntryCode;
  }

  return body;
}

export function buildUpdateParkingPhotoMetadataRequestBody(
  input: UpdateParkingPhotoMetadataInput,
): UpdateParkingPhotoMetadataRequestBody {
  const body: UpdateParkingPhotoMetadataRequestBody = {
    photo_id: input.photoId,
  };

  if (input.isCover !== undefined) {
    body.is_cover = input.isCover;
  }

  if (input.sortOrder !== undefined) {
    body.sort_order = input.sortOrder;
  }

  return body;
}

export function buildReorderParkingPhotosRequestBody(
  photoIds: string[],
): ReorderParkingPhotosRequestBody {
  return {
    photo_ids: photoIds,
  };
}

function buildPaginationParams(
  params?: {
    limit?: number;
    offset?: number;
  } | void,
): Record<string, string> {
  return {
    ...(params?.limit != null ? { limit: String(params.limit) } : {}),
    ...(params?.offset != null ? { offset: String(params.offset) } : {}),
  };
}

function emptyToUndefined(params: Record<string, string>): Record<string, string> | undefined {
  return Object.keys(params).length > 0 ? params : undefined;
}

export function buildParkingSearchRequestParams(
  params?: SearchParkingSpotsParams | void,
): Record<string, string> | undefined {
  const searchParams: Record<string, string> = {
    ...buildPaginationParams(params),
  };

  if (params?.vehicleTypes && params.vehicleTypes.length > 0) {
    searchParams.vehicle_type = params.vehicleTypes.join(',');
  }
  if (params?.sortBy) {
    searchParams.sort_by = params.sortBy;
  }
  if (params?.desc != null) {
    searchParams.desc = String(params.desc);
  }

  if (params?.latitude == null || params.longitude == null) {
    return emptyToUndefined(searchParams);
  }

  searchParams.latitude = String(params.latitude);
  searchParams.longitude = String(params.longitude);
  searchParams.radius_m = String(params.radiusMeters ?? DEFAULT_SEARCH_RADIUS_METERS);

  return searchParams;
}

export const parkingApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    createParkingListing: build.mutation<CreateParkingListingResult, CreateParkingListingInput>({
      query: (input) => ({
        url: PARKINGS_PATH,
        method: 'POST',
        body: buildCreateParkingListingRequestBody(input),
      }),
      transformResponse: (payload: unknown) => parseCreateParkingListingResponse(payload),
    }),
    bulkUploadParkingPhotos: build.mutation<
      void,
      { parkingId: string; photos: ParkingListingPhotoInput[] }
    >({
      query: ({ parkingId, photos }) => ({
        url: `${PARKINGS_PATH}/${parkingId}/photos/bulk`,
        method: 'POST',
        body: buildParkingPhotosFormData(photos),
      }),
      transformResponse: () => undefined,
    }),
    uploadParkingPhoto: build.mutation<
      ParkingPhotoMetadata,
      { parkingId: string; photo: ParkingListingPhotoInput }
    >({
      query: ({ parkingId, photo }) => ({
        url: `${PARKINGS_PATH}/${parkingId}/photos`,
        method: 'POST',
        body: buildParkingPhotoFormData(photo),
      }),
      transformResponse: (payload: unknown, _meta, { parkingId }) => {
        const parsed = parseParkingPhotoMetadata(payload, parkingId);
        if (!parsed) {
          throw new Error('Parking photo endpoint returned an invalid record');
        }
        return parsed;
      },
    }),

    // Search is a mutation because it fires on user action with varying params.
    searchParkingSpots: build.mutation<ExploreParkingItem[], SearchParkingSpotsParams | void>({
      query: (params) => ({
        url: PARKINGS_PATH,
        method: 'GET',
        params: buildParkingSearchRequestParams(params),
      }),
      transformResponse: (payload: unknown) => parseParkingItems(payload),
    }),

    // Parking detail is a query so results are cached by parkingId.
    // Call with { subscribe: false } for one-shot imperative fetches.
    getParkingSpotDetail: build.query<ParkingSpotDetail, string>({
      query: (parkingId) => ({
        url: `${PARKINGS_PATH}/${parkingId}`,
        method: 'GET',
      }),
      transformResponse: (payload: unknown) => {
        const parsed = parseParkingSpotDetail(payload);
        if (!parsed) {
          throw new Error('Parking detail endpoint returned an invalid record');
        }
        return parsed;
      },
    }),
    getOwnerParkingSpotDetails: build.mutation<OwnerParkingSpotDetails, string>({
      query: (parkingId) => ({
        url: `${PARKINGS_PATH}/owner/${parkingId}`,
        method: 'GET',
      }),
      transformResponse: (payload: unknown) => {
        const parsed = parseOwnerParkingSpotDetails(payload);
        if (!parsed) {
          throw new Error('Owner parking detail endpoint returned an invalid record');
        }
        return parsed;
      },
    }),
    updateOwnerParkingPricing: build.mutation<
      void,
      { parkingId: string; input: UpdateOwnerParkingPricingInput }
    >({
      query: ({ parkingId, input }) => ({
        url: `${PARKINGS_PATH}/owner/${parkingId}/pricing`,
        method: 'PATCH',
        body: buildUpdateOwnerParkingPricingRequestBody(input),
      }),
      transformResponse: () => undefined,
    }),
    updateOwnerParkingRules: build.mutation<
      void,
      { parkingId: string; input: UpdateOwnerParkingRulesInput }
    >({
      query: ({ parkingId, input }) => ({
        url: `${PARKINGS_PATH}/owner/${parkingId}/rules`,
        method: 'PATCH',
        body: buildUpdateOwnerParkingRulesRequestBody(input),
      }),
      transformResponse: () => undefined,
    }),
    updateParkingPhotoMetadata: build.mutation<
      void,
      { parkingId: string; input: UpdateParkingPhotoMetadataInput }
    >({
      query: ({ parkingId, input }) => ({
        url: `${PARKINGS_PATH}/${parkingId}/photos`,
        method: 'PATCH',
        body: buildUpdateParkingPhotoMetadataRequestBody(input),
      }),
      transformResponse: () => undefined,
    }),
    deleteParkingPhoto: build.mutation<void, { parkingId: string; photoId: string }>({
      query: ({ parkingId, photoId }) => ({
        url: `${PARKINGS_PATH}/${parkingId}/photos`,
        method: 'DELETE',
        body: { photo_id: photoId },
      }),
      transformResponse: () => undefined,
    }),
    reorderParkingPhotos: build.mutation<void, { parkingId: string; photoIds: string[] }>({
      query: ({ parkingId, photoIds }) => ({
        url: `${PARKINGS_PATH}/${parkingId}/photos/order`,
        method: 'PUT',
        body: buildReorderParkingPhotosRequestBody(photoIds),
      }),
      transformResponse: () => undefined,
    }),
    deleteOwnerParkingListing: build.mutation<void, string>({
      query: (parkingId) => ({
        url: `${PARKINGS_PATH}/owner/${parkingId}`,
        method: 'DELETE',
      }),
      transformResponse: () => undefined,
    }),

    // Reviews are a query so they cache by parkingId.
    getParkingReviews: build.query<ParkingReview[], string>({
      query: (parkingId) => ({
        url: `${REVIEWS_PATH}/parking/${parkingId}`,
        method: 'GET',
      }),
      transformResponse: (payload: unknown, _meta, parkingId) =>
        parseParkingReviews(payload, parkingId),
    }),
    createReview: build.mutation<CreateReviewResult, CreateReviewInput>({
      query: (input) => ({
        url: REVIEWS_PATH,
        method: 'POST',
        body: buildCreateReviewRequestBody(input),
      }),
      transformResponse: (payload: unknown) => parseCreateReviewResult(payload),
    }),
    listOwnerParkingSpots: build.query<OwnerParkingSpot[], ListOwnerParkingSpotsRequest>({
      query: ({ ownerId, params }) => ({
        url: OWNER_PARKINGS_PATH,
        method: 'GET',
        params: {
          owner_id: ownerId,
          ...buildPaginationParams(params),
        },
      }),
      transformResponse: (payload: unknown) => parseParkingItems(payload),
    }),
    getParkingPhotoDownloadUrl: build.mutation<string, string>({
      query: (photoId) => ({
        url: `/parking-photos/${photoId}/url`,
        method: 'GET',
      }),
      transformResponse: (payload: unknown) => readPhotoDownloadUrl(payload),
    }),
  }),
});
