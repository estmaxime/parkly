import type {
  ExploreParkingItem,
  OwnerParkingSpotDetails,
  ParkingFeature,
  ParkingFeatureKind,
  ParkingPhotoMetadata,
  ParkingReview,
  ParkingReviewAuthor,
  ParkingSpotDetail,
  ParkingSpotOwner,
} from '../../../src/services/parking/types';

function asRecord(value: unknown): Record<string, unknown> | null {
  return value && typeof value === 'object' ? (value as Record<string, unknown>) : null;
}

function readString(record: Record<string, unknown>, keys: string[]): string | null {
  for (const key of keys) {
    const value = record[key];
    if (typeof value === 'string' && value.trim().length > 0) {
      return value.trim();
    }
  }

  return null;
}

function readNumber(record: Record<string, unknown>, keys: string[]): number | null {
  for (const key of keys) {
    const value = record[key];

    if (typeof value === 'number' && Number.isFinite(value)) {
      return value;
    }

    if (typeof value === 'string') {
      const parsed = Number(value);
      if (Number.isFinite(parsed)) {
        return parsed;
      }
    }
  }

  return null;
}

function readBoolean(record: Record<string, unknown>, keys: string[]): boolean | null {
  for (const key of keys) {
    const value = record[key];

    if (typeof value === 'boolean') {
      return value;
    }

    if (typeof value === 'number') {
      if (value === 1) return true;
      if (value === 0) return false;
    }

    if (typeof value === 'string') {
      const normalized = value.trim().toLowerCase();
      if (['true', '1', 'yes', 'online'].includes(normalized)) {
        return true;
      }
      if (['false', '0', 'no', 'offline'].includes(normalized)) {
        return false;
      }
    }
  }

  return null;
}

function readArray(record: Record<string, unknown>, keys: string[]): unknown[] {
  for (const key of keys) {
    const value = record[key];
    if (Array.isArray(value)) {
      return value;
    }
  }

  return [];
}

function readNestedRecord(
  record: Record<string, unknown>,
  keys: string[],
): Record<string, unknown> | null {
  for (const key of keys) {
    const value = asRecord(record[key]);
    if (value) {
      return value;
    }
  }

  return null;
}

const HOURLY_PRICE_KEYS = [
  'price_from',
  'priceFrom',
  'hourly_rate',
  'hourlyRate',
  'HourlyRate',
  'hourly',
  'price_per_hour',
  'pricePerHour',
  'price',
];

const DAILY_PRICE_KEYS = [
  'daily_rate',
  'dailyRate',
  'DailyRate',
  'daily',
  'price_per_day',
  'pricePerDay',
];

const RATE_RECORD_KEYS = ['rate', 'Rate', 'price', 'Price', 'pricing', 'pricing_details'];

function readPriceFrom(record: Record<string, unknown>): number {
  const rateRecord = readNestedRecord(record, RATE_RECORD_KEYS);
  const hourlyRate =
    readNumber(record, HOURLY_PRICE_KEYS) ??
    (rateRecord ? readNumber(rateRecord, HOURLY_PRICE_KEYS) : null);

  if (hourlyRate != null) {
    return hourlyRate;
  }

  const dailyRate =
    readNumber(record, DAILY_PRICE_KEYS) ??
    (rateRecord ? readNumber(rateRecord, DAILY_PRICE_KEYS) : null);

  if (dailyRate != null) {
    return Math.round((dailyRate / 24) * 100) / 100;
  }

  return 0;
}

function collectStrings(record: Record<string, unknown>, keys: string[]): string[] {
  const values: string[] = [];

  for (const key of keys) {
    const value = readString(record, [key]);
    if (value) {
      values.push(value);
    }
  }

  return values;
}

