import { Feather } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import type { ReactNode } from 'react';
import { ActivityIndicator, Pressable, ScrollView, Text, View } from 'react-native';

import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { FALLBACK_PARKING_IMAGE } from '@/constants/parking-detail';
import { STAR_FILTERS } from '@/constants/parking-reviews';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { ParkingReview } from '@/services/parking';
import { formatReviewCount, getAvatarColor, getInitials } from '@/utils/parking-reviews';

import type { ParkingReviewSummary, RatingDistributionItem, SortMode } from './types';

export function ReviewsTopBar({ onBack, topInset }: { onBack: () => void; topInset: number }) {
  const { theme } = useParklyTheme();

  return (
    <View
      className="border-b px-4"
      style={{
        height: topInset + 56,
        paddingTop: topInset,
        backgroundColor: theme.background,
        borderBottomColor: theme.surfaceBorder,
      }}
    >
      <View className="h-14 flex-row items-center justify-center">
        <Pressable
          testID="parking-reviews-back-button"
          className="absolute left-0 size-10 items-center justify-center rounded-full"
          style={({ pressed }) => ({ opacity: pressed ? 0.65 : 1 })}
          onPress={onBack}
        >
          <Feather name="arrow-left" size={22} color={theme.textPrimary} />
        </Pressable>
        <Text className="text-[18px] font-bold" style={{ color: theme.textPrimary }}>
          Reviews
        </Text>
      </View>
    </View>
  );
}

function SpotSummaryStrip({ summary }: { summary: ParkingReviewSummary }) {
  const { theme } = useParklyTheme();

  return (
    <View
      testID="parking-reviews-spot-summary"
      className="flex-row items-center border-b px-4 py-3"
      style={{ borderBottomColor: theme.surfaceBorder }}
    >
      <Image
        source={summary.photoUrl ? { uri: summary.photoUrl } : FALLBACK_PARKING_IMAGE}
        contentFit="cover"
        style={{
          width: 48,
          height: 48,
          borderRadius: 24,
          borderWidth: 1,
          borderColor: theme.surfaceBorder,
          backgroundColor: theme.surface,
        }}
      />
      <View className="ml-4 flex-1">
        <Text
          testID="parking-reviews-spot-title"
          numberOfLines={1}
          className="text-[16px] font-bold leading-5"
          style={{ color: theme.textPrimary }}
        >
          {summary.title}
        </Text>
        <Text
          numberOfLines={1}
          className="mt-0.5 text-[12px] leading-4"
          style={{ color: theme.textSecondary }}
        >
          {summary.addressShort}
        </Text>
      </View>
    </View>
  );
}

function StarsRow({ rating, size = 13, gap = 4 }: { rating: number; size?: number; gap?: number }) {
  const { theme } = useParklyTheme();
  const filledCount = Math.round(rating);

  return (
    <View className="flex-row items-center">
      {Array.from({ length: 5 }).map((_, index) => (
        <View key={index} style={{ marginRight: index === 4 ? 0 : gap }}>
          <Feather
            name="star"
            size={size}
            color={index < filledCount ? theme.accent : theme.textSecondary}
          />
        </View>
      ))}
    </View>
  );
}

function RatingDashboard({
  average,
  count,
  distribution,
}: {
  average: number;
  count: number;
  distribution: RatingDistributionItem[];
}) {
  const { theme } = useParklyTheme();
  const distributionTotal = distribution.reduce((total, item) => total + item.count, 0);

  return (
    <View testID="parking-reviews-rating-dashboard" className="flex-row items-center px-6 py-6">
      <View className="w-[98px] items-center">
        <Text
          testID="parking-reviews-average-rating"
          className="text-[60px] font-bold leading-[62px]"
          style={{
            color: theme.accent,
            shadowColor: theme.accent,
            shadowOffset: { width: 0, height: 0 },
            shadowOpacity: 0.28,
            shadowRadius: 8,
          }}
        >
          {average.toFixed(1)}
        </Text>
        <View className="mt-1">
          <StarsRow rating={average} size={14} gap={2} />
        </View>
        <Text className="mt-2 text-[12px] leading-4" style={{ color: theme.textSecondary }}>
          {formatReviewCount(count)}
        </Text>
      </View>

      <View className="ml-6 flex-1">
        {distribution.map((item) => {
          const progress = distributionTotal > 0 ? item.count / distributionTotal : 0;
          const displayProgress = progress > 0 ? Math.max(0.03, progress) : 0;

          return (
            <View key={item.stars} className="mb-1.5 flex-row items-center">
              <Text
                className="w-4 text-right text-[12px] font-medium"
                style={{ color: theme.textPrimary }}
              >
                {item.stars}
              </Text>
              <View
                className="ml-3 h-[6px] flex-1 overflow-hidden rounded-full"
                style={{ backgroundColor: theme.inputBorder }}
              >
                <View
                  className="h-full rounded-full"
                  style={{
                    width: `${displayProgress * 100}%`,
                    backgroundColor: theme.accent,
                    shadowColor: theme.accent,
                    shadowOffset: { width: 0, height: 0 },
                    shadowOpacity: 0.5,
                    shadowRadius: 4,
                  }}
                />
              </View>
            </View>
          );
        })}
      </View>
    </View>
  );
}

