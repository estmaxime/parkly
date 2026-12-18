import { act, renderHook, waitFor } from '@testing-library/react-native';
import * as Location from 'expo-location';

import {
  _resetLocationPermissionPrompt,
  type LocationData,
  useLocation,
} from '@/hooks/use-location';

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

function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason?: unknown) => void;
  const promise = new Promise<T>((innerResolve, innerReject) => {
    resolve = innerResolve;
    reject = innerReject;
  });

  return { promise, reject, resolve };
}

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

  it('reports a location read error when granted permission has no location', async () => {
    mockGetForegroundPermissionsAsync.mockResolvedValueOnce(grantedPermission as never);
    mockGetCurrentPositionAsync.mockRejectedValueOnce(new Error('GPS failed'));

    const { result } = renderHook(() => useLocation());

    await waitFor(() => {
      expect(result.current.hasCheckedPermission).toBe(true);
      expect(result.current.error).toBe('Failed to get location');
      expect(result.current.permissionStatus).toBe('granted');
      expect(result.current.location).toBeNull();
    });
  });

  it('reports a permission sync error when initial permission lookup fails', async () => {
    mockGetForegroundPermissionsAsync.mockRejectedValueOnce(new Error('permissions failed'));

    const { result } = renderHook(() => useLocation());

    await waitFor(() => {
      expect(result.current.hasCheckedPermission).toBe(true);
      expect(result.current.error).toBe('Failed to get location');
      expect(result.current.permissionStatus).toBe('denied');
    });
  });

  it('ignores initial permission and location results after unmount', async () => {
    const pendingPermission = deferred<typeof grantedPermission>();
    mockGetForegroundPermissionsAsync.mockReturnValueOnce(pendingPermission.promise as never);

    const first = renderHook(() => useLocation());
    first.unmount();

    await act(async () => {
      pendingPermission.resolve(grantedPermission);
      await pendingPermission.promise;
    });

    const pendingLocation = deferred<typeof mockLocation>();
    mockGetForegroundPermissionsAsync.mockResolvedValueOnce(grantedPermission as never);
    mockGetCurrentPositionAsync.mockReturnValueOnce(pendingLocation.promise as never);

    const second = renderHook(() => useLocation());

    await waitFor(() => {
      expect(mockGetCurrentPositionAsync).toHaveBeenCalledTimes(1);
    });

    second.unmount();

    await act(async () => {
      pendingLocation.resolve(mockLocation);
      await pendingLocation.promise;
    });

    const rejectedPermission = deferred<typeof grantedPermission>();
    mockGetForegroundPermissionsAsync.mockReturnValueOnce(rejectedPermission.promise as never);

    const third = renderHook(() => useLocation());
    third.unmount();

    await act(async () => {
      rejectedPermission.reject(new Error('late permission failure'));
      await rejectedPermission.promise.catch(() => undefined);
    });

    const rejectedLocation = deferred<typeof mockLocation>();
    mockGetForegroundPermissionsAsync.mockResolvedValueOnce(grantedPermission as never);
    mockGetCurrentPositionAsync.mockReturnValueOnce(rejectedLocation.promise as never);

    const fourth = renderHook(() => useLocation());

    await waitFor(() => {
      expect(mockGetCurrentPositionAsync).toHaveBeenCalledTimes(2);
    });

    fourth.unmount();

    await act(async () => {
      rejectedLocation.reject(new Error('late location failure'));
      await rejectedLocation.promise.catch(() => undefined);
    });
  });

  it('loads the current location from a manual request when permission is already granted', async () => {
    mockGetForegroundPermissionsAsync
      .mockResolvedValueOnce(deniedPermission as never)
      .mockResolvedValueOnce(grantedPermission as never);
    mockGetCurrentPositionAsync.mockResolvedValueOnce(mockLocation);

    const { result } = renderHook(() => useLocation());

    await waitFor(() => {
      expect(result.current.permissionStatus).toBe('denied');
    });

    await act(async () => {
      await result.current.requestPermission();
    });

    expect(result.current).toMatchObject({
      error: null,
      isLoading: false,
      location: {
        accuracy: 12,
        latitude: 48.1486,
        longitude: 17.1077,
      },
      permissionStatus: 'granted',
    });
  });

  it('reports manual granted-permission location failures', async () => {
    mockGetForegroundPermissionsAsync
      .mockResolvedValueOnce(deniedPermission as never)
      .mockResolvedValueOnce(grantedPermission as never);
    mockGetCurrentPositionAsync.mockRejectedValueOnce(new Error('GPS failed'));

    const { result } = renderHook(() => useLocation());

    await waitFor(() => {
      expect(result.current.permissionStatus).toBe('denied');
    });

    await act(async () => {
      await result.current.requestPermission();
    });

    expect(result.current.error).toBe('Failed to get location');
    expect(result.current.location).toBeNull();
  });

  it('ignores concurrent manual permission requests', async () => {
    mockGetForegroundPermissionsAsync.mockResolvedValueOnce(deniedPermission as never);

    const { result } = renderHook(() => useLocation());

    await waitFor(() => {
      expect(result.current.permissionStatus).toBe('denied');
    });

    const pendingPermission = deferred<typeof undeterminedPermission>();
    mockGetForegroundPermissionsAsync.mockReturnValueOnce(pendingPermission.promise as never);
    mockRequestForegroundPermissionsAsync.mockResolvedValueOnce(deniedPermission as never);

    let firstRequest!: Promise<LocationData | null>;
    let secondRequest!: Promise<LocationData | null>;

    act(() => {
      firstRequest = result.current.requestPermission();
      secondRequest = result.current.requestPermission();
    });

    await act(async () => {
      await secondRequest;
      pendingPermission.resolve(undeterminedPermission);
      await firstRequest;
    });

    expect(mockRequestForegroundPermissionsAsync).toHaveBeenCalledTimes(1);
  });

  it('reports manual permission request failures', async () => {
    mockGetForegroundPermissionsAsync
      .mockResolvedValueOnce(deniedPermission as never)
      .mockRejectedValueOnce(new Error('request failed'));

    const { result } = renderHook(() => useLocation());

    await waitFor(() => {
      expect(result.current.permissionStatus).toBe('denied');
    });

    await act(async () => {
      await result.current.requestPermission();
    });

    expect(result.current).toMatchObject({
      error: 'Failed to request location permission',
      isLoading: false,
      permissionStatus: 'denied',
    });
  });

  it('ignores manual permission results after unmount', async () => {
    mockGetForegroundPermissionsAsync.mockResolvedValueOnce(deniedPermission as never);

    const { result, unmount } = renderHook(() => useLocation());

    await waitFor(() => {
      expect(result.current.permissionStatus).toBe('denied');
    });

    const pendingPermission = deferred<typeof grantedPermission>();
    mockGetForegroundPermissionsAsync.mockReturnValueOnce(pendingPermission.promise as never);

    let request!: Promise<LocationData | null>;
    act(() => {
      request = result.current.requestPermission();
    });
    unmount();

    await act(async () => {
      pendingPermission.resolve(grantedPermission);
      await request;
    });

    mockGetForegroundPermissionsAsync.mockResolvedValueOnce(deniedPermission as never);

    const next = renderHook(() => useLocation());

    await waitFor(() => {
      expect(next.result.current.permissionStatus).toBe('denied');
    });

    const rejectedPermission = deferred<typeof grantedPermission>();
    mockGetForegroundPermissionsAsync.mockReturnValueOnce(rejectedPermission.promise as never);

    let rejectedRequest!: Promise<LocationData | null>;
    act(() => {
      rejectedRequest = next.result.current.requestPermission();
    });
    next.unmount();

    await act(async () => {
      rejectedPermission.reject(new Error('late manual failure'));
      await rejectedRequest;
    });
  });

  it('ignores manual granted location results after unmount', async () => {
    mockGetForegroundPermissionsAsync
      .mockResolvedValueOnce(deniedPermission as never)
      .mockResolvedValueOnce(grantedPermission as never);
    const pendingLocation = deferred<typeof mockLocation>();
    mockGetCurrentPositionAsync.mockReturnValueOnce(pendingLocation.promise as never);

    const { result, unmount } = renderHook(() => useLocation());

    await waitFor(() => {
      expect(result.current.permissionStatus).toBe('denied');
    });

    let request!: Promise<LocationData | null>;
    act(() => {
      request = result.current.requestPermission();
    });

    await waitFor(() => {
      expect(mockGetCurrentPositionAsync).toHaveBeenCalledTimes(1);
    });

    unmount();

    await act(async () => {
      pendingLocation.resolve(mockLocation);
      await request;
    });

    mockGetForegroundPermissionsAsync
      .mockResolvedValueOnce(deniedPermission as never)
      .mockResolvedValueOnce(grantedPermission as never);
    const rejectedLocation = deferred<typeof mockLocation>();
    mockGetCurrentPositionAsync.mockReturnValueOnce(rejectedLocation.promise as never);

    const next = renderHook(() => useLocation());

    await waitFor(() => {
      expect(next.result.current.permissionStatus).toBe('denied');
    });

    let rejectedRequest!: Promise<LocationData | null>;
    act(() => {
      rejectedRequest = next.result.current.requestPermission();
    });

    await waitFor(() => {
      expect(mockGetCurrentPositionAsync).toHaveBeenCalledTimes(2);
    });

    next.unmount();

    await act(async () => {
      rejectedLocation.reject(new Error('late granted location failure'));
      await rejectedRequest;
    });
  });

  it('ignores prompt results after unmount', async () => {
    mockGetForegroundPermissionsAsync
      .mockResolvedValueOnce(undeterminedPermission as never)
      .mockResolvedValueOnce(undeterminedPermission as never);
    const pendingPrompt = deferred<typeof grantedPermission>();
    mockRequestForegroundPermissionsAsync.mockReturnValueOnce(pendingPrompt.promise as never);

    const { result, unmount } = renderHook(() => useLocation());

    await waitFor(() => {
      expect(result.current.permissionStatus).toBe('undetermined');
    });

    let request!: Promise<LocationData | null>;
    act(() => {
      request = result.current.requestPermission();
    });

    await waitFor(() => {
      expect(mockRequestForegroundPermissionsAsync).toHaveBeenCalledTimes(1);
    });

    unmount();

    await act(async () => {
      pendingPrompt.resolve(grantedPermission);
      await request;
    });
  });

  it('reports location errors after the user grants a manual prompt', async () => {
    mockGetForegroundPermissionsAsync
      .mockResolvedValueOnce(undeterminedPermission as never)
      .mockResolvedValueOnce(undeterminedPermission as never);
    mockRequestForegroundPermissionsAsync.mockResolvedValueOnce(grantedPermission as never);
    mockGetCurrentPositionAsync.mockRejectedValueOnce(new Error('GPS failed'));

    const { result } = renderHook(() => useLocation());

    await waitFor(() => {
      expect(result.current.permissionStatus).toBe('undetermined');
    });

    await act(async () => {
      await result.current.requestPermission();
    });

    expect(result.current).toMatchObject({
      error: 'Failed to get location',
      isLoading: false,
      location: null,
      permissionStatus: 'granted',
    });
  });

  it('ignores location results after an accepted prompt when unmounted', async () => {
    mockGetForegroundPermissionsAsync
      .mockResolvedValueOnce(undeterminedPermission as never)
      .mockResolvedValueOnce(undeterminedPermission as never);
    mockRequestForegroundPermissionsAsync.mockResolvedValueOnce(grantedPermission as never);
    const pendingLocation = deferred<typeof mockLocation>();
    mockGetCurrentPositionAsync.mockReturnValueOnce(pendingLocation.promise as never);

    const { result, unmount } = renderHook(() => useLocation());

    await waitFor(() => {
      expect(result.current.permissionStatus).toBe('undetermined');
    });

    let request!: Promise<LocationData | null>;
    act(() => {
      request = result.current.requestPermission();
    });

    await waitFor(() => {
      expect(mockGetCurrentPositionAsync).toHaveBeenCalledTimes(1);
    });

    unmount();

    await act(async () => {
      pendingLocation.resolve(mockLocation);
      await request;
    });

    mockGetForegroundPermissionsAsync
      .mockResolvedValueOnce(undeterminedPermission as never)
      .mockResolvedValueOnce(undeterminedPermission as never);
    mockRequestForegroundPermissionsAsync.mockResolvedValueOnce(grantedPermission as never);
    const rejectedLocation = deferred<typeof mockLocation>();
    mockGetCurrentPositionAsync.mockReturnValueOnce(rejectedLocation.promise as never);

    const next = renderHook(() => useLocation());

    await waitFor(() => {
      expect(next.result.current.permissionStatus).toBe('undetermined');
    });

    let rejectedRequest!: Promise<LocationData | null>;
    act(() => {
      rejectedRequest = next.result.current.requestPermission();
    });

    await waitFor(() => {
      expect(mockGetCurrentPositionAsync).toHaveBeenCalledTimes(2);
    });

    next.unmount();

    await act(async () => {
      rejectedLocation.reject(new Error('late accepted prompt location failure'));
      await rejectedRequest;
    });
  });

  it('auto-requests location only once per reset cycle', async () => {
    mockGetForegroundPermissionsAsync
      .mockResolvedValueOnce(undeterminedPermission as never)
      .mockResolvedValueOnce(undeterminedPermission as never)
      .mockResolvedValueOnce(undeterminedPermission as never);
    mockRequestForegroundPermissionsAsync.mockResolvedValueOnce(deniedPermission as never);

    const first = renderHook(() => useLocation({ autoRequestPermission: true }));

    await waitFor(() => {
      expect(first.result.current.permissionStatus).toBe('denied');
    });

    const second = renderHook(() => useLocation({ autoRequestPermission: true }));

    await waitFor(() => {
      expect(second.result.current.hasCheckedPermission).toBe(true);
    });

    expect(mockRequestForegroundPermissionsAsync).toHaveBeenCalledTimes(1);
  });
});