function extractArrayPayload(payload: unknown): unknown[] {
  if (Array.isArray(payload)) {
    return payload;
  }

  const root = asRecord(payload);
  if (!root) {
    return [];
  }

  const arrayKeys = [
    'attached',
    'data',
    'items',
    'results',
    'parkings',
    'parking_spots',
    'parkingSpots',
    'spots',
    'listings',
    'list',
    'records',
    'rows',
  ];

  for (const key of arrayKeys) {
    const value = root[key];
    if (Array.isArray(value)) {
      return value;
    }
  }

  const nestedKeys = ['attached', 'data', 'result'];
  for (const nestedKey of nestedKeys) {
    const nested = asRecord(root[nestedKey]);
    if (!nested) {
      continue;
    }

    for (const key of arrayKeys) {
      const value = nested[key];
      if (Array.isArray(value)) {
        return value;
      }
    }
  }

  return [];
}

function buildSearchText(
  record: Record<string, unknown>,
  title: string,
  addressShort: string,
): string {
  const values = new Set<string>([title, addressShort]);
  const topLevelKeys = [
    'address',
    'location',
    'city',
    'town',
    'municipality',
    'district',
    'state',
    'province',
    'region',
    'postalCode',
    'postal_code',
    'postcode',
    'zip',
    'country',
  ];

  for (const value of collectStrings(record, topLevelKeys)) {
    values.add(value);
  }

  for (const nestedKey of ['address', 'location']) {
    const nested = asRecord(record[nestedKey]);
    if (!nested) {
      continue;
    }

    for (const value of collectStrings(nested, topLevelKeys)) {
      values.add(value);
    }
  }

  return [...values]
    .map((value) => value.toLowerCase())
    .join(' ')
    .trim();
}

function readCoordinates(record: Record<string, unknown>): {
  latitude: number | null;
  longitude: number | null;
} {
  const location =
    readNestedRecord(record, ['location', 'coordinates', 'position']) ??
    readNestedRecord(record, ['attached']);

  return {
    latitude:
      readNumber(record, ['latitude', 'lat']) ??
      (location ? readNumber(location, ['latitude', 'lat']) : null),
    longitude:
      readNumber(record, ['longitude', 'lng', 'lon']) ??
      (location ? readNumber(location, ['longitude', 'lng', 'lon']) : null),
  };
}

function readMinimumBookingDurationHours(record: Record<string, unknown>): number | null {
  const keys = [
    'minimum_booking_duration_hours',
    'minimumBookingDurationHours',
    'min_booking_duration_hours',
    'minBookingDurationHours',
    'minimum_duration_hours',
    'minimumDurationHours',
  ];
  const pricing = readNestedRecord(record, ['pricing', 'price', 'rates']);
  const rules = readNestedRecord(record, ['rules', 'booking_rules', 'bookingRules']);

  return (
    readNumber(record, keys) ?? readNumber(pricing ?? {}, keys) ?? readNumber(rules ?? {}, keys)
  );
}

function resolveParkingDetailRecord(payload: unknown): Record<string, unknown> | null {
  const root = asRecord(payload);
  if (!root) {
    return null;
  }

  const candidates = [root.attached, root.data, root.item, root.parking, root.result, root.details];

  for (const candidate of candidates) {
    const record = asRecord(candidate);
    if (record) {
      return record;
    }
  }

  return root;
}

function readAddress(record: Record<string, unknown>, short = false): string | null {
  const addressRecord = readNestedRecord(record, ['address', 'location']);
  const direct =
    readString(
      record,
      short
        ? ['address_short', 'addressShort', 'address_line_1', 'address', 'location']
        : ['address_full', 'addressFull', 'address', 'location'],
    ) ??
    (addressRecord
      ? readString(
          addressRecord,
          short
            ? ['short', 'address_short', 'addressShort', 'line1', 'address']
            : ['full', 'address_full', 'addressFull', 'formatted', 'address'],
        )
      : null);

  if (direct) {
    return direct;
  }

  if (!addressRecord) {
    return null;
  }

  const parts = collectStrings(addressRecord, [
    'line1',
    'line_1',
    'street',
    'city',
    'district',
    'state',
    'province',
    'country',
  ]);

  if (!parts.length) {
    return null;
  }

  return short ? parts.slice(0, 2).join(', ') : parts.join(', ');
}