export function ReviewsHeader({
  average,
  count,
  distribution,
  summary,
}: {
  average: number;
  count: number;
  distribution: RatingDistributionItem[];
  summary: ParkingReviewSummary;
}) {
  return (
    <View>
      <SpotSummaryStrip summary={summary} />
      <RatingDashboard average={average} count={count} distribution={distribution} />
    </View>
  );
}

function FilterChip({
  active,
  children,
  onPress,
  testID,
}: {
  active: boolean;
  children: ReactNode;
  onPress: () => void;
  testID?: string;
}) {
  const { theme } = useParklyTheme();

  return (
    <Pressable
      testID={testID}
      className="mr-2 h-[34px] flex-row items-center justify-center rounded-full border px-4"
      style={({ pressed }) => ({
        backgroundColor: active ? theme.accent : theme.inputBackground,
        borderColor: active ? theme.accent : theme.inputBorder,
        borderWidth: 1,
        opacity: pressed ? 0.72 : 1,
        shadowColor: active ? theme.accent : 'transparent',
        shadowOffset: { width: 0, height: 0 },
        shadowOpacity: active ? 0.4 : 0,
        shadowRadius: 10,
      })}
      onPress={onPress}
    >
      {children}
    </Pressable>
  );
}

export function ReviewsFilterBar({
  selectedRating,
  sortMode,
  onSelectRating,
  onToggleSort,
}: {
  selectedRating: number | null;
  sortMode: SortMode;
  onSelectRating: (rating: number | null) => void;
  onToggleSort: () => void;
}) {
  const { theme } = useParklyTheme();

  return (
    <View
      testID="parking-reviews-filter-bar"
      className="border-b pb-2 pt-1"
      style={{ backgroundColor: theme.background, borderBottomColor: theme.surfaceBorder }}
    >
      <ScrollView
        horizontal
        showsHorizontalScrollIndicator={false}
        contentContainerStyle={{ alignItems: 'center', paddingHorizontal: 16, paddingVertical: 4 }}
      >
        <Pressable
          testID="parking-reviews-sort-button"
          className="mr-4 h-[34px] flex-row items-center rounded-full border px-4"
          style={({ pressed }) => ({
            backgroundColor: theme.inputBackground,
            borderColor: theme.inputBorder,
            opacity: pressed ? 0.72 : 1,
          })}
          onPress={onToggleSort}
        >
          <Text className="text-[14px] font-semibold" style={{ color: theme.textPrimary }}>
            Sort: {sortMode === 'recent' ? 'Recent' : 'Top'}
          </Text>
          <Feather
            name="chevron-down"
            size={14}
            color={theme.textPrimary}
            style={{ marginLeft: 6 }}
          />
        </Pressable>

        <FilterChip
          testID="parking-reviews-filter-all"
          active={selectedRating == null}
          onPress={() => onSelectRating(null)}
        >
          <Text
            className="text-[14px] font-bold"
            style={{ color: selectedRating == null ? theme.accentText : theme.textPrimary }}
          >
            All
          </Text>
        </FilterChip>

        {STAR_FILTERS.map((rating) => (
          <FilterChip
            key={rating}
            testID={`parking-reviews-filter-${rating}`}
            active={selectedRating === rating}
            onPress={() => onSelectRating(rating)}
          >
            <Text
              className="text-[14px] font-semibold"
              style={{ color: selectedRating === rating ? theme.accentText : theme.textPrimary }}
            >
              {rating}
            </Text>
            <Feather
              name="star"
              size={11}
              color={selectedRating === rating ? theme.accentText : theme.textPrimary}
              style={{ marginLeft: 5 }}
            />
          </FilterChip>
        ))}
      </ScrollView>
    </View>
  );
}

function ReviewAvatar({ review }: { review: ParkingReview }) {
  const { theme } = useParklyTheme();

  if (review.author.avatarUrl) {
    return (
      <Image
        source={{ uri: review.author.avatarUrl }}
        contentFit="cover"
        style={{
          width: 40,
          height: 40,
          borderRadius: 20,
          borderWidth: 1,
          borderColor: theme.surfaceBorder,
          backgroundColor: theme.inputBackground,
        }}
      />
    );
  }

  return (
    <View
      className="size-10 items-center justify-center rounded-full border"
      style={{
        backgroundColor: getAvatarColor(review.author.name),
        borderColor: theme.surfaceBorder,
      }}
    >
      <Text className="text-[13px] font-bold text-[#102014]">
        {getInitials(review.author.name)}
      </Text>
    </View>
  );
}

