import { useCallback, useEffect, useRef, useState } from 'react';
import MapView, { type Region } from 'react-native-maps';

import {
  DEFAULT_EXPLORE_REGION_DELTA,
  DEFAULT_SEARCH_RADIUS_METERS,
  INITIAL_REGION,
  REFETCH_DISTANCE_METERS,
} from '@/constants/explore';
import type { ExploreParkingItem } from '@/services/parking';
import { searchParkingSpots } from '@/services/parking';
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
  initialRegion?: Region;
  mapRegionDelta?: number;
  searchRadiusMeters?: number;
}

export function useExploreMapState(
  userCoordinate: Coordinate | null = null,
  {
    autoCenterEnabled = true,
    hasResolvedInitialLocation = true,
    initialRegion = INITIAL_REGION,
    mapRegionDelta = DEFAULT_EXPLORE_REGION_DELTA,
    searchRadiusMeters = DEFAULT_SEARCH_RADIUS_METERS,
  }: UseExploreMapStateOptions = {},
) {
  const mapRef = useRef<MapView | null>(null);
  const [parkingSpots, setParkingSpots] = useState<ExploreParkingItem[]>([]);
  const [selectedParkingId, setSelectedParkingId] = useState<string | null>(null);
  const [isLoadingSpots, setIsLoadingSpots] = useState(true);
  const [isLoadingMoreSpots, setIsLoadingMoreSpots] = useState(false);
  const [hasMoreParkingSpots, setHasMoreParkingSpots] = useState(false);
  const [markerPoints, setMarkerPoints] = useState<Record<string, ScreenPoint>>({});
  const [userPoint, setUserPoint] = useState<ScreenPoint | null>(null);
  const isLoadingMoreSpotsRef = useRef(false);
  const lastFetchCenterRef = useRef<{ latitude: number; longitude: number } | null>(null);
  const lastSuccessfulFetchCenterRef = useRef<{
    latitude: number;
    longitude: number;
  } | null>(null);
  const lastSuccessfulRegionRef = useRef<Region | null>(null);
  const activeRequestRef = useRef(0);
  const projectionFrameRef = useRef<number | null>(null);
  const hasAutoCenteredRef = useRef(false);
  const hasLoadedInitialSpotsRef = useRef(false);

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
      region: Region,
      silent = false,
      mode: ParkingSpotsPageMode = 'replace',
      offsetOverride?: number,
    ) => {
      const requestId = ++activeRequestRef.current;
      const isAppending = mode === 'append';

      lastFetchCenterRef.current = {
        latitude: region.latitude,
        longitude: region.longitude,
      };

      if (isAppending) {
        isLoadingMoreSpotsRef.current = true;
        setIsLoadingMoreSpots(true);
      } else if (!silent) {
        setIsLoadingSpots(true);
      }

      try {
        const offset = isAppending ? (offsetOverride ?? 0) : 0;
        const spots = await searchParkingSpots({
          latitude: region.latitude,
          longitude: region.longitude,
          limit: EXPLORE_PAGE_LIMIT,
          offset,
          radiusMeters: searchRadiusMeters,
        });

        if (requestId !== activeRequestRef.current) {
          return;
        }

        lastSuccessfulFetchCenterRef.current = {
          latitude: region.latitude,
          longitude: region.longitude,
        };
        lastSuccessfulRegionRef.current = region;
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
      } catch {
        if (requestId === activeRequestRef.current) {
          lastFetchCenterRef.current = lastSuccessfulFetchCenterRef.current;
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
    [searchRadiusMeters],
  );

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

  const handleRegionChangeComplete = useCallback(
    (region: Region) => {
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

    const targetRegion = regionFromCoordinate(userCoordinate, mapRegionDelta);

    setSelectedParkingId(null);
    mapRef.current?.animateToRegion(targetRegion, 350);
    void loadParkingSpots(targetRegion, true);
    setTimeout(scheduleProjectedPointsUpdate, 380);
  }, [loadParkingSpots, mapRegionDelta, scheduleProjectedPointsUpdate, userCoordinate]);

  return {
    mapRef,
    parkingSpots,
    selectedParking,
    selectedParkingId,
    setSelectedParkingId,
    isLoadingSpots,
    isLoadingMoreSpots,
    hasMoreParkingSpots,
    loadMoreParkingSpots,
    markerPoints,
    userPoint,
    scheduleProjectedPointsUpdate,
    handleRegionChangeComplete,
    recenterMap,
  };
}
