import { useCallback, useEffect, useMemo, useState } from 'react';

import type { ReviewsListItem, SortMode } from '@/components/parking-reviews/types';
import { REVIEWS_BATCH_SIZE } from '@/constants/parking-reviews';
import { getParkingReviews, type ParkingReview } from '@/services/parking';
import { normalizeError } from '@/utils/error';
import { getRatingDistribution, getSortedReviews } from '@/utils/parking-reviews';

export function useParkingReviews(parkingId: string | null, currentUserId?: string | null) {
  const [reviews, setReviews] = useState<ParkingReview[]>([]);
  const [isLoading, setIsLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [requestKey, setRequestKey] = useState(0);
  const [selectedRating, setSelectedRating] = useState<number | null>(null);
  const [sortMode, setSortMode] = useState<SortMode>('recent');
  const [visibleCount, setVisibleCount] = useState(REVIEWS_BATCH_SIZE);

  useEffect(() => {
    if (!parkingId) {
      setReviews([]);
      setIsLoading(false);
      setErrorMessage(null);
      return;
    }

    let isActive = true;
    setIsLoading(true);
    setErrorMessage(null);

    void getParkingReviews(parkingId)
      .then((nextReviews) => {
        if (isActive) {
          setReviews(nextReviews);
        }
      })
      .catch((error: unknown) => {
        if (isActive) {
          setReviews([]);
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

  const sortedReviews = useMemo(() => {
    const sorted = getSortedReviews(reviews, sortMode, selectedRating);
    if (!currentUserId) return sorted;
    const ownIndex = sorted.findIndex((r) => r.author.id === currentUserId);
    if (ownIndex <= 0) return sorted;
    const own = sorted[ownIndex];
    return [own, ...sorted.slice(0, ownIndex), ...sorted.slice(ownIndex + 1)];
  }, [reviews, selectedRating, sortMode, currentUserId]);
  const visibleReviews = useMemo(
    () => sortedReviews.slice(0, visibleCount),
    [sortedReviews, visibleCount],
  );
  const listData = useMemo<ReviewsListItem[]>(
    () => [
      { kind: 'filters' },
      ...visibleReviews.map((review) => ({
        kind: 'review' as const,
        review,
      })),
    ],
    [visibleReviews],
  );
  const distribution = useMemo(() => getRatingDistribution(reviews), [reviews]);
  const averageRating = useMemo(() => {
    if (!reviews.length) {
      return null;
    }

    return reviews.reduce((total, review) => total + review.rating, 0) / reviews.length;
  }, [reviews]);
  const hasMoreReviews = visibleReviews.length < sortedReviews.length;

  useEffect(() => {
    setVisibleCount(REVIEWS_BATCH_SIZE);
  }, [parkingId, selectedRating, sortMode, reviews.length]);

  const loadMore = useCallback(() => {
    if (!hasMoreReviews) {
      return;
    }

    setVisibleCount((current) => Math.min(current + REVIEWS_BATCH_SIZE, sortedReviews.length));
  }, [hasMoreReviews, sortedReviews.length]);

  const retry = useCallback(() => {
    setRequestKey((current) => current + 1);
  }, []);

  const refresh = useCallback(() => {
    setRequestKey((current) => current + 1);
  }, []);

  const toggleSort = useCallback(() => {
    setSortMode((current) => (current === 'recent' ? 'rating' : 'recent'));
  }, []);

  const ownReview = useMemo(
    () => (currentUserId ? (reviews.find((r) => r.author.id === currentUserId) ?? null) : null),
    [reviews, currentUserId],
  );

  return {
    reviews,
    visibleReviews,
    listData,
    distribution,
    averageRating,
    reviewCount: reviews.length,
    selectedRating,
    setSelectedRating,
    sortMode,
    toggleSort,
    isLoading,
    errorMessage,
    loadMore,
    retry,
    refresh,
    ownReview,
  };
}
