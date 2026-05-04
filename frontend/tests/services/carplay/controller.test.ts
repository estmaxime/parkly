import { waitFor } from '@testing-library/react-native';
import * as Location from 'expo-location';

import { CarPlayController } from '@/services/carplay/controller';
import {
  getInitialState,
  isCarPlayAvailable,
  setNearbyParking,
  setStatus,
} from '@/services/carplay/native-bridge';
import { searchParkingSpots } from '@/services/parking';
import type { ExploreParkingItem } from '@/services/parking/types';

jest.mock('expo-location', () => ({
  __esModule: true,
  Accuracy: { Balanced: 3 },
  getCurrentPositionAsync: jest.fn(),
  getForegroundPermissionsAsync: jest.fn(),
  requestForegroundPermissionsAsync: jest.fn(),
}));

jest.mock('@/services/parking', () => ({
  searchParkingSpots: jest.fn(),
}));

jest.mock('@/services/carplay/native-bridge', () => ({
  addListener: jest.fn(() => ({ remove: jest.fn() })),
  getInitialState: jest.fn(),
  isCarPlayAvailable: jest.fn(),
  setNearbyParking: jest.fn(),
  setStatus: jest.fn(),
  setSupportPhone: jest.fn(),
  setUserLocation: jest.fn(),
}));

const mockGetCurrentPositionAsync = Location.getCurrentPositionAsync as jest.MockedFunction<
  typeof Location.getCurrentPositionAsync
>;
const mockGetForegroundPermissionsAsync =
  Location.getForegroundPermissionsAsync as jest.MockedFunction<
    typeof Location.getForegroundPermissionsAsync
  >;
const mockRequestForegroundPermissionsAsync =
  Location.requestForegroundPermissionsAsync as jest.MockedFunction<
    typeof Location.requestForegroundPermissionsAsync
  >;
const mockGetInitialState = getInitialState as jest.MockedFunction<typeof getInitialState>;
const mockIsCarPlayAvailable = isCarPlayAvailable as jest.MockedFunction<typeof isCarPlayAvailable>;
const mockSearchParkingSpots = searchParkingSpots as jest.MockedFunction<typeof searchParkingSpots>;
const mockSetNearbyParking = setNearbyParking as jest.MockedFunction<typeof setNearbyParking>;
const mockSetStatus = setStatus as jest.MockedFunction<typeof setStatus>;

const grantedPermission = {
  status: 'granted',
  granted: true,
  canAskAgain: true,
  expires: 'never',
} as const;

const deniedPermission = {
  status: 'denied',
  granted: false,
  canAskAgain: false,
  expires: 'never',
} as const;

const undeterminedPermission = {
  status: 'undetermined',
  granted: false,
  canAskAgain: true,
  expires: 'never',
} as const;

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

function makeAuthGate() {
  return {
    read: jest.fn(() => ({ isHydrated: true, hasToken: true })),
    subscribe: jest.fn(() => jest.fn()),
  };
}

describe('CarPlayController', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockIsCarPlayAvailable.mockReturnValue(true);
    mockGetInitialState.mockResolvedValue({ isConnected: true });
    mockGetCurrentPositionAsync.mockResolvedValue({
      coords: {
        latitude: 37.7749,
        longitude: -122.4194,
        accuracy: 12,
      },
    } as Awaited<ReturnType<typeof Location.getCurrentPositionAsync>>);
  });

  it('requests foreground location when permission is undetermined before refreshing parking', async () => {
    mockGetForegroundPermissionsAsync.mockResolvedValueOnce(undeterminedPermission as never);
    mockRequestForegroundPermissionsAsync.mockResolvedValueOnce(grantedPermission as never);
    mockSearchParkingSpots.mockResolvedValueOnce([makeSpot()]);

    const controller = new CarPlayController({ appScheme: 'parkly' }, makeAuthGate());
    controller.start();

    await waitFor(() => {
      expect(mockSetNearbyParking).toHaveBeenCalledWith([
        expect.objectContaining({ id: 'spot-1' }),
      ]);
    });

    expect(mockRequestForegroundPermissionsAsync).toHaveBeenCalledTimes(1);
    expect(mockSearchParkingSpots).toHaveBeenCalledWith({
      latitude: 37.7749,
      longitude: -122.4194,
    });
    expect(mockSetStatus).not.toHaveBeenCalledWith('noPermission');
    expect(mockSetStatus).toHaveBeenLastCalledWith('ready');
  });

  it('does not request phone location while CarPlay is disconnected', async () => {
    mockGetInitialState.mockResolvedValueOnce({ isConnected: false });

    const authGate = {
      read: jest.fn(() => ({ isHydrated: true, hasToken: true })),
      subscribe: jest.fn(
        (listener: (snapshot: { isHydrated: boolean; hasToken: boolean }) => void) => {
          listener({ isHydrated: true, hasToken: true });
          return jest.fn();
        },
      ),
    };

    const controller = new CarPlayController({ appScheme: 'parkly' }, authGate);
    controller.start();

    await waitFor(() => {
      expect(mockGetInitialState).toHaveBeenCalled();
    });

    expect(mockGetForegroundPermissionsAsync).not.toHaveBeenCalled();
    expect(mockRequestForegroundPermissionsAsync).not.toHaveBeenCalled();
    expect(mockGetCurrentPositionAsync).not.toHaveBeenCalled();
    expect(mockSearchParkingSpots).not.toHaveBeenCalled();
  });

  it('keeps CarPlay in no-permission state when foreground location is denied', async () => {
    mockGetForegroundPermissionsAsync.mockResolvedValueOnce(deniedPermission as never);

    const controller = new CarPlayController({ appScheme: 'parkly' }, makeAuthGate());
    controller.start();

    await waitFor(() => {
      expect(mockSetStatus).toHaveBeenCalledWith('noPermission');
    });

    expect(mockRequestForegroundPermissionsAsync).not.toHaveBeenCalled();
    expect(mockSearchParkingSpots).not.toHaveBeenCalled();
    expect(mockSetNearbyParking).toHaveBeenCalledWith([]);
  });
});
