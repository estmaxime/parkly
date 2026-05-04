import { useCallback, useEffect, useMemo, useState } from 'react';

import type { ReviewsListItem, SortMode } from '@/components/parking-reviews/types';
import { REVIEWS_BATCH_SIZE } from '@/constants/parking-reviews';
import { getParkingReviews, type ParkingReview } from '@/services/parking';
import { profileApi } from '@/store/api/profile-api';
import { useAppDispatch } from '@/store/hooks';
import { normalizeError } from '@/utils/error';
import { getRatingDistribution, getSortedReviews } from '@/utils/parking-reviews';

type HydratedAuthor = {
  avatarUrl: string | null;
  loaded: boolean;
  name: string | null;
};

export function useParkingReviews(parkingId: string | null, currentUserId?: string | null) {
  const dispatch = useAppDispatch();
  const [reviews, setReviews] = useState<ParkingReview[]>([]);
  const [isLoading, setIsLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [requestKey, setRequestKey] = useState(0);
  const [selectedRating, setSelectedRating] = useState<number | null>(null);
  const [sortMode, setSortMode] = useState<SortMode>('recent');
  const [visibleCount, setVisibleCount] = useState(REVIEWS_BATCH_SIZE);
  const [hydratedAuthors, setHydratedAuthors] = useState<Record<string, HydratedAuthor>>({});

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

  useEffect(() => {
    const authorIds = [
      ...new Set(
        reviews
          .map((review) => review.author.id)
          .filter(
            (authorId): authorId is string => typeof authorId === 'string' && authorId.length > 0,
          ),
      ),
    ];
    const missingAuthorIds = authorIds.filter((authorId) => !hydratedAuthors[authorId]?.loaded);

    if (missingAuthorIds.length === 0) {
      return;
    }

    let isActive = true;

    void Promise.allSettled(
      missingAuthorIds.map(async (authorId) => {
        const profileResult = await dispatch(
          profileApi.endpoints.getProfile.initiate(authorId, {
            subscribe: false,
          }),
        );
        const profile = 'data' in profileResult ? profileResult.data : null;
        const fullName = profile ? `${profile.firstname} ${profile.lastname}`.trim() : '';
        let avatarUrl: string | null = null;

        const avatarResult = await dispatch(
          profileApi.endpoints.getAvatarDownloadUrl.initiate(authorId, {
            subscribe: false,
          }),
        );

        if ('data' in avatarResult && typeof avatarResult.data === 'string' && avatarResult.data) {
          avatarUrl = avatarResult.data;
        }

        return {
          authorId,
          avatarUrl,
          name: fullName || profile?.email || null,
        };
      }),
    ).then((results) => {
      if (!isActive) {
        return;
      }

      setHydratedAuthors((current) => {
        const next = { ...current };

        results.forEach((result, index) => {
          const authorId = missingAuthorIds[index];
          if (!authorId) {
            return;
          }

          if (result.status === 'fulfilled') {
            next[authorId] = {
              avatarUrl: result.value.avatarUrl,
              loaded: true,
              name: result.value.name,
            };
            return;
          }

          next[authorId] = {
            avatarUrl: null,
            loaded: true,
            name: null,
          };
        });

        return next;
      });
    });

    return () => {
      isActive = false;
    };
  }, [dispatch, hydratedAuthors, reviews]);

  const hydratedReviews = useMemo(
    () =>
      reviews.map((review) => {
        if (!review.author.id) {
          return review;
        }

        const hydratedAuthor = hydratedAuthors[review.author.id];
        if (!hydratedAuthor) {
          return review;
        }

        return {
          ...review,
          author: {
            ...review.author,
            avatarUrl: hydratedAuthor.avatarUrl ?? review.author.avatarUrl,
            name: hydratedAuthor.name || review.author.name,
          },
        };
      }),
    [hydratedAuthors, reviews],
  );

  const sortedReviews = useMemo(() => {
    const sorted = getSortedReviews(hydratedReviews, sortMode, selectedRating);
    if (!currentUserId) return sorted;
    const ownIndex = sorted.findIndex((r) => r.author.id === currentUserId);
    if (ownIndex <= 0) return sorted;
    const own = sorted[ownIndex];
    return [own, ...sorted.slice(0, ownIndex), ...sorted.slice(ownIndex + 1)];
  }, [currentUserId, hydratedReviews, selectedRating, sortMode]);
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
    () =>
      currentUserId ? (hydratedReviews.find((r) => r.author.id === currentUserId) ?? null) : null,
    [currentUserId, hydratedReviews],
  );

  return {
    reviews: hydratedReviews,
    visibleReviews,
    listData,
    distribution,
    averageRating,
    reviewCount: hydratedReviews.length,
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
