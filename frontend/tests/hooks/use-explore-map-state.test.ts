import { act, renderHook, waitFor } from '@testing-library/react-native';

import type { ExploreMapViewHandle } from '@/components/explore/explore-map-view';
import {
  getExploreRegionSearchRadiusMeters,
  shouldRefetchExploreRegion,
  useExploreMapState,
} from '@/hooks/use-explore-map-state';
import type { ExploreParkingItem, ParkingListingVehicleSize } from '@/services/parking';
import type { MapRegion } from '@/types/map';

const mockSearchParkingSpots = jest.fn();

jest.mock('@/services/parking', () => ({
  searchParkingSpots: (...args: unknown[]) => mockSearchParkingSpots(...args),
}));

const initialRegion: MapRegion = {
  latitude: 48.1486,
  latitudeDelta: 0.02,
  longitude: 17.1077,
  longitudeDelta: 0.02,
};

function makeSpot(index: number, overrides: Partial<ExploreParkingItem> = {}): ExploreParkingItem {
  return {
    addressShort: `${index} Main St`,
    coverPhotoId: null,
    distanceMeters: index * 10,
    id: `spot-${index}`,
    latitude: 48.1486 + index * 0.0001,
    longitude: 17.1077 + index * 0.0001,
    priceFrom: 4 + index,
    pricingMode: 'per_hour',
    ratingAvg: 4.5,
    ratingCount: 10,
    title: `Spot ${index}`,
    ...overrides,
  };
}

function page(count: number, start = 0): ExploreParkingItem[] {
  return Array.from({ length: count }, (_, index) => makeSpot(start + index));
}

function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason?: unknown) => void;
  const promise = new Promise<T>((innerResolve, innerReject) => {
    resolve = innerResolve;
    reject = innerReject;
  });

  return { promise, reject, resolve };
}

type RafCallback = FrameRequestCallback;

const originalRequestAnimationFrame = global.requestAnimationFrame;
const originalCancelAnimationFrame = global.cancelAnimationFrame;

let rafCallbacks: { callback: RafCallback; id: number }[] = [];
let nextRafId = 1;

function installManualRaf() {
  rafCallbacks = [];
  nextRafId = 1;
  global.requestAnimationFrame = jest.fn((callback: RafCallback) => {
    const id = nextRafId;
    nextRafId += 1;
    rafCallbacks.push({ callback, id });
    return id;
  });
  global.cancelAnimationFrame = jest.fn((id: number) => {
    rafCallbacks = rafCallbacks.filter((entry) => entry.id !== id);
  });
}

async function flushRaf() {
  const callbacks = [...rafCallbacks];
  rafCallbacks = [];

  await act(async () => {
    callbacks.forEach(({ callback }) => callback(0));
    await Promise.resolve();
  });
}

async function flushDelayedProjection() {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 400));
  });
  await flushRaf();
}

function makeLayoutEvent(width: number, height: number) {
  return {
    nativeEvent: {
      layout: {
        height,
        width,
      },
    },
  } as never;
}

function makeMapHandle(
  pointForCoordinate: ExploreMapViewHandle['pointForCoordinate'] = jest.fn(async () => ({
    x: 10,
    y: 20,
  })),
): ExploreMapViewHandle {
  return {
    animateToRegion: jest.fn(),
    pointForCoordinate,
  };
}

