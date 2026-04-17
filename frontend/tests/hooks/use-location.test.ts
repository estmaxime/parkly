import { act, renderHook, waitFor } from '@testing-library/react-native';
import * as Location from 'expo-location';

import { _resetLocationPermissionPrompt, useLocation } from '@/hooks/use-location';

jest.mock('expo-location', () => ({
  __esModule: true,
  Accuracy: { High: 4 },
  getCurrentPositionAsync: jest.fn(),
  getForegroundPermissionsAsync: jest.fn(),
  requestForegroundPermissionsAsync: jest.fn(),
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

const mockLocation = {
  coords: {
    latitude: 48.1486,
    longitude: 17.1077,
    accuracy: 12,
  },
} as Awaited<ReturnType<typeof Location.getCurrentPositionAsync>>;

describe('useLocation', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    _resetLocationPermissionPrompt();
  });

  it('loads the current location when foreground access is already granted', async () => {
    mockGetForegroundPermissionsAsync.mockResolvedValueOnce(grantedPermission as never);
    mockGetCurrentPositionAsync.mockResolvedValueOnce(mockLocation);

    const { result } = renderHook(() => useLocation());

    await waitFor(() => {
      expect(result.current.hasCheckedPermission).toBe(true);
      expect(result.current.permissionStatus).toBe('granted');
      expect(result.current.location).toEqual({
        latitude: 48.1486,
        longitude: 17.1077,
        accuracy: 12,
      });
    });

    expect(mockRequestForegroundPermissionsAsync).not.toHaveBeenCalled();
  });

  it('auto-requests foreground access and stores the location when the user grants it', async () => {
    mockGetForegroundPermissionsAsync
      .mockResolvedValueOnce(undeterminedPermission as never)
      .mockResolvedValueOnce(undeterminedPermission as never);
    mockRequestForegroundPermissionsAsync.mockResolvedValueOnce(grantedPermission as never);
    mockGetCurrentPositionAsync.mockResolvedValueOnce(mockLocation);

    const { result } = renderHook(() => useLocation({ autoRequestPermission: true }));

    await waitFor(() => {
      expect(mockRequestForegroundPermissionsAsync).toHaveBeenCalledTimes(1);
      expect(result.current.permissionStatus).toBe('granted');
      expect(result.current.location).toEqual({
        latitude: 48.1486,
        longitude: 17.1077,
        accuracy: 12,
      });
      expect(result.current.isLoading).toBe(false);
    });
  });

  it('keeps location empty when the user denies the foreground permission prompt', async () => {
    mockGetForegroundPermissionsAsync
      .mockResolvedValueOnce(undeterminedPermission as never)
      .mockResolvedValueOnce(undeterminedPermission as never);
    mockRequestForegroundPermissionsAsync.mockResolvedValueOnce(deniedPermission as never);

    const { result } = renderHook(() => useLocation({ autoRequestPermission: true }));

    await waitFor(() => {
      expect(mockRequestForegroundPermissionsAsync).toHaveBeenCalledTimes(1);
      expect(result.current.permissionStatus).toBe('denied');
      expect(result.current.location).toBeNull();
      expect(result.current.isLoading).toBe(false);
    });

    expect(mockGetCurrentPositionAsync).not.toHaveBeenCalled();
  });

  it('does not re-prompt when permission is already denied', async () => {
    mockGetForegroundPermissionsAsync.mockResolvedValue(deniedPermission as never);

    const { result } = renderHook(() => useLocation());

    await waitFor(() => {
      expect(result.current.hasCheckedPermission).toBe(true);
      expect(result.current.permissionStatus).toBe('denied');
    });

    await act(async () => {
      await result.current.requestPermission();
    });

    expect(mockRequestForegroundPermissionsAsync).not.toHaveBeenCalled();
    expect(mockGetCurrentPositionAsync).not.toHaveBeenCalled();
  });
});
