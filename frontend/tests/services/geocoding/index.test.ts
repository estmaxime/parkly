import * as Location from 'expo-location';

import { _resetSearchCoordinateCache, resolveSearchCoordinate } from '@/services/geocoding';

jest.mock('expo-location', () => ({
  geocodeAsync: jest.fn(),
}));

function response(ok: boolean, payload: unknown) {
  return {
    ok,
    json: jest.fn(async () => payload),
  } as unknown as Response;
}

describe('geocoding service', () => {
  beforeEach(() => {
    _resetSearchCoordinateCache();
    jest.clearAllMocks();
    global.fetch = jest.fn();
  });

  it('returns null for blank search queries', async () => {
    await expect(resolveSearchCoordinate('   ')).resolves.toBeNull();
    expect(global.fetch).not.toHaveBeenCalled();
  });

  it('resolves and caches Nominatim coordinates by normalized query', async () => {
    (global.fetch as jest.Mock).mockResolvedValue(
      response(true, [{ lat: '48.1486', lon: '17.1077' }]),
    );

    await expect(resolveSearchCoordinate(' Bratislava ')).resolves.toEqual({
      latitude: 48.1486,
      longitude: 17.1077,
    });
    await expect(resolveSearchCoordinate('bratislava')).resolves.toEqual({
      latitude: 48.1486,
      longitude: 17.1077,
    });

    expect(global.fetch).toHaveBeenCalledTimes(1);
  });

  it('shares in-flight Nominatim lookups', async () => {
    let resolveFetch!: (value: Response) => void;
    (global.fetch as jest.Mock).mockReturnValue(
      new Promise((resolve) => {
        resolveFetch = resolve;
      }),
    );

    const first = resolveSearchCoordinate('Vienna');
    const second = resolveSearchCoordinate(' vienna ');

    resolveFetch(response(true, [{ lat: '48.2082', lon: '16.3738' }]));

    await expect(Promise.all([first, second])).resolves.toEqual([
      { latitude: 48.2082, longitude: 16.3738 },
      { latitude: 48.2082, longitude: 16.3738 },
    ]);
    expect(global.fetch).toHaveBeenCalledTimes(1);
  });

  it('falls back to Expo Location when Nominatim fails or returns invalid data', async () => {
    (global.fetch as jest.Mock).mockResolvedValue(response(false, []));
    (Location.geocodeAsync as jest.Mock).mockResolvedValue([
      { latitude: 40.7128, longitude: -74.006 },
    ]);

    await expect(resolveSearchCoordinate('New York')).resolves.toEqual({
      latitude: 40.7128,
      longitude: -74.006,
    });
  });

  it('returns null when both providers fail', async () => {
    (global.fetch as jest.Mock).mockRejectedValue(new Error('network'));
    (Location.geocodeAsync as jest.Mock).mockRejectedValue(new Error('native geocode failed'));

    await expect(resolveSearchCoordinate('Missing')).resolves.toBeNull();
  });

  it('returns null for empty, missing, or invalid Nominatim coordinates before using Expo', async () => {
    (Location.geocodeAsync as jest.Mock).mockResolvedValue([]);

    (global.fetch as jest.Mock).mockResolvedValueOnce(response(true, []));
    await expect(resolveSearchCoordinate('Empty')).resolves.toBeNull();

    (global.fetch as jest.Mock).mockResolvedValueOnce(response(true, [null]));
    await expect(resolveSearchCoordinate('Missing first')).resolves.toBeNull();

    (global.fetch as jest.Mock).mockResolvedValueOnce(
      response(true, [{ lat: 'NaN', lon: '16.1' }]),
    );
    await expect(resolveSearchCoordinate('Invalid')).resolves.toBeNull();

    (global.fetch as jest.Mock).mockResolvedValueOnce(response(true, [{ lat: 48.1, lon: '16.1' }]));
    await expect(resolveSearchCoordinate('Non string')).resolves.toBeNull();
  });
});
