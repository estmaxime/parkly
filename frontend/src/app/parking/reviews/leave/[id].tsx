import { Feather } from '@expo/vector-icons';
import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useState } from 'react';
import {
  ActivityIndicator,
  Alert,
  KeyboardAvoidingView,
  Platform,
  Pressable,
  ScrollView,
  Text,
  TextInput,
  TouchableOpacity,
  View,
} from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { ParkingCoverPhotoImage } from '@/components/parking/parking-cover-photo-image';
import { config } from '@/config/env';
import {
  REVIEWS_BACKGROUND,
  REVIEWS_BORDER,
  REVIEWS_INPUT,
  REVIEWS_SURFACE,
} from '@/constants/parking-reviews';
import { ParklyTheme } from '@/constants/theme';
import { useBookingDetails } from '@/hooks/use-booking-details';
import { markBookingReviewed } from '@/services/bookings/review-state';
import { createReview } from '@/services/parking';
import { useAppSelector } from '@/store/hooks';
import { selectHasReviewedBooking } from '@/store/slices/booking-review-slice';
import { normalizeError } from '@/utils/error';
import { readDetailRouteStringParam } from '@/utils/parking-detail';

const MAX_CHARS = 500;
const FALLBACK_REVIEW_TITLE = 'Parking spot';
const RATING_REQUIRED_MESSAGE = 'Please select at least one star before submitting your review.';

const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

function isUUID(value: string): boolean {
  return UUID_RE.test(value);
}

function formatReviewBookingWindow(startIso: string, endIso: string): string | null {
  const start = new Date(startIso);
  const end = new Date(endIso);

  if (!Number.isFinite(start.getTime()) || !Number.isFinite(end.getTime())) {
    return null;
  }

  const formatDate = (value: Date) =>
    value.toLocaleDateString('en-US', {
      month: 'short',
      day: 'numeric',
    });
  const formatTime = (value: Date) =>
    value.toLocaleTimeString('en-US', {
      hour: 'numeric',
      minute: '2-digit',
      hour12: true,
    });
  const isSameDay =
    start.getFullYear() === end.getFullYear() &&
    start.getMonth() === end.getMonth() &&
    start.getDate() === end.getDate();

  if (isSameDay) {
    return `${formatDate(start)}, ${formatTime(start)} - ${formatTime(end)}`;
  }

  return `${formatDate(start)}, ${formatTime(start)} - ${formatDate(end)}, ${formatTime(end)}`;
}

function resolveReviewTitle(
  routeTitle: string | null,
  bookingTitle: string | null | undefined,
): string {
  if (bookingTitle && bookingTitle !== FALLBACK_REVIEW_TITLE) {
    return bookingTitle;
  }

  return routeTitle ?? FALLBACK_REVIEW_TITLE;
}

/* istanbul ignore next -- React Native owns platform keyboard behavior. */
function getKeyboardAvoidingBehavior() {
  return Platform.OS === 'ios' ? 'padding' : 'height';
}

const RATING_LABELS: Record<number, string> = {
  1: 'Poor',
  2: 'Fair',
  3: 'Good',
  4: 'Great',
  5: 'Excellent',
};

type PerkKey = 'easyAccess' | 'safe' | 'accurateListing' | 'greatHost' | 'clean';

const PERKS: { key: PerkKey; label: string }[] = [
  { key: 'easyAccess', label: 'Easy access' },
  { key: 'safe', label: 'Safe' },
  { key: 'accurateListing', label: 'Accurate listing' },
  { key: 'greatHost', label: 'Great host' },
  { key: 'clean', label: 'Clean' },
];

type LeaveReviewRouteParams = {
  bookingId?: string | string[];
  id?: string | string[];
  title?: string | string[];
  photoUrl?: string | string[];
};