describe('useExploreMapState map fetch helpers', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    installManualRaf();
  });

  afterEach(() => {
    rafCallbacks = [];
    global.requestAnimationFrame = originalRequestAnimationFrame;
    global.cancelAnimationFrame = originalCancelAnimationFrame;
  });

  it('uses default options when invoked without arguments', async () => {
    mockSearchParkingSpots.mockResolvedValueOnce([]);

    const { result } = renderHook(() => useExploreMapState());

    await waitFor(() => {
      expect(result.current.isLoadingSpots).toBe(false);
    });

    expect(mockSearchParkingSpots).toHaveBeenCalledWith(
      expect.objectContaining({
        limit: 50,
        offset: 0,
        sortBy: 'distance',
        vehicleTypes: [],
      }),
    );
  });

  it('expands search radius to cover a zoomed-out viewport', () => {
    const radius = getExploreRegionSearchRadiusMeters(
      {
        latitude: 37.7749,
        longitude: -122.4194,
        latitudeDelta: 0.14,
        longitudeDelta: 0.14,
      },
      1200,
    );

    expect(radius).toBeGreaterThan(9000);
    expect(
      getExploreRegionSearchRadiusMeters(
        {
          latitude: 37.7749,
          longitude: -122.4194,
          latitudeDelta: 0.0001,
          longitudeDelta: 0.0001,
        },
        1200,
      ),
    ).toBe(1200);
  });

  it('refetches when zoom changes even if the map center does not move', () => {
    const lastRegion = {
      latitude: 37.7749,
      longitude: -122.4194,
      latitudeDelta: 0.012,
      longitudeDelta: 0.012,
    };
    const nextRegion = {
      ...lastRegion,
      latitudeDelta: 0.06,
      longitudeDelta: 0.06,
    };

    expect(shouldRefetchExploreRegion(lastRegion, nextRegion, 1200)).toBe(true);
    expect(
      shouldRefetchExploreRegion(
        lastRegion,
        {
          ...lastRegion,
          latitude: 37.8249,
        },
        1200,
      ),
    ).toBe(true);
    expect(shouldRefetchExploreRegion(lastRegion, { ...lastRegion }, 1200)).toBe(false);
  });

  it('loads initial spots, projects with layout, selects, and appends unique spots', async () => {
    const firstPage = page(50);
    const vehicleTypes: ParkingListingVehicleSize[] = ['compact'];
    mockSearchParkingSpots
      .mockResolvedValueOnce(firstPage)
      .mockResolvedValueOnce([firstPage[0], makeSpot(50)]);

    const { result } = renderHook(() =>
      useExploreMapState(null, {
        hasResolvedInitialLocation: false,
        initialRegion,
        searchRadiusMeters: 1200,
        vehicleTypes,
      }),
    );

    act(() => {
      result.current.loadMoreParkingSpots();
      result.current.handleRegionChangeComplete(initialRegion);
    });

    await waitFor(() => {
      expect(result.current.isLoadingSpots).toBe(false);
      expect(result.current.parkingSpots).toHaveLength(50);
      expect(result.current.hasMoreParkingSpots).toBe(true);
    });

    expect(mockSearchParkingSpots).toHaveBeenCalledWith(
      expect.objectContaining({
        latitude: initialRegion.latitude,
        limit: 50,
        offset: 0,
        sortBy: 'distance',
        vehicleTypes: ['compact'],
      }),
    );

    act(() => {
      result.current.handleMapLayout(makeLayoutEvent(200, 100));
    });
    await flushRaf();
    act(() => {
      result.current.scheduleProjectedPointsUpdate();
    });
    await flushRaf();

    await waitFor(() => {
      expect(result.current.markerPoints['spot-0']).toEqual({ x: 100, y: 50 });
    });

    act(() => {
      result.current.setSelectedParkingId('spot-1');
    });

    expect(result.current.selectedParking?.id).toBe('spot-1');

    act(() => {
      result.current.loadMoreParkingSpots();
      result.current.loadMoreParkingSpots();
    });

    await waitFor(() => {
      expect(result.current.isLoadingMoreSpots).toBe(false);
      expect(result.current.parkingSpots).toHaveLength(51);
      expect(result.current.hasMoreParkingSpots).toBe(false);
    });

    expect(mockSearchParkingSpots).toHaveBeenLastCalledWith(
      expect.objectContaining({
        offset: 50,
      }),
    );
    expect(result.current.selectedParking?.id).toBe('spot-1');

    act(() => {
      result.current.loadMoreParkingSpots();
    });

    expect(mockSearchParkingSpots).toHaveBeenCalledTimes(2);

    mockSearchParkingSpots.mockResolvedValueOnce([makeSpot(1), makeSpot(77)]);

    act(() => {
      result.current.retryLoadParkingSpots();
    });

    await waitFor(() => {
      expect(result.current.parkingSpots.map((spot) => spot.id)).toEqual(['spot-1', 'spot-77']);
      expect(result.current.selectedParkingId).toBe('spot-1');
    });

    mockSearchParkingSpots.mockResolvedValueOnce([makeSpot(99)]);

    act(() => {
      result.current.focusRegion(
        {
          ...initialRegion,
          longitude: initialRegion.longitude + 0.01,
        },
        false,
      );
    });

    await waitFor(() => {
      expect(result.current.parkingSpots.map((spot) => spot.id)).toEqual(['spot-99']);
      expect(result.current.selectedParkingId).toBeNull();
    });
  });

  it('loads initial spots after location resolution when no user coordinate exists', async () => {
    mockSearchParkingSpots.mockResolvedValue(page(1));

    const { result } = renderHook(() => useExploreMapState(null, { initialRegion }));

    await waitFor(() => {
      expect(result.current.parkingSpots).toHaveLength(1);
      expect(result.current.isLoadingSpots).toBe(false);
    });
  });

  it('retries after a failed initial load and ignores stale requests', async () => {
    const slow = deferred<ExploreParkingItem[]>();
    mockSearchParkingSpots
      .mockRejectedValueOnce(new Error('Search failed'))
      .mockReturnValueOnce(slow.promise)
      .mockResolvedValueOnce([makeSpot(2)]);

    const { result } = renderHook(() =>
      useExploreMapState(null, {
        hasResolvedInitialLocation: false,
        initialRegion,
      }),
    );

    act(() => {
      result.current.handleRegionChangeComplete(initialRegion);
    });

    await waitFor(() => {
      expect(result.current.errorMessage).toBe('Search failed');
      expect(result.current.isLoadingSpots).toBe(false);
    });

    act(() => {
      result.current.retryLoadParkingSpots();
    });

    const nextRegion = {
      ...initialRegion,
      latitude: initialRegion.latitude + 0.01,
    };

    act(() => {
      result.current.focusRegion(nextRegion, false);
    });

    await act(async () => {
      slow.resolve([makeSpot(1)]);
      await slow.promise;
    });

    await waitFor(() => {
      expect(result.current.parkingSpots.map((spot) => spot.id)).toEqual(['spot-2']);
      expect(result.current.errorMessage).toBeNull();
    });

    const staleFailure = deferred<ExploreParkingItem[]>();
    mockSearchParkingSpots
      .mockReturnValueOnce(staleFailure.promise)
      .mockResolvedValueOnce([makeSpot(4)]);

    act(() => {
      result.current.retryLoadParkingSpots();
      result.current.focusRegion(
        {
          ...initialRegion,
          latitude: initialRegion.latitude + 0.02,
        },
        false,
      );
    });

    await act(async () => {
      staleFailure.reject(new Error('stale failure'));
      await staleFailure.promise.catch(() => undefined);
    });

    await waitFor(() => {
      expect(result.current.parkingSpots.map((spot) => spot.id)).toEqual(['spot-4']);
      expect(result.current.errorMessage).toBeNull();
    });
  });

  it('handles user recentering and auto-centering once coordinates arrive', async () => {
    mockSearchParkingSpots.mockResolvedValue([]);
    const mapHandle = makeMapHandle();

    const { rerender, result } = renderHook(
      ({ coordinate }: { coordinate: { latitude: number; longitude: number } | null }) =>
        useExploreMapState(coordinate, {
          hasResolvedInitialLocation: false,
          initialRegion,
          mapRegionDelta: 0.03,
        }),
      {
        initialProps: {
          coordinate: null,
        } as { coordinate: { latitude: number; longitude: number } | null },
      },
    );

    result.current.mapRef.current = mapHandle;

    act(() => {
      result.current.recenterMap();
    });

    expect(mapHandle.animateToRegion).not.toHaveBeenCalled();

    await act(async () => {
      rerender({
        coordinate: {
          latitude: 48.2,
          longitude: 17.2,
        },
      });
      await Promise.resolve();
    });

    await waitFor(() => {
      expect(mapHandle.animateToRegion).toHaveBeenCalledWith(
        expect.objectContaining({
          latitude: 48.2,
          latitudeDelta: 0.03,
          longitude: 17.2,
          longitudeDelta: 0.03,
        }),
        350,
      );
    });

    await flushDelayedProjection();
    expect(mapHandle.pointForCoordinate).toHaveBeenCalledWith({
      latitude: 48.2,
      longitude: 17.2,
    });

    await act(async () => {
      result.current.recenterMap();
      await Promise.resolve();
    });

    expect(mapHandle.animateToRegion).toHaveBeenCalledTimes(2);
  });

  it('loads on region changes, skips tiny changes, and refetches large moves', async () => {
    mockSearchParkingSpots.mockResolvedValue([]);
    const { result } = renderHook(() =>
      useExploreMapState(null, {
        hasResolvedInitialLocation: false,
        initialRegion,
        searchRadiusMeters: 1200,
      }),
    );

    act(() => {
      result.current.handleRegionChange(initialRegion);
      result.current.handleRegionChangeComplete(initialRegion);
    });

    await waitFor(() => {
      expect(mockSearchParkingSpots).toHaveBeenCalledTimes(1);
    });

    act(() => {
      result.current.handleRegionChangeComplete({ ...initialRegion });
    });

    await Promise.resolve();
    expect(mockSearchParkingSpots).toHaveBeenCalledTimes(1);

    act(() => {
      result.current.handleRegionChangeComplete({
        ...initialRegion,
        latitude: initialRegion.latitude + 0.05,
      });
    });

    await waitFor(() => {
      expect(mockSearchParkingSpots).toHaveBeenCalledTimes(2);
    });
  });

  it('projects points through the map ref and tolerates projection failures', async () => {
    const pointForCoordinate = jest
      .fn()
      .mockRejectedValueOnce(new Error('marker projection failed'))
      .mockResolvedValueOnce({ x: 12, y: 34 })
      .mockResolvedValueOnce({ x: 56, y: 78 });
    mockSearchParkingSpots.mockResolvedValue([makeSpot(1), makeSpot(2)]);
    const mapHandle = makeMapHandle(pointForCoordinate);

    const { result } = renderHook(() =>
      useExploreMapState(
        {
          latitude: 48.1,
          longitude: 17.1,
        },
        {
          autoCenterEnabled: false,
          initialRegion,
        },
      ),
    );

    result.current.mapRef.current = mapHandle;

    act(() => {
      result.current.focusRegion(initialRegion, false);
    });

    await waitFor(() => {
      expect(result.current.parkingSpots).toHaveLength(2);
    });

    act(() => {
      result.current.scheduleProjectedPointsUpdate();
    });
    await flushRaf();

    await waitFor(() => {
      expect(result.current.markerPoints).toEqual({
        'spot-2': { x: 12, y: 34 },
      });
      expect(result.current.userPoint).toEqual({ x: 56, y: 78 });
    });

    pointForCoordinate.mockRejectedValueOnce(new Error('map not ready'));

    act(() => {
      result.current.scheduleProjectedPointsUpdate();
    });
    await flushRaf();
  });

  it('projects markers through the map ref without a user coordinate', async () => {
    const pointForCoordinate = jest.fn(async () => ({ x: 12, y: 34 }));
    mockSearchParkingSpots.mockResolvedValue([makeSpot(1)]);
    const mapHandle = makeMapHandle(pointForCoordinate);

    const { result } = renderHook(() =>
      useExploreMapState(null, {
        hasResolvedInitialLocation: false,
        initialRegion,
      }),
    );

    result.current.mapRef.current = mapHandle;

    act(() => {
      result.current.focusRegion(initialRegion, false);
    });

    await waitFor(() => {
      expect(result.current.parkingSpots).toHaveLength(1);
    });

    act(() => {
      result.current.scheduleProjectedPointsUpdate();
    });
    await flushRaf();

    await waitFor(() => {
      expect(result.current.markerPoints).toEqual({
        'spot-1': { x: 12, y: 34 },
      });
      expect(result.current.userPoint).toBeNull();
    });
  });

  it('projects the user coordinate through the fallback layout', async () => {
    mockSearchParkingSpots.mockResolvedValue([makeSpot(1)]);

    const { result } = renderHook(() =>
      useExploreMapState(
        {
          latitude: initialRegion.latitude,
          longitude: initialRegion.longitude,
        },
        {
          autoCenterEnabled: false,
          initialRegion,
        },
      ),
    );

    act(() => {
      result.current.handleMapLayout(makeLayoutEvent(200, 100));
      result.current.focusRegion(initialRegion, false);
    });

    await waitFor(() => {
      expect(result.current.parkingSpots).toHaveLength(1);
    });

    await flushRaf();

    expect(result.current.userPoint).toEqual({ x: 100, y: 50 });
  });

  it('clears projected points without a layout or map ref', async () => {
    mockSearchParkingSpots.mockResolvedValue([makeSpot(1)]);

    const { result } = renderHook(() =>
      useExploreMapState(null, {
        hasResolvedInitialLocation: false,
        initialRegion,
      }),
    );

    act(() => {
      result.current.focusRegion(initialRegion, false);
    });

    await waitFor(() => {
      expect(result.current.parkingSpots).toHaveLength(1);
    });

    act(() => {
      result.current.scheduleProjectedPointsUpdate();
    });
    await flushRaf();

    expect(result.current.markerPoints).toEqual({});
    expect(result.current.userPoint).toBeNull();
  });

  it('cancels a pending projected point frame on unmount', () => {
    mockSearchParkingSpots.mockResolvedValue([]);

    const { result, unmount } = renderHook(() =>
      useExploreMapState(null, {
        hasResolvedInitialLocation: false,
        initialRegion,
      }),
    );

    act(() => {
      result.current.scheduleProjectedPointsUpdate();
      result.current.scheduleProjectedPointsUpdate();
    });

    unmount();

    expect(global.cancelAnimationFrame).toHaveBeenCalledWith(1);
  });
});