function readPhotoUrls(record: Record<string, unknown>): string[] {
  const urls = new Set<string>();
  const direct = collectStrings(record, [
    'cover_photo_url',
    'coverPhotoUrl',
    'photo_url',
    'photoUrl',
    'image_url',
    'imageUrl',
  ]);

  for (const url of direct) {
    urls.add(url);
  }

  const collections = [
    ...readArray(record, ['photos', 'images', 'media', 'gallery']),
    ...readArray(readNestedRecord(record, ['attached']) ?? {}, ['photos', 'images']),
  ];

  for (const item of collections) {
    if (typeof item === 'string' && item.trim().length > 0) {
      urls.add(item.trim());
      continue;
    }

    const photoRecord = asRecord(item);
    if (!photoRecord) {
      continue;
    }

    const url = readString(photoRecord, [
      'url',
      'src',
      'photo_url',
      'photoUrl',
      'image_url',
      'imageUrl',
      'download_url',
      'downloadUrl',
    ]);

    if (url) {
      urls.add(url);
    }
  }

  return [...urls];
}

function readParkingPhotos(
  record: Record<string, unknown>,
  photoUrls: string[],
): ParkingPhotoMetadata[] {
  const items = [
    ...readArray(record, ['photos', 'parking_photos', 'parkingPhotos', 'images', 'media']),
    ...readArray(readNestedRecord(record, ['attached']) ?? {}, [
      'photos',
      'parking_photos',
      'parkingPhotos',
      'images',
    ]),
  ];

  const photos = items
    .map((item, index): ParkingPhotoMetadata | null => {
      if (typeof item === 'string' && item.trim().length > 0) {
        const url = item.trim();
        return {
          id: `url-${index}`,
          isCover: index === 0,
          photoId: null,
          sortOrder: index + 1,
          url,
        };
      }

      const photoRecord = asRecord(item);
      if (!photoRecord) {
        return null;
      }

      const photoId = readString(photoRecord, ['photo_id', 'photoId', 'id', 'ID', 'uuid']) ?? null;
      const url = readString(photoRecord, [
        'url',
        'src',
        'photo_url',
        'photoUrl',
        'image_url',
        'imageUrl',
        'download_url',
        'downloadUrl',
      ]);
      const sortOrder = readNumber(photoRecord, ['sort_order', 'sortOrder', 'order', 'position']);
      const isCover = readBoolean(photoRecord, ['is_cover', 'isCover', 'cover']);

      if (!photoId && !url) {
        return null;
      }

      return {
        id: photoId ?? `url-${index}`,
        isCover: isCover ?? index === 0,
        photoId,
        sortOrder: sortOrder ?? index + 1,
        url,
      };
    })
    .filter((photo): photo is ParkingPhotoMetadata => photo != null);

  if (photos.length > 0) {
    return photos.sort((a, b) => a.sortOrder - b.sortOrder);
  }

  if (photoUrls.length > 0) {
    return photoUrls.map((url, index) => ({
      id: `url-${index}`,
      isCover: index === 0,
      photoId: null,
      sortOrder: index + 1,
      url,
    }));
  }

  // Fallback: backend only returned photo IDs (e.g. photo_ids: string[])
  const photoIds = readArray(record, ['photo_ids', 'photoIds']);
  return photoIds
    .filter((id): id is string => typeof id === 'string' && id.trim().length > 0)
    .map((id, index) => ({
      id,
      isCover: index === 0,
      photoId: id,
      sortOrder: index + 1,
      url: null,
    }));
}

function readCoverPhotoId(record: Record<string, unknown>): string | null {
  const explicitCoverPhoto = readString(record, [
    'cover_photo_id',
    'coverPhotoId',
    'cover_photo_url',
    'coverPhotoUrl',
  ]);

  if (explicitCoverPhoto) {
    return explicitCoverPhoto;
  }

  const photos = readParkingPhotos(record, readPhotoUrls(record));
  const coverPhoto = photos.find((photo) => photo.isCover) ?? photos[0];

  return coverPhoto?.photoId ?? coverPhoto?.url ?? null;
}

