import { useCallback, useEffect, useRef, useState } from 'react';
import MapView, { type Region } from 'react-native-maps';

import {
  INITIAL_REGION,
  REFETCH_DISTANCE_METERS,
  SEARCH_RADIUS_METERS,
  USER_COORDINATE,
} from '@/constants/explore';
import type { ExploreParkingItem } from '@/services/parking';
import { searchParkingSpots } from '@/services/parking';
import { regionFromCoordinate, toCoordinate } from '@/utils/explore';
import { distanceMeters } from '@/utils/geo';

type ScreenPoint = {
  x: number;
  y: number;
};

export function useExploreMapState() {
  const mapRef = useRef<MapView | null>(null);
  const [parkingSpots, setParkingSpots] = useState<ExploreParkingItem[]>([]);
  const [selectedParkingId, setSelectedParkingId] = useState<string | null>(null);
  const [isLoadingSpots, setIsLoadingSpots] = useState(true);
  const [markerPoints, setMarkerPoints] = useState<Record<string, ScreenPoint>>({});
  const [userPoint, setUserPoint] = useState<ScreenPoint | null>(null);
  const lastFetchCenterRef = useRef<{ latitude: number; longitude: number } | null>(null);
  const lastSuccessfulFetchCenterRef = useRef<{
    latitude: number;
    longitude: number;
  } | null>(null);
  const activeRequestRef = useRef(0);
  const projectionFrameRef = useRef<number | null>(null);

  const selectedParking = parkingSpots.find((spot) => spot.id === selectedParkingId) ?? null;

  const updateProjectedPoints = useCallback(async () => {
    if (!mapRef.current || !parkingSpots.length) {
      setMarkerPoints({});
      return;
    }

    try {
      const projectedMarkers = await Promise.all(
        parkingSpots.map(async (spot) => {
          const point = await mapRef.current!.pointForCoordinate(toCoordinate(spot));
          return [spot.id, point] as const;
        }),
      );

      setMarkerPoints(Object.fromEntries(projectedMarkers));
      setUserPoint(await mapRef.current.pointForCoordinate(USER_COORDINATE));
    } catch {
      // Projection can throw briefly while map is still initializing; safe to retry on next region update.
    }
  }, [parkingSpots]);

  const scheduleProjectedPointsUpdate = useCallback(() => {
    if (projectionFrameRef.current != null) {
      return;
    }

    projectionFrameRef.current = requestAnimationFrame(() => {
      projectionFrameRef.current = null;
      void updateProjectedPoints();
    });
  }, [updateProjectedPoints]);

  const loadParkingSpots = useCallback(async (region: Region, silent = false) => {
    const requestId = ++activeRequestRef.current;

    lastFetchCenterRef.current = {
      latitude: region.latitude,
      longitude: region.longitude,
    };

    if (!silent) {
      setIsLoadingSpots(true);
    }

    try {
      const spots = await searchParkingSpots({
        latitude: region.latitude,
        longitude: region.longitude,
        radiusMeters: SEARCH_RADIUS_METERS,
      });

      if (requestId !== activeRequestRef.current) {
        return;
      }

      lastSuccessfulFetchCenterRef.current = {
        latitude: region.latitude,
        longitude: region.longitude,
      };
      setParkingSpots(spots);
      setSelectedParkingId((prev) =>
        prev && spots.some((spot) => spot.id === prev) ? prev : null,
      );
    } catch {
      if (requestId === activeRequestRef.current) {
        lastFetchCenterRef.current = lastSuccessfulFetchCenterRef.current;
      }
    } finally {
      if (requestId === activeRequestRef.current) {
        setIsLoadingSpots(false);
      }
    }
  }, []);

  useEffect(() => {
    void loadParkingSpots(INITIAL_REGION);

    return () => {
      if (projectionFrameRef.current != null) {
        cancelAnimationFrame(projectionFrameRef.current);
      }
    };
  }, [loadParkingSpots]);

  useEffect(() => {
    if (!parkingSpots.length) {
      return;
    }

    scheduleProjectedPointsUpdate();
  }, [parkingSpots, scheduleProjectedPointsUpdate]);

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
    const targetRegion = regionFromCoordinate(USER_COORDINATE);

    setSelectedParkingId(null);
    mapRef.current?.animateToRegion(targetRegion, 350);
    void loadParkingSpots(targetRegion, true);
    setTimeout(scheduleProjectedPointsUpdate, 380);
  }, [loadParkingSpots, scheduleProjectedPointsUpdate]);

  return {
    mapRef,
    parkingSpots,
    selectedParking,
    selectedParkingId,
    setSelectedParkingId,
    isLoadingSpots,
    markerPoints,
    userPoint,
    scheduleProjectedPointsUpdate,
    handleRegionChangeComplete,
    recenterMap,
  };
}
