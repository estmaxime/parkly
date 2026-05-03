import { DEFAULT_EXPLORE_REGION_DELTA, INITIAL_COORDINATE } from '@/constants/explore';
import type { ExploreParkingItem } from '@/services/parking';
import type { MapRegion } from '@/types/map';
import type { Coordinate } from '@/utils/geo';
import { distanceMeters } from '@/utils/geo';

export function formatPrice(value: number): string {
  return `$${value.toFixed(2)}`;
}

export function toCoordinate(item: { latitude: number; longitude: number }): Coordinate {
  return { latitude: item.latitude, longitude: item.longitude };
}

export function regionFromParking(
  item: ExploreParkingItem,
  regionDelta = DEFAULT_EXPLORE_REGION_DELTA,
): MapRegion {
  return {
    latitude: item.latitude,
    longitude: item.longitude,
    latitudeDelta: regionDelta,
    longitudeDelta: regionDelta,
  };
}

export function regionFromCoordinate(
  coordinate: Coordinate,
  regionDelta = DEFAULT_EXPLORE_REGION_DELTA,
): MapRegion {
  return {
    latitude: coordinate.latitude,
    longitude: coordinate.longitude,
    latitudeDelta: regionDelta,
    longitudeDelta: regionDelta,
  };
}

// ---------------------------------------------------------------------------
// Vehicle filter
// ---------------------------------------------------------------------------

export const VEHICLE_TYPES = ['SUV', 'Compact', 'Van'] as const;

export type VehicleType = (typeof VEHICLE_TYPES)[number];

export function getVehicleTypeButtonLabel(selectedVehicleTypes: VehicleType[]): string {
  if (selectedVehicleTypes.length === 0) {
    return 'Vehicle Type';
  }

  if (selectedVehicleTypes.length === 1) {
    return selectedVehicleTypes[0];
  }

  return `${selectedVehicleTypes.length} types`;
}

// ---------------------------------------------------------------------------
// List selectors
// ---------------------------------------------------------------------------

export type PriceSort = 'none' | 'lowToHigh' | 'highToLow';

export type PriceSortOption = {
  id: PriceSort;
  label: string;
};

export const PRICE_SORT_OPTIONS: PriceSortOption[] = [
  { id: 'lowToHigh', label: 'Lowest first' },
  { id: 'highToLow', label: 'Highest first' },
];

export const METERS_PER_MILE = 1609.344;

export type ExploreListItem = {
  distanceMiles: number;
  spot: ExploreParkingItem;
};

export function sortListItems(items: ExploreListItem[], priceSort: PriceSort): ExploreListItem[] {
  switch (priceSort) {
    case 'lowToHigh':
      return [...items].sort((a, b) => {
        if (a.spot.priceFrom === b.spot.priceFrom) {
          return a.distanceMiles - b.distanceMiles;
        }
        return a.spot.priceFrom - b.spot.priceFrom;
      });
    case 'highToLow':
      return [...items].sort((a, b) => {
        if (a.spot.priceFrom === b.spot.priceFrom) {
          return a.distanceMiles - b.distanceMiles;
        }
        return b.spot.priceFrom - a.spot.priceFrom;
      });
    case 'none':
    default:
      return [...items].sort((a, b) => a.distanceMiles - b.distanceMiles);
  }
}

export function getPriceSortLabel(priceSort: PriceSort): string {
  return PRICE_SORT_OPTIONS.find((option) => option.id === priceSort)?.label ?? 'Price';
}

export function getPriceButtonLabel(priceSort: PriceSort): string {
  if (priceSort === 'none') {
    return 'Price';
  }

  return getPriceSortLabel(priceSort);
}

export function matchesSearchQuery(item: ExploreParkingItem, normalizedQuery: string): boolean {
  if (!normalizedQuery) {
    return true;
  }

  const haystack = (item.searchText ?? `${item.title} ${item.addressShort}`).toLowerCase();
  return haystack.includes(normalizedQuery);
}

export function buildListItems(
  spots: ExploreParkingItem[],
  userCoordinate: Coordinate,
  searchQuery: string,
  priceSort: PriceSort,
): ExploreListItem[] {
  const normalizedQuery = searchQuery.trim().toLowerCase();

  const filtered = spots
    .map((spot) => ({
      spot,
      distanceMiles:
        distanceMeters(userCoordinate, { latitude: spot.latitude, longitude: spot.longitude }) /
        METERS_PER_MILE,
    }))
    .filter(({ spot }) => matchesSearchQuery(spot, normalizedQuery));

  return sortListItems(filtered, priceSort);
}

export function buildExploreListItems(
  spots: ExploreParkingItem[],
  searchQuery: string,
  priceSort: PriceSort,
  userCoordinate: Coordinate = INITIAL_COORDINATE,
): ExploreListItem[] {
  return buildListItems(spots, userCoordinate, searchQuery, priceSort);
}