function buildOwner(record: Record<string, unknown>): ParkingSpotOwner {
  const ownerRecord = readNestedRecord(record, ['owner', 'host', 'user', 'owner_user']) ?? record;

  const firstname = readString(ownerRecord, ['firstname', 'first_name']);
  const lastname = readString(ownerRecord, ['lastname', 'last_name']);
  const name =
    readString(ownerRecord, ['name', 'full_name', 'display_name']) ??
    [firstname, lastname].filter(Boolean).join(' ').trim() ??
    'Parking host';
  const isOnline =
    readBoolean(ownerRecord, ['is_online', 'isOnline', 'online_now', 'online']) ?? false;
  const statusLabel =
    readString(ownerRecord, ['status_label', 'statusLabel', 'status']) ??
    (isOnline ? 'Online now' : 'Parking host');

  return {
    id: readString(ownerRecord, ['id', 'owner_id', 'user_id']),
    name: name || 'Parking host',
    avatarUrl:
      readString(ownerRecord, ['avatar_url', 'avatarUrl', 'photo_url', 'photoUrl', 'image_url']) ??
      null,
    photoId: readString(ownerRecord, ['photo_id', 'photoId']) ?? null,
    isOnline,
    statusLabel,
  };
}

const REVIEW_PERK_LABELS: { keys: string[]; label: string }[] = [
  { keys: ['easy_access', 'easyAccess'], label: 'Easy access' },
  { keys: ['safe'], label: 'Safe' },
  { keys: ['accurate_listing', 'accurateListing'], label: 'Accurate listing' },
  { keys: ['great_host', 'greatHost'], label: 'Great host' },
  { keys: ['clean'], label: 'Clean' },
];

function readTagLabels(record: Record<string, unknown>): string[] {
  const tags = new Set<string>();

  for (const item of readArray(record, ['tags', 'labels', 'highlights'])) {
    if (typeof item === 'string' && item.trim().length > 0) {
      tags.add(item.trim());
      continue;
    }

    const tagRecord = asRecord(item);
    if (!tagRecord) {
      continue;
    }

    const label = readString(tagRecord, ['label', 'name', 'title', 'value']);
    if (label) {
      tags.add(label);
    }
  }

  // Also collect boolean perk fields used by the backend review DTO
  for (const perk of REVIEW_PERK_LABELS) {
    if (readBoolean(record, perk.keys) === true) {
      tags.add(perk.label);
    }
  }

  return [...tags].slice(0, 5);
}

function buildReviewAuthor(record: Record<string, unknown>): ParkingReviewAuthor {
  const authorRecord = readNestedRecord(record, ['author', 'reviewer', 'user', 'guest']) ?? record;
  const isNestedAuthorRecord = authorRecord !== record;
  const firstname = readString(authorRecord, ['firstname', 'first_name']);
  const lastname = readString(authorRecord, ['lastname', 'last_name']);
  const fallbackName = [firstname, lastname].filter(Boolean).join(' ').trim();
  const name =
    readString(authorRecord, ['name', 'full_name', 'display_name', 'username']) ??
    fallbackName ??
    'Parkly user';

  return {
    id: isNestedAuthorRecord
      ? readString(authorRecord, [
          'id',
          'user_id',
          'userId',
          'author_id',
          'authorId',
          'reviewer_id',
          'reviewerId',
        ])
      : readString(authorRecord, [
          'user_id',
          'userId',
          'author_id',
          'authorId',
          'reviewer_id',
          'reviewerId',
          'id',
        ]),
    name: name || 'Parkly user',
    avatarUrl:
      readString(authorRecord, ['avatar_url', 'avatarUrl', 'photo_url', 'photoUrl', 'image_url']) ??
      null,
  };
}

function clampRating(rating: number): number {
  return Math.max(1, Math.min(5, Math.round(rating)));
}

