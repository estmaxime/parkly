import {
  buildCarPlayPayloads,
  formatDistance,
  formatPrice,
  toCarPlayPayload,
} from '@/services/carplay/transformers';
import type { ExploreParkingItem } from '@/services/parking/types';

function makeSpot(overrides: Partial<ExploreParkingItem> = {}): ExploreParkingItem {
  return {
    id: 'spot-1',
    title: 'Mission Garage',
    addressShort: '450 Mission St',
    latitude: 37.7732,
    longitude: -122.4177,
    priceFrom: 8,
    pricingMode: 'per_hour',
    ratingAvg: 4.6,
    ratingCount: 17,
    distanceMeters: 230,
    coverPhotoId: null,
    ...overrides,
  };
}

describe('formatDistance', () => {
  it('formats short distances in miles', () => {
    expect(formatDistance(230)).toBe('0.1 mi');
    expect(formatDistance(0)).toBe('<0.1 mi');
  });

  it('formats longer distances in miles', () => {
    expect(formatDistance(1234)).toBe('0.8 mi');
    expect(formatDistance(2500)).toBe('1.6 mi');
  });

  it('returns empty string for invalid distances', () => {
    expect(formatDistance(NaN)).toBe('');
    expect(formatDistance(-50)).toBe('');
  });
});

describe('formatPrice', () => {
  it('renders integer prices without decimals', () => {
    expect(formatPrice(8, 'per_hour')).toBe('from $8/hr');
    expect(formatPrice(12, 'per_day')).toBe('from $12/day');
  });

  it('renders decimal prices with two digits', () => {
    expect(formatPrice(6.5, 'per_hour')).toBe('from $6.50/hr');
  });

  it('falls back to no suffix when pricing mode is unknown', () => {
    expect(formatPrice(5, 'per_eon')).toBe('from $5');
  });

  it('returns empty for non-positive prices', () => {
    expect(formatPrice(0, 'per_hour')).toBe('');
    expect(formatPrice(-3, 'per_hour')).toBe('');
  });
});

describe('toCarPlayPayload', () => {
  it('drops pricing/distance fields when they are blank', () => {
    const payload = toCarPlayPayload(makeSpot({ priceFrom: 0, distanceMeters: -1 }));
    expect(payload.priceLabel).toBeUndefined();
    expect(payload.formattedDistance).toBeUndefined();
  });

  it('keeps coordinate identity for navigation', () => {
    const spot = makeSpot({ latitude: 1.234, longitude: -5.678 });
    const payload = toCarPlayPayload(spot);
    expect(payload).toEqual(
      expect.objectContaining({
        id: 'spot-1',
        title: 'Mission Garage',
        latitude: 1.234,
        longitude: -5.678,
      }),
    );
  });

  it('uses the live user coordinate when backend distance metadata is stale', () => {
    const payload = toCarPlayPayload(
      makeSpot({ distanceMeters: 0, latitude: 0, longitude: 0.0058 }),
      { latitude: 0, longitude: 0 },
    );

    expect(payload.formattedDistance).toBe('0.4 mi');
  });
});

describe('buildCarPlayPayloads', () => {
  it('sorts by ascending distance', () => {
    const result = buildCarPlayPayloads([
      makeSpot({ id: 'far', distanceMeters: 900 }),
      makeSpot({ id: 'near', distanceMeters: 100 }),
      makeSpot({ id: 'mid', distanceMeters: 400 }),
    ]);
    expect(result.map((p) => p.id)).toEqual(['near', 'mid', 'far']);
  });

  it('sorts by live coordinate distance when available', () => {
    const result = buildCarPlayPayloads(
      [
        makeSpot({ id: 'far', distanceMeters: 0, latitude: 0, longitude: 0.01 }),
        makeSpot({ id: 'near', distanceMeters: 0, latitude: 0, longitude: 0.001 }),
        makeSpot({ id: 'mid', distanceMeters: 0, latitude: 0, longitude: 0.005 }),
      ],
      { latitude: 0, longitude: 0 },
    );

    expect(result.map((p) => p.id)).toEqual(['near', 'mid', 'far']);
  });

  it('caps results at the CarPlay-safe limit', () => {
    const many = Array.from({ length: 30 }, (_, index) =>
      makeSpot({ id: `spot-${index}`, distanceMeters: index * 10 }),
    );
    expect(buildCarPlayPayloads(many)).toHaveLength(12);
  });

  it('returns an empty array for empty input', () => {
    expect(buildCarPlayPayloads([])).toEqual([]);
  });
});
