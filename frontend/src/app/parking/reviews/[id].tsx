import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useMemo } from 'react';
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
import type { ReviewRouteParams, ReviewsListItem } from '@/components/parking-reviews/types';
import { useDevice } from '@/hooks/use-device';
import { useParkingReviews } from '@/hooks/use-parking-reviews';
import { useParkingSpotDetail } from '@/hooks/use-parking-spot-detail';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { readDetailRouteStringParam } from '@/utils/parking-detail';
import { buildFallbackSummary, buildSummary } from '@/utils/parking-reviews';

export default function ParkingReviewsRoute() {
  const insets = useSafeAreaInsets();
  const router = useRouter();
  const { screenWidth } = useDevice();
  const { theme } = useParklyTheme();
  const params = useLocalSearchParams<ReviewRouteParams>();
  const parkingId = readDetailRouteStringParam(params.id);
  const fallbackTitle = readDetailRouteStringParam(params.title);
  const { detail, isLoading: isDetailLoading } = useParkingSpotDetail(parkingId);
  const {
    listData,
    visibleReviews,
    distribution,
    averageRating: reviewsAverageRating,
    reviewCount: loadedReviewCount,
    selectedRating,
    setSelectedRating,
    sortMode,
    toggleSort,
    isLoading: isReviewsLoading,
    errorMessage: reviewsErrorMessage,
    loadMore,
    retry: retryReviews,
  } = useParkingReviews(parkingId);

  const fallbackSummary = useMemo(
    () => (parkingId ? buildFallbackSummary(parkingId, fallbackTitle) : null),
    [fallbackTitle, parkingId],
  );
  const summary = useMemo(
    () => (fallbackSummary ? buildSummary(detail, fallbackSummary) : null),
    [detail, fallbackSummary],
  );
  const averageRating = reviewsAverageRating ?? summary?.ratingAvg ?? 0;
  const reviewCount = Math.max(summary?.ratingCount ?? 0, loadedReviewCount);

  const renderItem = useCallback(
    ({ item }: ListRenderItemInfo<ReviewsListItem>) => {
      if (item.kind === 'filters') {
        return (
          <ReviewsFilterBar
            selectedRating={selectedRating}
            sortMode={sortMode}
            onSelectRating={setSelectedRating}
            onToggleSort={toggleSort}
          />
        );
      }

      return <ReviewCard review={item.review} />;
    },
    [selectedRating, setSelectedRating, sortMode, toggleSort],
  );

  const keyExtractor = useCallback((item: ReviewsListItem) => {
    return item.kind === 'filters' ? 'filters' : item.review.id;
  }, []);

  if (!parkingId) {
    return <MissingParkingState onBack={() => router.back()} />;
  }

  /* istanbul ignore next -- buildFallbackSummary always provides a summary when parkingId exists. */
  if (!summary) {
    return (
      <MissingParkingState
        title="Unable to load reviews"
        message="Parking review data is unavailable right now."
        onBack={() => router.back()}
      />
    );
  }

  return (
    <View
      testID="parking-reviews-screen"
      className="flex-1"
      style={{ backgroundColor: theme.background }}
    >
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style={theme.statusBarStyle} />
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
            onRetry={retryReviews}
          />
        }
        stickyHeaderIndices={[1]}
        contentContainerStyle={{
          paddingBottom: Math.max(insets.bottom, 24),
          width: screenWidth,
        }}
        onEndReached={loadMore}
        onEndReachedThreshold={0.25}
        showsVerticalScrollIndicator={false}
        bounces={false}
      />
    </View>
  );
}