function formatReviewRelativeTime(createdAt: string | null): string {
  if (!createdAt) {
    return 'Recently';
  }

  const timestamp = Date.parse(createdAt);
  if (!Number.isFinite(timestamp)) {
    return 'Recently';
  }

  const elapsedMs = Math.max(0, Date.now() - timestamp);
  const elapsedDays = Math.floor(elapsedMs / 86_400_000);

  if (elapsedDays <= 0) {
    return 'Today';
  }

  if (elapsedDays === 1) {
    return '1 day ago';
  }

  if (elapsedDays < 7) {
    return `${elapsedDays} days ago`;
  }

  const elapsedWeeks = Math.floor(elapsedDays / 7);
  if (elapsedWeeks === 1) {
    return '1 week ago';
  }

  if (elapsedWeeks < 5) {
    return `${elapsedWeeks} weeks ago`;
  }

  const elapsedMonths = Math.floor(elapsedDays / 30);
  if (elapsedMonths <= 1) {
    return '1 month ago';
  }

  return `${elapsedMonths} months ago`;
}

function resolveReviewItems(payload: unknown): unknown[] {
  if (Array.isArray(payload)) {
    return payload;
  }

  const root = asRecord(payload);
  if (!root) {
    return [];
  }

  const directCandidates = [root.attached, root.data, root.items, root.reviews, root.results];
  for (const candidate of directCandidates) {
    if (Array.isArray(candidate)) {
      return candidate;
    }

    const record = asRecord(candidate);
    if (record) {
      const nested = [
        record.attached,
        record.data,
        record.items,
        record.reviews,
        record.results,
      ].find(Array.isArray);
      if (nested) {
        return nested;
      }
    }
  }

  return [];
}

function parseReviewRecord(
  value: unknown,
  parkingId: string,
  fallbackId: string,
): ParkingReview | null {
  const record = asRecord(value);
  if (!record) {
    return null;
  }

  const numericId = readNumber(record, ['id', 'ID']);
  const id =
    readString(record, ['id', 'ID', 'review_id', 'reviewId']) ??
    (numericId != null ? String(numericId) : fallbackId);
  const rating = readNumber(record, ['rating', 'stars', 'score', 'rating_value']);
  const createdAt = readString(record, ['created_at', 'createdAt', 'date', 'timestamp']);
  const relativeTimeLabel =
    readString(record, ['relative_time', 'relativeTime', 'time_ago', 'timeAgo']) ??
    formatReviewRelativeTime(createdAt);
  const parkingIdFromRecord = readString(record, ['parking_id', 'parkingId']) ?? parkingId;

  if (!id || rating == null) {
    return null;
  }

  return {
    id,
    parkingId: parkingIdFromRecord,
    rating: clampRating(rating),
    comment:
      readString(record, [
        'review_text',
        'reviewText',
        'comment',
        'body',
        'text',
        'content',
        'message',
      ]) ?? '',
    createdAt,
    relativeTimeLabel,
    author: buildReviewAuthor(record),
    isVerified:
      readBoolean(record, ['is_verified', 'isVerified', 'verified', 'booking_verified']) ?? false,
    tags: readTagLabels(record),
  };
}

function inferFeatureKind(input: string): ParkingFeatureKind {
  const normalized = input.toLowerCase();

  if (normalized.includes('camera') || normalized.includes('cctv')) return 'camera';
  if (normalized.includes('light') || normalized.includes('lit')) return 'sun';
  if (normalized.includes('gate') || normalized.includes('secure')) return 'shield';
  if (normalized.includes('code') || normalized.includes('key')) return 'key';
  if (normalized.includes('call') || normalized.includes('phone')) return 'phone';
  if (normalized.includes('overnight') || normalized.includes('night')) return 'moon';
  if (
    normalized.includes('garage') ||
    normalized.includes('driveway') ||
    normalized.includes('street')
  )
    return 'home';
  return 'car';
}

function normalizeFeatureLabel(input: string): string {
  const normalized = input.trim().toLowerCase();

  switch (normalized) {
    case 'cctv':
    case 'cctv 24/7':
    case 'camera security':
      return 'CCTV 24/7';
    case 'well lit':
    case 'well_lit':
    case 'well-lit':
      return 'Well Lit';
    case 'fits suv':
    case 'fits suvs':
    case 'suv':
      return 'Fits SUVs';
    case 'van':
      return 'Fits Vans';
    case 'compact':
      return 'Compact Cars';
    case 'requires entry code':
      return 'Entry Code';
    case 'requires call before arrival':
      return 'Call Ahead';
    case 'no overnight parking':
      return 'No Overnight';
    default:
      return input.trim();
  }
}

