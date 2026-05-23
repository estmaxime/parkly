import { useCallback, useEffect, useRef, useState } from 'react';
import type { LayoutChangeEvent } from 'react-native';

import type { ExploreMapViewHandle } from '@/components/explore/explore-map-view';
import {
  DEFAULT_EXPLORE_REGION_DELTA,
  DEFAULT_SEARCH_RADIUS_METERS,
  INITIAL_REGION,
  REFETCH_DISTANCE_METERS,
} from '@/constants/explore';
import type { ExploreParkingItem, ParkingListingVehicleSize } from '@/services/parking';
import { searchParkingSpots } from '@/services/parking';
import type { MapPoint, MapRegion } from '@/types/map';
import { normalizeError } from '@/utils/error';
import { regionFromCoordinate, toCoordinate } from '@/utils/explore';
import type { Coordinate } from '@/utils/geo';
import { distanceMeters } from '@/utils/geo';

const EXPLORE_PAGE_LIMIT = 50;
const SEARCH_RADIUS_VIEWPORT_PADDING = 1.15;
const REFETCH_ZOOM_RATIO = 1.25;
const DEFAULT_VEHICLE_TYPES: ParkingListingVehicleSize[] = [];

type ScreenPoint = MapPoint;

type MapLayout = {
  height: number;
  width: number;
};

type ParkingSpotsPageMode = 'append' | 'replace';

interface UseExploreMapStateOptions {
  autoCenterEnabled?: boolean;
  hasResolvedInitialLocation?: boolean;
  initialRegion?: MapRegion;
  mapRegionDelta?: number;
  searchRadiusMeters?: number;
  vehicleTypes?: ParkingListingVehicleSize[];
}