export default function LeaveReviewRoute() {
  const insets = useSafeAreaInsets();
  const router = useRouter();
  const params = useLocalSearchParams<LeaveReviewRouteParams>();

  const parkingId = readDetailRouteStringParam(params.id);
  const bookingId = readDetailRouteStringParam(params.bookingId);
  const routeTitle = readDetailRouteStringParam(params.title);
  const routePhotoUrl = readDetailRouteStringParam(params.photoUrl);
  const hasLocallyReviewedBooking = useAppSelector((state) =>
    selectHasReviewedBooking(state, bookingId),
  );
  const { detail: bookingDetail, isLoading: isBookingLoading } = useBookingDetails(bookingId);
  const hasExistingReview = hasLocallyReviewedBooking || bookingDetail?.hasUserReview === true;
  const title = resolveReviewTitle(routeTitle, bookingDetail?.parkingTitle);
  const photoSource = routePhotoUrl || bookingDetail?.thumbnailUrl || null;
  const bookingWindow = bookingDetail
    ? formatReviewBookingWindow(bookingDetail.startTime, bookingDetail.endTime)
    : null;

  const [rating, setRating] = useState(0);
  const [perks, setPerks] = useState<Record<PerkKey, boolean>>({
    easyAccess: false,
    safe: false,
    accurateListing: false,
    greatHost: false,
    clean: false,
  });
  const [reviewText, setReviewText] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [submitError, setSubmitError] = useState<string | null>(null);
  const isRatingError = submitError === RATING_REQUIRED_MESSAGE;

  const togglePerk = useCallback((key: PerkKey) => {
    setPerks((prev) => ({ ...prev, [key]: !prev[key] }));
  }, []);

  const handleSelectRating = useCallback((nextRating: number) => {
    setRating(nextRating);
    setSubmitError(null);
  }, []);

  const handleSubmit = useCallback(async () => {
    /* istanbul ignore next -- the submit control is hidden or disabled before this guard can fail. */
    if (!parkingId || isSubmitting) return;

    if (rating === 0) {
      setSubmitError(RATING_REQUIRED_MESSAGE);
      Alert.alert('Rating required', RATING_REQUIRED_MESSAGE);
      return;
    }

    /* istanbul ignore next -- the submit control is disabled once an existing review is known. */
    if (hasExistingReview) {
      setSubmitError('You already submitted a review for this booking.');
      return;
    }

    const allowMockReview =
      config.EXPO_PUBLIC_API_MODE === 'mock' || config.EXPO_PUBLIC_PARKING_MODE === 'mock';

    if (!isUUID(parkingId) && !allowMockReview) {
      setSubmitError(
        'This parking spot cannot be reviewed yet — it may be a demo listing. Please try a real parking spot.',
      );
      return;
    }

    setIsSubmitting(true);
    setSubmitError(null);

    try {
      await createReview({
        parkingId,
        rating,
        reviewText: reviewText.trim() || undefined,
        easyAccess: perks.easyAccess,
        safe: perks.safe,
        accurateListing: perks.accurateListing,
        greatHost: perks.greatHost,
        clean: perks.clean,
      });
      if (bookingId) {
        markBookingReviewed(bookingId);
      }
      router.back();
    } catch (err) {
      setSubmitError(normalizeError(err).message);
    } finally {
      setIsSubmitting(false);
    }
  }, [bookingId, hasExistingReview, isSubmitting, parkingId, perks, rating, reviewText, router]);

  if (!parkingId) {
    return (
      <View
        className="flex-1 items-center justify-center px-6"
        style={{ backgroundColor: REVIEWS_BACKGROUND }}
      >
        <Stack.Screen options={{ headerShown: false }} />
        <StatusBar style="light" />
        <Text className="text-center text-[18px] font-bold text-white">Parking not found</Text>
        <Pressable
          className="mt-5 rounded-full px-5 py-3"
          style={{ backgroundColor: ParklyTheme.accent }}
          onPress={() => router.back()}
        >
          <Text className="text-[14px] font-bold" style={{ color: ParklyTheme.accentText }}>
            Go back
          </Text>
        </Pressable>
      </View>
    );
  }

  const canSubmit = !isSubmitting && !hasExistingReview;
  const isSubmitReady = rating > 0 && canSubmit;
  const charCount = reviewText.length;

  return (
    <View className="flex-1" style={{ backgroundColor: REVIEWS_BACKGROUND }}>
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style="light" />

      {/* Top bar */}
      <View
        className="border-b px-4"
        style={{
          height: insets.top + 56,
          paddingTop: insets.top,
          backgroundColor: REVIEWS_BACKGROUND,
          borderBottomColor: REVIEWS_BORDER,
        }}
      >
        <View className="h-14 flex-row items-center justify-center">
          <Pressable
            testID="leave-review-back-button"
            className="absolute left-0 size-10 items-center justify-center rounded-full"
            onPress={() => router.back()}
          >
            <Feather name="arrow-left" size={22} color="#ffffff" />
          </Pressable>
          <Text className="text-[18px] font-bold text-white">Leave a Review</Text>
        </View>
      </View>

      {/* Scrollable content + sticky footer together */}
      <KeyboardAvoidingView className="flex-1" behavior={getKeyboardAvoidingBehavior()}>
        <ScrollView
          showsVerticalScrollIndicator={false}
          contentContainerStyle={{
            paddingBottom: 24,
            paddingTop: 24,
          }}
          keyboardShouldPersistTaps="handled"
        >
          {/* Context card */}
          <View
            className="mx-4 flex-row items-center rounded-2xl border p-4"
            style={{ backgroundColor: REVIEWS_SURFACE, borderColor: REVIEWS_BORDER }}
          >
            <ParkingCoverPhotoImage
              photoId={photoSource}
              style={{
                width: 52,
                height: 52,
                borderRadius: 12,
                borderWidth: 1,
                borderColor: REVIEWS_BORDER,
                backgroundColor: REVIEWS_INPUT,
              }}
            />
            <View className="ml-4 flex-1">
              <Text numberOfLines={2} className="text-[15px] font-bold leading-5 text-white">
                {title}
              </Text>
              {bookingWindow ? (
                <View className="mt-2 flex-row items-center">
                  <Feather name="clock" size={14} color={ParklyTheme.accent} />
                  <Text
                    numberOfLines={1}
                    className="ml-2 text-[13px] font-semibold"
                    style={{ color: ParklyTheme.accent }}
                  >
                    {bookingWindow}
                  </Text>
                </View>
              ) : isBookingLoading && bookingId ? (
                <View className="mt-2 flex-row items-center">
                  <ActivityIndicator size="small" color={ParklyTheme.accent} />
                  <Text className="ml-2 text-[13px]" style={{ color: ParklyTheme.textSecondary }}>
                    Loading booking details...
                  </Text>
                </View>
              ) : null}
            </View>
          </View>

          {/* Star rating */}
          <View className="mt-8 items-center px-6">
            <Text className="mb-4 text-[15px] font-semibold text-white">
              How would you rate it?
            </Text>
            <View className="flex-row items-center" style={{ gap: 12 }}>
              {[1, 2, 3, 4, 5].map((star) => (
                <Pressable
                  key={star}
                  testID={`leave-review-star-${star}`}
                  accessibilityRole="button"
                  accessibilityLabel={`${star} star${star > 1 ? 's' : ''}`}
                  hitSlop={8}
                  onPress={() => handleSelectRating(star)}
                >
                  <Feather
                    name="star"
                    size={38}
                    color={star <= rating ? ParklyTheme.accent : REVIEWS_BORDER}
                    style={
                      star <= rating
                        ? {
                            shadowColor: ParklyTheme.accent,
                            shadowOffset: { width: 0, height: 0 },
                            shadowOpacity: 0.55,
                            shadowRadius: 6,
                          }
                        : undefined
                    }
                  />
                </Pressable>
              ))}
            </View>
            {rating > 0 && (
              <Text
                className="mt-3 text-[14px] font-semibold"
                style={{ color: ParklyTheme.accent }}
              >
                {RATING_LABELS[rating]}
              </Text>
            )}
            {isRatingError ? (
              <Text className="mt-3 text-[13px] leading-5" style={{ color: '#f87171' }}>
                {RATING_REQUIRED_MESSAGE}
              </Text>
            ) : null}
          </View>

          {/* Perk chips */}
          <View className="mt-8 px-4">
            <Text className="mb-3 text-[15px] font-semibold text-white">What did you like?</Text>
            <View className="flex-row flex-wrap" style={{ gap: 8 }}>
              {PERKS.map(({ key, label }) => {
                const active = perks[key];
                return (
                  <Pressable
                    key={key}
                    testID={`leave-review-perk-${key}`}
                    accessibilityRole="button"
                    accessibilityState={{ selected: active }}
                    onPress={() => togglePerk(key)}
                  >
                    <View
                      className="rounded-full border px-4 py-2"
                      style={{
                        backgroundColor: active ? ParklyTheme.accent : 'transparent',
                        borderColor: active ? ParklyTheme.accent : REVIEWS_BORDER,
                        shadowColor: active ? ParklyTheme.accent : 'transparent',
                        shadowOffset: { width: 0, height: 0 },
                        shadowOpacity: active ? 0.4 : 0,
                        shadowRadius: 8,
                      }}
                    >
                      <Text
                        className="text-[14px] font-medium"
                        style={{ color: active ? ParklyTheme.accentText : '#ffffff' }}
                      >
                        {label}
                      </Text>
                    </View>
                  </Pressable>
                );
              })}
            </View>
          </View>

          {/* Text input */}
          <View className="mt-8 px-4">
            <View className="mb-3 flex-row items-center justify-between">
              <Text className="text-[15px] font-semibold text-white">Share your experience</Text>
              <Text
                className="text-[12px]"
                style={{
                  color: ParklyTheme.textSecondary,
                }}
              >
                {charCount}/{MAX_CHARS}
              </Text>
            </View>
            <TextInput
              testID="leave-review-text-input"
              value={reviewText}
              onChangeText={(text) => {
                if (text.length <= MAX_CHARS) {
                  setReviewText(text);
                }
              }}
              placeholder="Tell others about your parking experience..."
              placeholderTextColor={ParklyTheme.textSecondary}
              multiline
              numberOfLines={5}
              textAlignVertical="top"
              style={{
                backgroundColor: REVIEWS_INPUT,
                borderRadius: 16,
                borderWidth: 1,
                borderColor: REVIEWS_BORDER,
                color: '#ffffff',
                fontSize: 14,
                lineHeight: 22,
                minHeight: 120,
                paddingHorizontal: 16,
                paddingVertical: 14,
              }}
            />
          </View>

          {/* Privacy note */}
          <View className="mt-4 flex-row items-start px-4">
            <Feather
              name="info"
              size={13}
              color={ParklyTheme.textSecondary}
              style={{ marginTop: 1 }}
            />
            <Text
              className="ml-2 flex-1 text-[12px] leading-5"
              style={{ color: ParklyTheme.textSecondary }}
            >
              Your review may be visible to the parking host and other users. Only submit reviews
              for bookings you have completed.
            </Text>
          </View>

          {/* Review state / error */}
          {hasExistingReview ? (
            <View
              className="mx-4 mt-4 rounded-xl border px-4 py-3"
              style={{
                backgroundColor: 'rgba(255,255,255,0.06)',
                borderColor: REVIEWS_BORDER,
              }}
            >
              <Text className="text-[13px] leading-5" style={{ color: ParklyTheme.textSecondary }}>
                You already submitted a review for this booking.
              </Text>
            </View>
          ) : submitError && !isRatingError ? (
            <View
              className="mx-4 mt-4 rounded-xl border px-4 py-3"
              style={{
                backgroundColor: 'rgba(239,68,68,0.1)',
                borderColor: 'rgba(239,68,68,0.3)',
              }}
            >
              <Text className="text-[13px] leading-5" style={{ color: '#f87171' }}>
                {submitError}
              </Text>
            </View>
          ) : null}
        </ScrollView>

        {/* Sticky submit button — sibling of ScrollView, inside KAV so it lifts with keyboard */}
        <View
          className="border-t px-5"
          style={{
            backgroundColor: REVIEWS_BACKGROUND,
            borderTopColor: REVIEWS_BORDER,
            paddingBottom: Math.max(insets.bottom, 16),
            paddingTop: 12,
          }}
        >
          <TouchableOpacity
            testID="leave-review-submit-button"
            accessibilityRole="button"
            activeOpacity={canSubmit ? 0.75 : 1}
            disabled={!canSubmit}
            className="items-center justify-center rounded-full py-4"
            style={{ backgroundColor: isSubmitReady ? ParklyTheme.accent : REVIEWS_SURFACE }}
            onPress={() => void handleSubmit()}
          >
            {isSubmitting ? (
              <ActivityIndicator color={ParklyTheme.accentText} />
            ) : (
              <Text
                className="text-base font-bold"
                style={{
                  color: isSubmitReady ? ParklyTheme.accentText : ParklyTheme.textSecondary,
                }}
              >
                Submit Review
              </Text>
            )}
          </TouchableOpacity>
        </View>
      </KeyboardAvoidingView>
    </View>
  );
}