function createFeature(label: string, kind?: ParkingFeatureKind): ParkingFeature {
  const normalizedLabel = normalizeFeatureLabel(label);
  return {
    id: normalizedLabel.toLowerCase().replace(/[^a-z0-9]+/g, '-'),
    label: normalizedLabel,
    kind: kind ?? inferFeatureKind(normalizedLabel),
  };
}

function collectFeatureLabelsFromBooleans(record: Record<string, unknown>): ParkingFeature[] {
  const rules = readNestedRecord(record, ['rules']);
  const features: ParkingFeature[] = [];

  const booleanMappings: {
    keys: string[];
    label: string;
    kind: ParkingFeatureKind;
    source?: Record<string, unknown> | null;
  }[] = [
    { keys: ['cctv', 'has_cctv', 'cctv_24_7'], label: 'CCTV 24/7', kind: 'camera' },
    { keys: ['well_lit', 'wellLit', 'has_lighting'], label: 'Well Lit', kind: 'sun' },
    { keys: ['gated', 'has_gate', 'is_gated'], label: 'Gated', kind: 'shield' },
    { keys: ['paved', 'is_paved'], label: 'Paved', kind: 'car' },
    {
      keys: ['requires_entry_code', 'requiresEntryCode'],
      label: 'Entry Code',
      kind: 'key',
      source: rules,
    },
    {
      keys: ['requires_call_before_arrival', 'requiresCallBeforeArrival'],
      label: 'Call Ahead',
      kind: 'phone',
      source: rules,
    },
    {
      keys: ['no_overnight_parking', 'noOvernightParking'],
      label: 'No Overnight',
      kind: 'moon',
      source: rules,
    },
  ];

  for (const mapping of booleanMappings) {
    const source = mapping.source ?? record;
    if (source && readBoolean(source, mapping.keys)) {
      features.push(createFeature(mapping.label, mapping.kind));
    }
  }

  return features;
}

function collectFeatureLabels(record: Record<string, unknown>): ParkingFeature[] {
  const deduped = new Map<string, ParkingFeature>();
  const amenities = [
    ...readArray(record, ['amenities', 'features', 'highlights']),
    ...readArray(readNestedRecord(record, ['attached']) ?? {}, ['amenities', 'features']),
  ];

  for (const item of amenities) {
    if (typeof item === 'string' && item.trim().length > 0) {
      const feature = createFeature(item);
      deduped.set(feature.id, feature);
      continue;
    }

    const amenityRecord = asRecord(item);
    if (!amenityRecord) {
      continue;
    }

    const label = readString(amenityRecord, ['label', 'title', 'name', 'slug', 'type']);
    if (!label) {
      continue;
    }

    const feature = createFeature(label);
    deduped.set(feature.id, feature);
  }

  for (const feature of collectFeatureLabelsFromBooleans(record)) {
    deduped.set(feature.id, feature);
  }

  const spotType = readString(record, ['spot_type', 'spotType']);
  if (spotType) {
    const label = spotType.charAt(0).toUpperCase() + spotType.slice(1);
    const feature = createFeature(label, 'home');
    deduped.set(feature.id, feature);
  }

  const maxVehicleSize = readString(record, ['max_vehicle_size', 'maxVehicleSize']);
  if (maxVehicleSize) {
    const vehicleLabel =
      maxVehicleSize === 'compact'
        ? 'Compact Cars'
        : maxVehicleSize === 'suv'
          ? 'Fits SUVs'
          : maxVehicleSize === 'van'
            ? 'Fits Vans'
            : maxVehicleSize;
    const feature = createFeature(vehicleLabel, 'car');
    deduped.set(feature.id, feature);
  }

  return [...deduped.values()].slice(0, 4);
}

