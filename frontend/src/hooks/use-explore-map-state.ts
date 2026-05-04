import { useCallback, useEffect, useRef, useState } from 'react';

import type { ExploreMapViewHandle } from '@/components/explore/explore-map-view';
import {
  DEFAULT_EXPLORE_REGION_DELTA,
  DEFAULT_SEARCH_RADIUS_METERS,
  INITIAL_REGION,
  REFETCH_DISTANCE_METERS,
} from '@/constants/explore';
import type { ExploreParkingItem, ParkingListingVehicleSize } from '@/services/parking';
import { searchParkingSpots } from '@/services/parking';
import type { MapRegion } from '@/types/map';
import { normalizeError } from '@/utils/error';
import { regionFromCoordinate, toCoordinate } from '@/utils/explore';
import type { Coordinate } from '@/utils/geo';
import { distanceMeters } from '@/utils/geo';

const EXPLORE_PAGE_LIMIT = 50;

type ScreenPoint = {
  x: number;
  y: number;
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
    vehicleTypes = [],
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
  const lastFetchCenterRef = useRef<{ latitude: number; longitude: number } | null>(null);
  const lastSuccessfulFetchCenterRef = useRef<{
    latitude: number;
    longitude: number;
  } | null>(null);
  const lastSuccessfulRegionRef = useRef<MapRegion | null>(null);
  const activeRequestRef = useRef(0);
  const projectionFrameRef = useRef<number | null>(null);
  const hasAutoCenteredRef = useRef(false);
  const hasLoadedInitialSpotsRef = useRef(false);
  const vehicleTypesKey = vehicleTypes.join(',');

  const selectedParking = parkingSpots.find((spot) => spot.id === selectedParkingId) ?? null;

  const updateProjectedPoints = useCallback(async () => {
    if (!mapRef.current) {
      setMarkerPoints({});
      setUserPoint(null);
      return;
    }

    try {
      if (parkingSpots.length) {
        const projectedMarkers = await Promise.all(
          parkingSpots.map(async (spot) => {
            const point = await mapRef.current!.pointForCoordinate(toCoordinate(spot));
            return [spot.id, point] as const;
          }),
        );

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

  const loadParkingSpots = useCallback(
    async (
      region: MapRegion,
      silent = false,
      mode: ParkingSpotsPageMode = 'replace',
      offsetOverride?: number,
    ) => {
      const requestId = ++activeRequestRef.current;
      const isAppending = mode === 'append';
      currentRegionRef.current = region;
      setCurrentRegion(region);

      lastFetchCenterRef.current = {
        latitude: region.latitude,
        longitude: region.longitude,
      };

      if (isAppending) {
        isLoadingMoreSpotsRef.current = true;
        setIsLoadingMoreSpots(true);
      } else if (!silent) {
        setIsLoadingSpots(true);
        setErrorMessage(null);
      }

      try {
        const offset = isAppending ? (offsetOverride ?? 0) : 0;
        const spots = await searchParkingSpots({
          latitude: region.latitude,
          longitude: region.longitude,
          limit: EXPLORE_PAGE_LIMIT,
          offset,
          radiusMeters: searchRadiusMeters,
          vehicleTypes,
        });

        if (requestId !== activeRequestRef.current) {
          return;
        }

        lastSuccessfulFetchCenterRef.current = {
          latitude: region.latitude,
          longitude: region.longitude,
        };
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
          lastFetchCenterRef.current = lastSuccessfulFetchCenterRef.current;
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

    const region = lastSuccessfulRegionRef.current;
    if (!region) {
      return;
    }

    void loadParkingSpots(region, true, 'append', parkingSpots.length);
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
    setTimeout(scheduleProjectedPointsUpdate, 380);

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
    scheduleProjectedPointsUpdate,
    userCoordinate,
  ]);

  const focusRegion = useCallback(
    (region: MapRegion, animate = true) => {
      currentRegionRef.current = region;
      setCurrentRegion(region);
      setSelectedParkingId(null);

      if (animate) {
        mapRef.current?.animateToRegion(region, 350);
        setTimeout(scheduleProjectedPointsUpdate, 380);
      }

      void loadParkingSpots(region);
    },
    [loadParkingSpots, scheduleProjectedPointsUpdate],
  );

  const handleRegionChangeComplete = useCallback(
    (region: MapRegion) => {
      currentRegionRef.current = region;
      setCurrentRegion(region);
      scheduleProjectedPointsUpdate();

      const last = lastFetchCenterRef.current;
      if (!last) {
        void loadParkingSpots(region, true);
        return;
      }

      const movedMeters = distanceMeters(last, {
        latitude: region.latitude,
        longitude: region.longitude,
      });

      if (movedMeters >= REFETCH_DISTANCE_METERS) {
        void loadParkingSpots(region, true);
      }
    },
    [loadParkingSpots, scheduleProjectedPointsUpdate],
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
    scheduleProjectedPointsUpdate,
    handleRegionChangeComplete,
    recenterMap,
    retryLoadParkingSpots,
  };
}
