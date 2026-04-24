import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useEffect, useMemo, useState } from 'react';
import type { ListRenderItemInfo } from 'react-native';
import { FlatList, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import {
  MissingParkingState,
  ReviewCard,
  ReviewsFilterBar,
  ReviewsFooter,
  ReviewsHeader,
  ReviewsTopBar,
} from '@/components/parking-reviews/parking-reviews-sections';
import type {
  ReviewRouteParams,
  ReviewsListItem,
  SortMode,
} from '@/components/parking-reviews/types';
import { REVIEWS_BACKGROUND, REVIEWS_BATCH_SIZE } from '@/constants/parking-reviews';
import { useDevice } from '@/hooks/use-device';
import {
  getParkingReviews,
  getParkingSpotDetail,
  type ParkingReview,
  type ParkingSpotDetail,
} from '@/services/parking';
import { normalizeError } from '@/utils/error';
import { readDetailRouteStringParam } from '@/utils/parking-detail';
import {
  buildFallbackSummary,
  buildSummary,
  getRatingDistribution,
  getSortedReviews,
} from '@/utils/parking-reviews';

export default function ParkingReviewsRoute() {
  const insets = useSafeAreaInsets();
  const router = useRouter();
  const { screenWidth } = useDevice();
  const params = useLocalSearchParams<ReviewRouteParams>();
  const parkingId = readDetailRouteStringParam(params.id);
  const fallbackTitle = readDetailRouteStringParam(params.title);
  const [detail, setDetail] = useState<ParkingSpotDetail | null>(null);
  const [reviews, setReviews] = useState<ParkingReview[]>([]);
  const [isDetailLoading, setIsDetailLoading] = useState(false);
  const [isReviewsLoading, setIsReviewsLoading] = useState(false);
  const [reviewsErrorMessage, setReviewsErrorMessage] = useState<string | null>(null);
  const [reviewsRequestKey, setReviewsRequestKey] = useState(0);
  const [selectedRating, setSelectedRating] = useState<number | null>(null);
  const [sortMode, setSortMode] = useState<SortMode>('recent');
  const [visibleCount, setVisibleCount] = useState(REVIEWS_BATCH_SIZE);

  useEffect(() => {
    if (!parkingId) {
      setDetail(null);
      return;
    }

    let isActive = true;
    setIsDetailLoading(true);

    void getParkingSpotDetail(parkingId)
      .then((nextDetail) => {
        if (isActive) {
          setDetail(nextDetail);
        }
      })
      .catch(() => {
        if (isActive) {
          setDetail(null);
        }
      })
      .finally(() => {
        if (isActive) {
          setIsDetailLoading(false);
        }
      });

    return () => {
      isActive = false;
    };
  }, [parkingId]);

  useEffect(() => {
    if (!parkingId) {
      setReviews([]);
      return;
    }

    let isActive = true;
    setIsReviewsLoading(true);
    setReviewsErrorMessage(null);

    void getParkingReviews(parkingId)
      .then((nextReviews) => {
        if (isActive) {
          setReviews(nextReviews);
        }
      })
      .catch((error: unknown) => {
        if (isActive) {
          setReviews([]);
          setReviewsErrorMessage(normalizeError(error).message);
        }
      })
      .finally(() => {
        if (isActive) {
          setIsReviewsLoading(false);
        }
      });

    return () => {
      isActive = false;
    };
  }, [parkingId, reviewsRequestKey]);

  const fallbackSummary = useMemo(
    () => (parkingId ? buildFallbackSummary(parkingId, fallbackTitle) : null),
    [fallbackTitle, parkingId],
  );
  const summary = useMemo(
    () => (fallbackSummary ? buildSummary(detail, fallbackSummary) : null),
    [detail, fallbackSummary],
  );
  const sortedReviews = useMemo(
    () => getSortedReviews(reviews, sortMode, selectedRating),
    [reviews, selectedRating, sortMode],
  );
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
    if (reviews.length) {
      return reviews.reduce((total, review) => total + review.rating, 0) / reviews.length;
    }

    return summary?.ratingAvg ?? 0;
  }, [reviews, summary?.ratingAvg]);
  const reviewCount = Math.max(summary?.ratingCount ?? 0, reviews.length);
  const hasMoreReviews = visibleReviews.length < sortedReviews.length;

  useEffect(() => {
    setVisibleCount(REVIEWS_BATCH_SIZE);
  }, [parkingId, selectedRating, sortMode, reviews.length]);

  const handleEndReached = useCallback(() => {
    if (!hasMoreReviews) {
      return;
    }

    setVisibleCount((current) => Math.min(current + REVIEWS_BATCH_SIZE, sortedReviews.length));
  }, [hasMoreReviews, sortedReviews.length]);

  const handleRetryReviews = useCallback(() => {
    setReviewsRequestKey((current) => current + 1);
  }, []);

  const handleToggleSort = useCallback(() => {
    setSortMode((current) => (current === 'recent' ? 'rating' : 'recent'));
  }, []);

  const renderItem = useCallback(
    ({ item }: ListRenderItemInfo<ReviewsListItem>) => {
      if (item.kind === 'filters') {
        return (
          <ReviewsFilterBar
            selectedRating={selectedRating}
            sortMode={sortMode}
            onSelectRating={setSelectedRating}
            onToggleSort={handleToggleSort}
          />
        );
      }

      return <ReviewCard review={item.review} />;
    },
    [handleToggleSort, selectedRating, sortMode],
  );

  const keyExtractor = useCallback((item: ReviewsListItem) => {
    return item.kind === 'filters' ? 'filters' : item.review.id;
  }, []);

  if (!parkingId) {
    return <MissingParkingState onBack={() => router.back()} />;
  }

  if (!summary) {
    return null;
  }

  return (
    <View
      testID="parking-reviews-screen"
      className="flex-1"
      style={{ backgroundColor: REVIEWS_BACKGROUND }}
    >
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style="light" />
      <ReviewsTopBar topInset={insets.top} onBack={() => router.back()} />

      <FlatList
        testID="parking-reviews-list"
        data={listData}
        keyExtractor={keyExtractor}
        renderItem={renderItem}
        ListHeaderComponent={
          <ReviewsHeader
            average={averageRating}
            count={reviewCount}
            distribution={distribution}
            summary={summary}
          />
        }
        ListFooterComponent={
          <ReviewsFooter
            errorMessage={reviewsErrorMessage}
            hasVisibleReviews={visibleReviews.length > 0}
            isLoading={isReviewsLoading || isDetailLoading}
            selectedRating={selectedRating}
            onRetry={handleRetryReviews}
          />
        }
        stickyHeaderIndices={[1]}
        contentContainerStyle={{
          paddingBottom: Math.max(insets.bottom, 24),
          width: screenWidth,
        }}
        onEndReached={handleEndReached}
        onEndReachedThreshold={0.25}
        showsVerticalScrollIndicator={false}
        bounces={false}
      />
    </View>
  );
}