export function parseParkingRecord(value: unknown, fallbackId?: string): ExploreParkingItem | null {
  const root = asRecord(value);
  if (!root) {
    return null;
  }

  const nestedParking = readNestedRecord(root, [
    'parking',
    'parking_spot',
    'parkingSpot',
    'listing',
    'spot',
  ]);
  const record = nestedParking ? { ...root, ...nestedParking } : root;
  const numericId = readNumber(record, ['id', 'ID']);
  const id =
    readString(record, ['id', 'ID']) ??
    (numericId != null ? String(numericId) : (fallbackId ?? null));
  const title = readString(record, ['title', 'name']) ?? 'Parking spot';
  const addressShort =
    readAddress(record, true) ??
    readString(record, ['address_short', 'addressShort', 'address', 'location']) ??
    'Address unavailable';
  const { latitude, longitude } = readCoordinates(record);
  const priceFrom = readPriceFrom(record);
  const pricingMode = readString(record, ['pricing_mode', 'pricingMode']) ?? 'per_hour';
  const ratingAvg = readNumber(record, ['rating_avg', 'rating']) ?? 0;
  const ratingCount =
    readNumber(record, ['rating_count', 'reviewsCount', 'reviews', 'review_count']) ?? 0;
  const distanceKm = readNumber(record, ['distance_km']);
  const distanceMeters =
    (distanceKm != null ? Math.round(distanceKm * 1000) : null) ??
    readNumber(record, ['distance_meters', 'distanceMeters', 'distance_m', 'distance']) ??
    0;
  const coverPhotoId = readCoverPhotoId(record);
  const maxVehicleSize = readString(record, ['max_vehicle_size', 'maxVehicleSize']);
  const searchText = buildSearchText(record, title, addressShort);

  if (!id || latitude == null || longitude == null) {
    return null;
  }

  return {
    id,
    title,
    addressShort,
    searchText,
    latitude,
    longitude,
    priceFrom,
    pricingMode,
    ratingAvg,
    ratingCount,
    distanceMeters,
    coverPhotoId,
    maxVehicleSize:
      maxVehicleSize === 'compact' || maxVehicleSize === 'suv' || maxVehicleSize === 'van'
        ? maxVehicleSize
        : null,
  };
}

export function parseParkingItems(payload: unknown): ExploreParkingItem[] {
  const items = extractArrayPayload(payload);

  return items
    .map((item) => parseParkingRecord(item))
    .filter((item): item is ExploreParkingItem => item != null);
}

export function parseParkingSpotDetail(payload: unknown): ParkingSpotDetail | null {
  const record = resolveParkingDetailRecord(payload);
  if (!record) {
    return null;
  }

  const numericId = readNumber(record, ['id', 'ID']);
  const id = readString(record, ['id', 'ID']) ?? (numericId != null ? String(numericId) : null);
  const title = readString(record, ['title', 'name']) ?? 'Parking spot';
  const addressShort = readAddress(record, true) ?? 'Address unavailable';
  const addressFull = readAddress(record) ?? addressShort;
  const description =
    readString(record, ['description', 'details', 'summary']) ??
    'Host will share access details after booking.';
  const { latitude, longitude } = readCoordinates(record);
  const priceFrom = readPriceFrom(record);
  const pricingMode = readString(record, ['pricing_mode', 'pricingMode']) ?? 'per_hour';
  const minimumBookingDurationHours = readMinimumBookingDurationHours(record) ?? undefined;
  const ratingAvg = readNumber(record, ['rating_avg', 'rating']) ?? 0;
  const ratingCount =
    readNumber(record, ['rating_count', 'reviewsCount', 'reviews', 'review_count']) ?? 0;
  const distanceKm2 = readNumber(record, ['distance_km']);
  const distanceMeters =
    (distanceKm2 != null ? Math.round(distanceKm2 * 1000) : null) ??
    readNumber(record, ['distance_meters', 'distanceMeters', 'distance_m', 'distance']) ??
    0;
  const rawPhotoUrls = readPhotoUrls(record);
  const parkingPhotos = readParkingPhotos(record, rawPhotoUrls);

  const coverPhoto = parkingPhotos.find((photo) => photo.isCover) ?? parkingPhotos[0];
  const coverPhotoId = coverPhoto?.photoId ?? coverPhoto?.url ?? readCoverPhotoId(record);

  const photoUrls =
    rawPhotoUrls.length > 0
      ? rawPhotoUrls
      : parkingPhotos
          .map((photo) => photo.url ?? photo.photoId)
          .filter((value): value is string => Boolean(value));

  const features = collectFeatureLabels(record);
  const owner = buildOwner(record);
  const availabilityLabel =
    readString(record, ['availability_label', 'availabilityLabel', 'status']) ?? 'Available Now';

  if (!id || latitude == null || longitude == null) {
    return null;
  }

  return {
    id,
    title,
    addressShort,
    addressFull,
    description,
    latitude,
    longitude,
    priceFrom,
    pricingMode,
    ratingAvg,
    ratingCount,
    distanceMeters,
    minimumBookingDurationHours,
    coverPhotoId,
    photoUrls,
    owner,
    features,
    availabilityLabel,
  };
}

