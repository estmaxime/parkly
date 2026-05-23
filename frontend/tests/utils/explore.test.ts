import type { ExploreParkingItem } from '@/services/parking';
import {
  buildExploreListItems,
  buildListItems,
  formatPrice,
  getPriceButtonLabel,
  getPriceSortLabel,
  getVehicleTypeButtonLabel,
  matchesSearchQuery,
  regionFromCoordinate,
  regionFromParking,
  regionFromParkingItems,
  sortListItems,
  toCoordinate,
  toParkingVehicleSize,
} from '@/utils/explore';

const spot = (overrides: Partial<ExploreParkingItem> = {}): ExploreParkingItem => ({
  addressShort: 'Main St',
  coverPhotoId: null,
  distanceMeters: 0,
  id: 'spot-1',
  latitude: 48.1486,
  longitude: 17.1077,
  priceFrom: 4,
  pricingMode: 'per_hour',
  ratingAvg: 4.5,
  ratingCount: 10,
  title: 'Central Garage',
  ...overrides,
});

describe('explore helpers', () => {
  it('formats prices, coordinates, regions, and vehicle labels', () => {
    expect(formatPrice(4)).toBe('$4.00');
    expect(toCoordinate(spot())).toEqual({ latitude: 48.1486, longitude: 17.1077 });
    expect(regionFromParking(spot())).toMatchObject({ latitudeDelta: expect.any(Number) });
    expect(regionFromParking(spot(), 0.02)).toMatchObject({ latitudeDelta: 0.02 });
    expect(regionFromCoordinate({ latitude: 1, longitude: 2 })).toMatchObject({
      longitudeDelta: expect.any(Number),
    });
    expect(regionFromCoordinate({ latitude: 1, longitude: 2 }, 0.03)).toEqual({
      latitude: 1,
      latitudeDelta: 0.03,
      longitude: 2,
      longitudeDelta: 0.03,
    });
    expect(getVehicleTypeButtonLabel(null)).toBe('Vehicle Type');
    expect(getVehicleTypeButtonLabel('SUV')).toBe('SUV');
    expect(toParkingVehicleSize('Compact')).toBe('compact');
  });

  it('builds map regions from zero, one, or many parking items', () => {
    expect(regionFromParkingItems([])).toBeNull();
    expect(regionFromParkingItems([spot()], 0.01)).toMatchObject({
      latitude: 48.1486,
      longitude: 17.1077,
    });
    expect(
      regionFromParkingItems(
        [
          spot({ id: 'a', latitude: 48, longitude: 17 }),
          spot({ id: 'b', latitude: 49, longitude: 18 }),
        ],
        0.01,
      ),
    ).toMatchObject({
      latitude: 48.5,
      latitudeDelta: 1.35,
      longitude: 17.5,
      longitudeDelta: 1.35,
    });
  });

  it('sorts list items by distance and price with distance tie-breakers', () => {
    const items = [
      { distanceMiles: 3, spot: spot({ id: 'a', priceFrom: 4 }) },
      { distanceMiles: 1, spot: spot({ id: 'b', priceFrom: 4 }) },
      { distanceMiles: 2, spot: spot({ id: 'c', priceFrom: 6 }) },
    ];

    expect(sortListItems(items, 'none').map((item) => item.spot.id)).toEqual(['b', 'c', 'a']);
    expect(sortListItems(items, 'lowToHigh').map((item) => item.spot.id)).toEqual(['b', 'a', 'c']);
    expect(sortListItems(items, 'highToLow').map((item) => item.spot.id)).toEqual(['c', 'b', 'a']);
  });

  it('formats price sort labels', () => {
    expect(getPriceSortLabel('lowToHigh')).toBe('Lowest first');
    expect(getPriceSortLabel('unknown' as never)).toBe('Price');
    expect(getPriceButtonLabel('none')).toBe('Price');
    expect(getPriceButtonLabel('highToLow')).toBe('Highest first');
  });

  it('filters list items by query and defaults the user coordinate', () => {
    const spots = [
      spot({ addressShort: 'Main St', id: 'a', searchText: 'covered garage', title: 'Garage' }),
      spot({ addressShort: 'Side St', id: 'b', title: 'Driveway' }),
    ];

    expect(matchesSearchQuery(spots[0]!, '')).toBe(true);
    expect(matchesSearchQuery(spots[0]!, 'covered')).toBe(true);
    expect(matchesSearchQuery(spots[1]!, 'side')).toBe(true);
    expect(matchesSearchQuery(spots[1]!, 'covered')).toBe(false);
    expect(
      buildListItems(spots, { latitude: 48.1486, longitude: 17.1077 }, 'covered', 'none').map(
        (item) => item.spot.id,
      ),
    ).toEqual(['a']);
    expect(buildExploreListItems(spots, '', 'none')).toHaveLength(2);
  });
});