export function ReviewCard({ review }: { review: ParkingReview }) {
  const { theme } = useParklyTheme();

  return (
    <View
      testID={`parking-review-card-${review.id}`}
      className="border-b px-4 py-5"
      style={{ borderBottomColor: theme.surfaceBorder }}
    >
      <View className="flex-row items-center">
        <ReviewAvatar review={review} />
        <View className="ml-3 flex-1">
          <View className="flex-row flex-wrap items-center">
            <Text className="text-[14px] font-bold leading-5" style={{ color: theme.textPrimary }}>
              {review.author.name}
            </Text>
          </View>
          <Text className="text-[12px] leading-4" style={{ color: theme.textSecondary }}>
            {review.relativeTimeLabel}
          </Text>
        </View>
      </View>

      <View className="mt-3">
        <StarsRow rating={review.rating} />
      </View>

      <Text className="mt-3 text-[14px] leading-[23px]" style={{ color: theme.textSecondary }}>
        {review.comment}
      </Text>

      {!!review.tags.length && (
        <View className="mt-4 flex-row flex-wrap">
          {review.tags.map((tag) => (
            <View
              key={`${review.id}-${tag}`}
              className="mb-2 mr-2 rounded-full border px-3 py-1"
              style={{ backgroundColor: theme.inputBackground, borderColor: theme.inputBorder }}
            >
              <Text className="text-[12px] font-medium" style={{ color: theme.textSecondary }}>
                {tag}
              </Text>
            </View>
          ))}
        </View>
      )}
    </View>
  );
}

export function ReviewsFooter({
  errorMessage,
  hasVisibleReviews,
  isLoading,
  onRetry,
  selectedRating,
}: {
  errorMessage: string | null;
  hasVisibleReviews: boolean;
  isLoading: boolean;
  onRetry: () => void;
  selectedRating: number | null;
}) {
  const { theme } = useParklyTheme();

  if (isLoading && !hasVisibleReviews) {
    return (
      <View testID="parking-reviews-loading" className="items-center px-6 py-10">
        <ActivityIndicator color={theme.accent} />
        <Text className="mt-3 text-[14px]" style={{ color: theme.textSecondary }}>
          Loading reviews...
        </Text>
      </View>
    );
  }

  if (errorMessage && !hasVisibleReviews) {
    return (
      <View className="px-6 py-10">
        <InlineErrorBanner
          testID="parking-reviews-error"
          title="Unable to load reviews"
          message={errorMessage}
          actionLabel="Try again"
          actionTestID="parking-reviews-retry-button"
          onAction={onRetry}
        />
      </View>
    );
  }

  if (!hasVisibleReviews) {
    return (
      <View testID="parking-reviews-empty" className="items-center px-6 py-10">
        <Text className="text-center text-[18px] font-bold" style={{ color: theme.textPrimary }}>
          {selectedRating ? `No ${selectedRating}-star reviews yet` : 'No reviews yet'}
        </Text>
        <Text
          className="mt-2 text-center text-[14px] leading-6"
          style={{ color: theme.textSecondary }}
        >
          Reviews from completed bookings will appear here.
        </Text>
      </View>
    );
  }

  if (isLoading) {
    return (
      <View className="items-center px-6 py-6">
        <ActivityIndicator color={theme.accent} />
      </View>
    );
  }

  return <View className="h-8" />;
}

export function MissingParkingState({
  message = 'Parking ID is missing.',
  onBack,
  title = 'Reviews unavailable',
}: {
  message?: string;
  onBack: () => void;
  title?: string;
}) {
  const { theme } = useParklyTheme();

  return (
    <View
      testID="parking-reviews-missing-id"
      className="flex-1 items-center justify-center px-6"
      style={{ backgroundColor: theme.background }}
    >
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style={theme.statusBarStyle} />
      <Text className="text-center text-[22px] font-bold" style={{ color: theme.textPrimary }}>
        {title}
      </Text>
      <Text
        className="mt-3 text-center text-[14px] leading-6"
        style={{ color: theme.textSecondary }}
      >
        {message}
      </Text>
      <Pressable
        className="mt-6 rounded-full px-5 py-3"
        style={({ pressed }) => ({ backgroundColor: theme.accent, opacity: pressed ? 0.72 : 1 })}
        onPress={onBack}
      >
        <Text className="text-[14px] font-bold" style={{ color: theme.accentText }}>
          Go back
        </Text>
      </Pressable>
    </View>
  );
}