export function parseParkingPhotoMetadata(
  payload: unknown,
  fallbackParkingId: string,
): ParkingPhotoMetadata | null {
  const record = resolveParkingDetailRecord(payload);
  if (!record) {
    return null;
  }

  const photoId = readString(record, ['photo_id', 'photoId', 'id', 'ID', 'uuid']);
  const url = readString(record, [
    'download_url',
    'downloadUrl',
    'url',
    'src',
    'photo_url',
    'photoUrl',
    'image_url',
    'imageUrl',
  ]);
  const sortOrder = readNumber(record, ['sort_order', 'sortOrder', 'order', 'position']) ?? 1;

  if (!photoId && !url) {
    return null;
  }

  return {
    id: photoId ?? `${fallbackParkingId}-photo-${sortOrder}`,
    isCover: readBoolean(record, ['is_cover', 'isCover', 'cover']) ?? sortOrder === 1,
    photoId,
    sortOrder,
    url,
  };
}

export function parseOwnerParkingSpotDetails(payload: unknown): OwnerParkingSpotDetails | null {
  const record = resolveParkingDetailRecord(payload);
  const detail = parseParkingSpotDetail(payload);

  if (!record || !detail) {
    return null;
  }

  const hourlyRate = readNumber(record, HOURLY_PRICE_KEYS) ?? detail.priceFrom;
  const dailyRate = readNumber(record, DAILY_PRICE_KEYS) ?? Number((hourlyRate * 24).toFixed(2));
  const minimumBookingDurationHours =
    readNumber(record, [
      'minimum_booking_duration_hours',
      'minimumBookingDurationHours',
      'min_duration_hours',
      'minDurationHours',
    ]) ?? 1;
  const requiresEntryCode =
    readBoolean(record, ['requires_entry_code', 'requiresEntryCode']) ?? false;
  const entryCode = readString(record, ['entry_code', 'entryCode']);
  const requiresCallBeforeArrival =
    readBoolean(record, ['requires_call_before_arrival', 'requiresCallBeforeArrival']) ?? false;

  return {
    ...detail,
    callBeforeArrivalMinutes: readNumber(record, [
      'call_before_arrival_minutes',
      'callBeforeArrivalMinutes',
    ]),
    dailyRate,
    entryCode,
    entryInstructions:
      readString(record, ['entry_instructions', 'entryInstructions']) ??
      'Park on the left side, watch out for the low curb...',
    hourlyRate,
    minimumBookingDurationHours,
    noOvernightParking:
      readBoolean(record, ['no_overnight_parking', 'noOvernightParking']) ?? false,
    overnightRemovalTime: readString(record, ['overnight_removal_time', 'overnightRemovalTime']),
    photos: readParkingPhotos(record, detail.photoUrls),
    requiresCallBeforeArrival,
    requiresEntryCode,
    totalBookings: readNumber(record, ['total_bookings', 'totalBookings', 'bookings']) ?? 0,
  };
}

export function parseParkingReviews(payload: unknown, parkingId: string): ParkingReview[] {
  return resolveReviewItems(payload)
    .map((item, index) => parseReviewRecord(item, parkingId, `${parkingId}-review-${index}`))
    .filter((item): item is ParkingReview => item != null);
}