export function useExploreMapState(
  userCoordinate: Coordinate | null = null,
  {
    autoCenterEnabled = true,
    hasResolvedInitialLocation = true,
    initialRegion = INITIAL_REGION,
    mapRegionDelta = DEFAULT_EXPLORE_REGION_DELTA,
    searchRadiusMeters = DEFAULT_SEARCH_RADIUS_METERS,
    vehicleTypes = DEFAULT_VEHICLE_TYPES,
  }: UseExploreMapStateOptions = {},
) {
  const mapRef = useRef<ExploreMapViewHandle | null>(null);
  const [parkingSpots, setParkingSpots] = useState<ExploreParkingItem[]>([]);
  const [currentRegion, setCurrentRegion] = useState<MapRegion>(initialRegion);
  const [selectedParkingId, setSelectedParkingId] = useState<string | null>(null);
  const [isLoadingSpots, setIsLoadingSpots] = useState(true);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [isLoadingMoreSpots, setIsLoadingMoreSpots] = useState(false);
  const [hasMoreParkingSpots, setHasMoreParkingSpots] = useState(false);
  const [markerPoints, setMarkerPoints] = useState<Record<string, ScreenPoint>>({});
  const [userPoint, setUserPoint] = useState<ScreenPoint | null>(null);
  const isLoadingMoreSpotsRef = useRef(false);
  const currentRegionRef = useRef<MapRegion>(initialRegion);
  const lastSuccessfulRegionRef = useRef<MapRegion | null>(null);
  const lastFetchRegionRef = useRef<MapRegion | null>(null);
  const activeRequestRef = useRef(0);
  const projectionFrameRef = useRef<number | null>(null);
  const projectionTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const mapLayoutRef = useRef<MapLayout | null>(null);
  const hasAutoCenteredRef = useRef(false);
  const hasLoadedInitialSpotsRef = useRef(false);
  const vehicleTypesKey = vehicleTypes.join(',');

  const selectedParking = parkingSpots.find((spot) => spot.id === selectedParkingId) ?? null;

  const updateProjectedPoints = useCallback(async () => {
    const mapLayout = mapLayoutRef.current;

    if (mapLayout) {
      const region = currentRegionRef.current;
      setMarkerPoints(
        Object.fromEntries(
          parkingSpots.map((spot) => [
            spot.id,
            pointFromCoordinate(toCoordinate(spot), region, mapLayout),
          ]),
        ),
      );
      setUserPoint(userCoordinate ? pointFromCoordinate(userCoordinate, region, mapLayout) : null);
      return;
    }

    if (!mapRef.current) {
      setMarkerPoints({});
      setUserPoint(null);
      return;
    }

    try {
      if (parkingSpots.length) {
        const projectedMarkers = (
          await Promise.all(
            parkingSpots.map(async (spot) => {
              try {
                const point = await mapRef.current!.pointForCoordinate(toCoordinate(spot));
                return [spot.id, point] as const;
              } catch {
                return null;
              }
            }),
          )
        ).filter(isProjectedMarker);

        setMarkerPoints(Object.fromEntries(projectedMarkers));
      } else {
        setMarkerPoints({});
      }

      if (userCoordinate) {
        setUserPoint(await mapRef.current.pointForCoordinate(userCoordinate));
      } else {
        setUserPoint(null);
      }
    } catch {
      // Projection can throw briefly while map is still initializing; safe to retry on next region update.
    }
  }, [parkingSpots, userCoordinate]);

  const scheduleProjectedPointsUpdate = useCallback(() => {
    if (projectionFrameRef.current != null) {
      return;
    }

    projectionFrameRef.current = requestAnimationFrame(() => {
      projectionFrameRef.current = null;
      void updateProjectedPoints();
    });
  }, [updateProjectedPoints]);

  const scheduleDelayedProjectedPointsUpdate = useCallback(() => {
    if (projectionTimeoutRef.current != null) {
      clearTimeout(projectionTimeoutRef.current);
    }

    projectionTimeoutRef.current = setTimeout(() => {
      projectionTimeoutRef.current = null;
      scheduleProjectedPointsUpdate();
    }, 380);
  }, [scheduleProjectedPointsUpdate]);

  const loadParkingSpots = useCallback(
    async (
      region: MapRegion,
      silent = false,
      mode: ParkingSpotsPageMode = 'replace',
      offsetOverride = 0,
    ) => {
      const requestId = ++activeRequestRef.current;
      const isAppending = mode === 'append';
      currentRegionRef.current = region;
      setCurrentRegion(region);

      lastFetchRegionRef.current = region;

      if (isAppending) {
        isLoadingMoreSpotsRef.current = true;
        setIsLoadingMoreSpots(true);
      } else if (!silent) {
        setIsLoadingSpots(true);
        setErrorMessage(null);
      }

      try {
        const offset = isAppending ? offsetOverride : 0;
        const spots = await searchParkingSpots({
          latitude: region.latitude,
          longitude: region.longitude,
          limit: EXPLORE_PAGE_LIMIT,
          offset,
          radiusMeters: getExploreRegionSearchRadiusMeters(region, searchRadiusMeters),
          sortBy: 'distance',
          vehicleTypes,
        });

        if (requestId !== activeRequestRef.current) {
          return;
        }

        lastSuccessfulRegionRef.current = region;
        setErrorMessage(null);
        setHasMoreParkingSpots(spots.length === EXPLORE_PAGE_LIMIT);
        setParkingSpots((currentSpots) => {
          if (!isAppending) {
            return spots;
          }

          const existingIds = new Set(currentSpots.map((spot) => spot.id));
          const newSpots = spots.filter((spot) => !existingIds.has(spot.id));
          return [...currentSpots, ...newSpots];
        });
        setSelectedParkingId((prev) =>
          prev && (isAppending || spots.some((spot) => spot.id === prev)) ? prev : null,
        );
      } catch (error) {
        if (requestId === activeRequestRef.current) {
          lastFetchRegionRef.current = lastSuccessfulRegionRef.current;
          setErrorMessage(normalizeError(error).message);
        }
      } finally {
        if (isAppending) {
          isLoadingMoreSpotsRef.current = false;
          setIsLoadingMoreSpots(false);
        }
        if (requestId === activeRequestRef.current && !isAppending) {
          setIsLoadingSpots(false);
        }
      }
    },
    [searchRadiusMeters, vehicleTypes],
  );

  const retryLoadParkingSpots = useCallback(() => {
    void loadParkingSpots(currentRegionRef.current, false);
  }, [loadParkingSpots]);

  const loadMoreParkingSpots = useCallback(() => {
    if (
      isLoadingSpots ||
      isLoadingMoreSpots ||
      isLoadingMoreSpotsRef.current ||
      !hasMoreParkingSpots
    ) {
      return;
    }

    void loadParkingSpots(lastSuccessfulRegionRef.current!, true, 'append', parkingSpots.length);
  }, [
    hasMoreParkingSpots,
    isLoadingMoreSpots,
    isLoadingSpots,
    loadParkingSpots,
    parkingSpots.length,
  ]);

  useEffect(() => {
    if (!hasResolvedInitialLocation || userCoordinate || hasLoadedInitialSpotsRef.current) {
      return;
    }

    hasLoadedInitialSpotsRef.current = true;
    void loadParkingSpots(initialRegion);
  }, [hasResolvedInitialLocation, initialRegion, loadParkingSpots, userCoordinate]);

  useEffect(() => {
    if (!hasLoadedInitialSpotsRef.current) {
      return;
    }

    void loadParkingSpots(currentRegionRef.current);
  }, [loadParkingSpots, vehicleTypesKey]);

  useEffect(
    () => () => {
      if (projectionTimeoutRef.current != null) {
        clearTimeout(projectionTimeoutRef.current);
      }
      if (projectionFrameRef.current != null) {
        cancelAnimationFrame(projectionFrameRef.current);
      }
    },
    [],
  );

  useEffect(() => {
    if (!parkingSpots.length) {
      return;
    }

    scheduleProjectedPointsUpdate();
  }, [parkingSpots, scheduleProjectedPointsUpdate]);

  useEffect(() => {
    if (!userCoordinate) {
      return;
    }

    hasLoadedInitialSpotsRef.current = true;
    scheduleDelayedProjectedPointsUpdate();

    if (!autoCenterEnabled || hasAutoCenteredRef.current) {
      return;
    }

    const targetRegion = regionFromCoordinate(userCoordinate, mapRegionDelta);

    hasAutoCenteredRef.current = true;
    setSelectedParkingId(null);
    mapRef.current?.animateToRegion(targetRegion, 350);
    void loadParkingSpots(targetRegion);
  }, [
    autoCenterEnabled,
    loadParkingSpots,
    mapRegionDelta,
    scheduleDelayedProjectedPointsUpdate,
    userCoordinate,
  ]);

  const focusRegion = useCallback(
    (region: MapRegion, animate = true) => {
      currentRegionRef.current = region;
      setCurrentRegion(region);
      setSelectedParkingId(null);

      if (animate) {
        mapRef.current?.animateToRegion(region, 350);
        scheduleDelayedProjectedPointsUpdate();
      }

      void loadParkingSpots(region);
    },
    [loadParkingSpots, scheduleDelayedProjectedPointsUpdate],
  );

  const handleRegionChangeComplete = useCallback(
    (region: MapRegion) => {
      currentRegionRef.current = region;
      setCurrentRegion(region);
      scheduleProjectedPointsUpdate();

      const lastRegion = lastFetchRegionRef.current;
      if (!lastRegion) {
        void loadParkingSpots(region, true);
        return;
      }

      if (shouldRefetchExploreRegion(lastRegion, region, searchRadiusMeters)) {
        void loadParkingSpots(region, true);
      }
    },
    [loadParkingSpots, scheduleProjectedPointsUpdate, searchRadiusMeters],
  );

  const handleRegionChange = useCallback(
    (region: MapRegion) => {
      currentRegionRef.current = region;
      scheduleProjectedPointsUpdate();
    },
    [scheduleProjectedPointsUpdate],
  );

  const handleMapLayout = useCallback(
    (event: LayoutChangeEvent) => {
      const { height, width } = event.nativeEvent.layout;
      mapLayoutRef.current = {
        height: Math.max(1, height),
        width: Math.max(1, width),
      };
      scheduleProjectedPointsUpdate();
    },
    [scheduleProjectedPointsUpdate],
  );

  const recenterMap = useCallback(() => {
    if (!userCoordinate) {
      return;
    }

    focusRegion(regionFromCoordinate(userCoordinate, mapRegionDelta));
  }, [focusRegion, mapRegionDelta, userCoordinate]);

  return {
    mapRef,
    parkingSpots,
    currentRegion,
    selectedParking,
    selectedParkingId,
    setSelectedParkingId,
    isLoadingSpots,
    errorMessage,
    isLoadingMoreSpots,
    hasMoreParkingSpots,
    loadMoreParkingSpots,
    markerPoints,
    userPoint,
    focusRegion,
    handleMapLayout,
    handleRegionChange,
    scheduleProjectedPointsUpdate,
    handleRegionChangeComplete,
    recenterMap,
    retryLoadParkingSpots,
  };
}

