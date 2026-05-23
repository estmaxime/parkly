import * as Linking from 'expo-linking';
import { Platform } from 'react-native';

import type { ActiveBooking } from '@/services/bookings';
import {
  buildParkingDirectionsUrls,
  formatCountdown,
  formatOwnerBookingDateTime,
  hasParkingCoordinate,
  openParkingDirections,
  secondsUntil,
} from '@/utils/bookings';

jest.mock('expo-linking', () => ({
  canOpenURL: jest.fn(),
  openURL: jest.fn(),
}));

const canOpenURL = Linking.canOpenURL as jest.MockedFunction<typeof Linking.canOpenURL>;
const openURL = Linking.openURL as jest.MockedFunction<typeof Linking.openURL>;

function setPlatformOS(os: typeof Platform.OS) {
  Object.defineProperty(Platform, 'OS', {
    configurable: true,
    get: () => os,
  });
}

const booking = (overrides: Partial<ActiveBooking> = {}): ActiveBooking => ({
  addressDetail: 'Level 2',
  addressShort: 'Main St',
  endTime: '2026-05-22T11:00:00.000Z',
  entryCode: '1234',
  hostAvatarUrl: null,
  hostId: 'host-1',
  hostIsOnline: true,
  hostName: 'Host',
  id: 'booking-1',
  latitude: 48.1486,
  longitude: 17.1077,
  parkingId: 'parking-1',
  parkingTitle: 'Garage',
  thumbnailUrl: null,
  ...overrides,
});

describe('booking list helpers', () => {
  beforeEach(() => {
    jest.useFakeTimers();
    jest.setSystemTime(new Date(2026, 4, 22, 9, 0));
    jest.clearAllMocks();
    setPlatformOS('ios');
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('formats countdown values and remaining seconds', () => {
    expect(secondsUntil(new Date(2026, 4, 22, 9, 0, 10).toISOString())).toBe(10);
    expect(secondsUntil(new Date(2026, 4, 22, 8, 59, 50).toISOString())).toBe(0);
    expect(formatCountdown(3661)).toBe('01:01:01');
  });

  it('formats owner booking date labels for today, tomorrow, and later days', () => {
    expect(
      formatOwnerBookingDateTime(
        new Date(2026, 4, 22, 10, 0).toISOString(),
        new Date(2026, 4, 22, 11, 0).toISOString(),
      ),
    ).toMatch(/^Today, /);
    expect(
      formatOwnerBookingDateTime(
        new Date(2026, 4, 23, 10, 0).toISOString(),
        new Date(2026, 4, 23, 11, 0).toISOString(),
      ),
    ).toMatch(/^Tomorrow, /);
    expect(
      formatOwnerBookingDateTime(
        new Date(2026, 4, 24, 10, 0).toISOString(),
        new Date(2026, 4, 24, 11, 0).toISOString(),
      ),
    ).toContain('May');
  });

  it('detects valid and invalid parking coordinates', () => {
    expect(hasParkingCoordinate(booking())).toBe(true);
    expect(hasParkingCoordinate(booking({ latitude: null }))).toBe(false);
    expect(hasParkingCoordinate(booking({ latitude: Number.NaN }))).toBe(false);
    expect(hasParkingCoordinate(booking({ latitude: 91 }))).toBe(false);
    expect(hasParkingCoordinate(booking({ longitude: null }))).toBe(false);
    expect(hasParkingCoordinate(booking({ longitude: Number.NaN }))).toBe(false);
    expect(hasParkingCoordinate(booking({ longitude: 181 }))).toBe(false);
  });

  it('builds platform-specific directions URLs', () => {
    expect(buildParkingDirectionsUrls(48.1486, 17.1077)[0]).toContain('maps.apple.com');

    setPlatformOS('android');
    expect(buildParkingDirectionsUrls(48.1486, 17.1077)[0]).toContain('google.navigation');

    setPlatformOS('web');
    expect(buildParkingDirectionsUrls(48.1486, 17.1077)).toEqual([
      'https://www.google.com/maps/dir/?api=1&destination=48.1486%2C17.1077&travelmode=driving',
    ]);
  });

  it('opens the first supported directions URL', async () => {
    canOpenURL.mockResolvedValueOnce(false).mockResolvedValueOnce(true);
    openURL.mockResolvedValue(undefined);

    await openParkingDirections(48.1486, 17.1077);

    expect(openURL).toHaveBeenCalledTimes(1);
    expect(openURL.mock.calls[0]?.[0]).toContain('google.com/maps');
  });

  it('falls back to the browser URL and swallows launch failures', async () => {
    canOpenURL.mockRejectedValueOnce(new Error('bad scheme')).mockResolvedValueOnce(false);
    openURL.mockRejectedValueOnce(new Error('cannot open'));

    await expect(openParkingDirections(48.1486, 17.1077)).resolves.toBeUndefined();

    expect(openURL).toHaveBeenCalledTimes(1);
    expect(openURL.mock.calls[0]?.[0]).toContain('google.com/maps');
  });
});
