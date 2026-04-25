import { useCallback, useEffect, useState } from 'react';

import { getParkingSpotDetail, type ParkingSpotDetail } from '@/services/parking';
import { normalizeError } from '@/utils/error';

export function useParkingSpotDetail(parkingId: string | null) {
  const [detail, setDetail] = useState<ParkingSpotDetail | null>(null);
  const [isLoading, setIsLoading] = useState(() => parkingId != null);
  const [errorMessage, setErrorMessage] = useState<string | null>(
    parkingId ? null : 'Parking ID is missing.',
  );
  const [requestKey, setRequestKey] = useState(0);

  useEffect(() => {
    if (!parkingId) {
      setDetail(null);
      setIsLoading(false);
      setErrorMessage('Parking ID is missing.');
      return;
    }

    let isActive = true;
    setIsLoading(true);
    setErrorMessage(null);

    void getParkingSpotDetail(parkingId)
      .then((nextDetail) => {
        if (isActive) {
          setDetail(nextDetail);
        }
      })
      .catch((error: unknown) => {
        if (isActive) {
          setDetail(null);
          setErrorMessage(normalizeError(error).message);
        }
      })
      .finally(() => {
        if (isActive) {
          setIsLoading(false);
        }
      });

    return () => {
      isActive = false;
    };
  }, [parkingId, requestKey]);

  const retry = useCallback(() => {
    setRequestKey((current) => current + 1);
  }, []);

  return {
    detail,
    isLoading,
    errorMessage,
    retry,
  };
}
