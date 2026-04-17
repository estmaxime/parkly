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

    // Use a more explicit approach to avoid React act warnings
    syncPermissionState().catch(() => {
      // Error already handled in the function
    });

    return () => {
      isMountedRef.current = false;
    };
  }, []);

  const requestPermission = useCallback(async () => {
    if (requestInFlightRef.current) {
      return;
    }

    requestInFlightRef.current = true;

    try {
      setIsLoading(true);
      setError(null);

      const currentPermission = await Location.getForegroundPermissionsAsync();
      if (!isMountedRef.current) {
        return;
      }

      setPermissionStatus(currentPermission.status);

      if (currentPermission.status === 'granted') {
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

        return;
      }

      if (currentPermission.status !== 'undetermined') {
        return;
      }

      const { status } = await Location.requestForegroundPermissionsAsync();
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
        setError('Failed to request location permission');
        setPermissionStatus('denied');
      }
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
    // Use a more explicit approach to avoid React act warnings
    void requestPermission().catch(() => {
      // Error already handled in the function
    });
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
