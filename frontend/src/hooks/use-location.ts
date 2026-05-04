import * as Location from 'expo-location';
import { useCallback, useEffect, useRef, useState } from 'react';

export type LocationPermissionStatus = 'granted' | 'denied' | 'undetermined';

export type LocationData = {
  latitude: number;
  longitude: number;
  accuracy: number | null;
};

interface UseLocationOptions {
  autoRequestPermission?: boolean;
}

let hasRequestedLocationPermissionPrompt = false;

async function readCurrentLocation(): Promise<LocationData> {
  const currentLocation = await Location.getCurrentPositionAsync({
    accuracy: Location.Accuracy.High,
  });

  return {
    latitude: currentLocation.coords.latitude,
    longitude: currentLocation.coords.longitude,
    accuracy: currentLocation.coords.accuracy,
  };
}

export function useLocation({ autoRequestPermission = false }: UseLocationOptions = {}) {
  const [location, setLocation] = useState<LocationData | null>(null);
  const [permissionStatus, setPermissionStatus] =
    useState<LocationPermissionStatus>('undetermined');
  const [hasCheckedPermission, setHasCheckedPermission] = useState(false);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const isMountedRef = useRef(true);
  const requestInFlightRef = useRef(false);

  useEffect(() => {
    const syncPermissionState = async () => {
      try {
        setError(null);

        const { status } = await Location.getForegroundPermissionsAsync();
        if (!isMountedRef.current) {
          return;
        }

        setPermissionStatus(status);

        if (status === 'granted') {
          try {
            const currentLocation = await readCurrentLocation();
            if (!isMountedRef.current) {
              return;
            }

            setLocation(currentLocation);
          } catch {
            if (isMountedRef.current) {
              setError('Failed to get location');
            }
          }
        }
      } catch {
        if (isMountedRef.current) {
          setError('Failed to get location');
          setPermissionStatus('denied');
        }
      } finally {
        if (isMountedRef.current) {
          setHasCheckedPermission(true);
        }
      }
    };

    void syncPermissionState();

    return () => {
      isMountedRef.current = false;
    };
  }, []);

  const requestPermission = useCallback(async (): Promise<LocationData | null> => {
    if (requestInFlightRef.current) {
      return null;
    }

    requestInFlightRef.current = true;

    try {
      setIsLoading(true);
      setError(null);

      const currentPermission = await Location.getForegroundPermissionsAsync();
      if (!isMountedRef.current) {
        return null;
      }

      setPermissionStatus(currentPermission.status);

      if (currentPermission.status === 'granted') {
        try {
          const currentLocation = await readCurrentLocation();
          if (!isMountedRef.current) {
            return null;
          }

          setLocation(currentLocation);
          return currentLocation;
        } catch {
          if (isMountedRef.current) {
            setError('Failed to get location');
          }
        }

        return null;
      }

      if (currentPermission.status !== 'undetermined') {
        return null;
      }

      const { status } = await Location.requestForegroundPermissionsAsync();
      if (!isMountedRef.current) {
        return null;
      }

      setPermissionStatus(status);

      if (status === 'granted') {
        try {
          const currentLocation = await readCurrentLocation();
          if (!isMountedRef.current) {
            return null;
          }

          setLocation(currentLocation);
          return currentLocation;
        } catch {
          if (isMountedRef.current) {
            setError('Failed to get location');
          }
        }
      }

      return null;
    } catch {
      if (isMountedRef.current) {
        setError('Failed to request location permission');
        setPermissionStatus('denied');
      }

      return null;
    } finally {
      requestInFlightRef.current = false;

      if (isMountedRef.current) {
        setIsLoading(false);
        setHasCheckedPermission(true);
      }
    }
  }, []);

  useEffect(() => {
    if (!autoRequestPermission || !hasCheckedPermission || permissionStatus !== 'undetermined') {
      return;
    }

    if (hasRequestedLocationPermissionPrompt) {
      return;
    }

    hasRequestedLocationPermissionPrompt = true;
    void requestPermission();
  }, [autoRequestPermission, hasCheckedPermission, permissionStatus, requestPermission]);

  return {
    location,
    permissionStatus,
    hasCheckedPermission,
    isLoading,
    error,
    requestPermission,
  };
}

export function _resetLocationPermissionPrompt(): void {
  hasRequestedLocationPermissionPrompt = false;
}