export function getExploreRegionSearchRadiusMeters(
  region: MapRegion,
  minimumRadiusMeters: number,
): number {
  const center = { latitude: region.latitude, longitude: region.longitude };
  const halfLatitudeDelta = Math.abs(region.latitudeDelta) / 2;
  const halfLongitudeDelta = Math.abs(region.longitudeDelta) / 2;
  const cornerDistance = Math.max(
    distanceMeters(center, {
      latitude: region.latitude + halfLatitudeDelta,
      longitude: region.longitude + halfLongitudeDelta,
    }),
    distanceMeters(center, {
      latitude: region.latitude + halfLatitudeDelta,
      longitude: region.longitude - halfLongitudeDelta,
    }),
    distanceMeters(center, {
      latitude: region.latitude - halfLatitudeDelta,
      longitude: region.longitude + halfLongitudeDelta,
    }),
    distanceMeters(center, {
      latitude: region.latitude - halfLatitudeDelta,
      longitude: region.longitude - halfLongitudeDelta,
    }),
  );

  return Math.max(minimumRadiusMeters, Math.ceil(cornerDistance * SEARCH_RADIUS_VIEWPORT_PADDING));
}

export function shouldRefetchExploreRegion(
  lastRegion: MapRegion,
  nextRegion: MapRegion,
  minimumRadiusMeters: number,
): boolean {
  const movedMeters = distanceMeters(
    { latitude: lastRegion.latitude, longitude: lastRegion.longitude },
    { latitude: nextRegion.latitude, longitude: nextRegion.longitude },
  );

  if (movedMeters >= REFETCH_DISTANCE_METERS) {
    return true;
  }

  const lastRadius = getExploreRegionSearchRadiusMeters(lastRegion, minimumRadiusMeters);
  const nextRadius = getExploreRegionSearchRadiusMeters(nextRegion, minimumRadiusMeters);
  const largerRadius = Math.max(lastRadius, nextRadius);
  const smallerRadius = Math.max(1, Math.min(lastRadius, nextRadius));

  return largerRadius / smallerRadius >= REFETCH_ZOOM_RATIO;
}

function pointFromCoordinate(
  coordinate: Coordinate,
  region: MapRegion,
  layout: MapLayout,
): MapPoint {
  return {
    x:
      layout.width / 2 +
      ((coordinate.longitude - region.longitude) / region.longitudeDelta) * layout.width,
    y:
      layout.height / 2 -
      ((coordinate.latitude - region.latitude) / region.latitudeDelta) * layout.height,
  };
}

function isProjectedMarker(
  value: readonly [string, MapPoint] | null,
): value is readonly [string, MapPoint] {
  return value != null && Number.isFinite(value[1].x) && Number.isFinite(value[1].y);
}
