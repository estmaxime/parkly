import { useCallback, useEffect, useState } from 'react';

import { type BookingDetails, getBookingDetails } from '@/services/bookings';
import { normalizeError } from '@/utils/error';

export function useBookingDetails(bookingId: string | null) {
  const [detail, setDetail] = useState<BookingDetails | null>(null);
  const [isLoading, setIsLoading] = useState(() => bookingId != null);
  const [errorMessage, setErrorMessage] = useState<string | null>(
    bookingId ? null : 'Booking ID is missing.',
  );
  const [requestKey, setRequestKey] = useState(0);

  useEffect(() => {
    if (!bookingId) {
      setDetail(null);
      setIsLoading(false);
      setErrorMessage('Booking ID is missing.');
      return;
    }

    let isActive = true;
    setIsLoading(true);
    setErrorMessage(null);

    void getBookingDetails(bookingId)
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
  }, [bookingId, requestKey]);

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
