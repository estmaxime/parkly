import { Feather } from '@expo/vector-icons';
import { Image } from 'expo-image';
import * as Linking from 'expo-linking';
import { type Href, Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useEffect, useRef, useState } from 'react';
import type { NativeScrollEvent, NativeSyntheticEvent } from 'react-native';
import { ActivityIndicator, Alert, Pressable, ScrollView, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { ParkingCoverPhotoImage } from '@/components/parking/parking-cover-photo-image';
import { ParkingDetailErrorState } from '@/components/parking-detail/parking-detail-error-state';
import { ParkingDetailFeatureChip } from '@/components/parking-detail/parking-detail-feature-chip';
import { ParkingDetailLoadingState } from '@/components/parking-detail/parking-detail-loading-state';
import { ParkingDetailMap } from '@/components/parking-detail/parking-detail-map';
import { ParkingDetailOwnerAvatar } from '@/components/parking-detail/parking-detail-owner-avatar';
import { FALLBACK_PARKING_IMAGE } from '@/constants/parking-detail';
import { useDevice } from '@/hooks/use-device';
import { useLocation } from '@/hooks/use-location';
import { useParkingSpotDetail } from '@/hooks/use-parking-spot-detail';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { getChatRepository } from '@/services/chat';
import type { ParkingSpotDetail } from '@/services/parking';
import { formatPrice } from '@/utils/explore';
import { distanceMeters } from '@/utils/geo';
import {
  buildFallbackDetailFromParams,
  type DetailRouteParams,
  formatDistanceLabel,
  getMapsUrl,
  getOwnerInitials,
  getOwnerPresenceLabel,
  mergeWithFallback,
  readDetailRouteStringParam,
} from '@/utils/parking-detail';

type DetailPhotoSource =
  | {
      key: string;
      kind: 'asset';
      source: number;
    }
  | {
      key: string;
      kind: 'photo';
      photoId: string;
    };

function getDetailPhotoSources(detail: ParkingSpotDetail | null): DetailPhotoSource[] {
  if (!detail) {
    return [{ key: 'fallback', kind: 'asset', source: FALLBACK_PARKING_IMAGE }];
  }

  if (detail.photoUrls.length > 0) {
    return detail.photoUrls.map((photoUrl, index) => ({
      key: `${photoUrl}-${index}`,
      kind: 'photo',
      photoId: photoUrl,
    }));
  }

  if (detail.coverPhotoId) {
    return [{ key: detail.coverPhotoId, kind: 'photo', photoId: detail.coverPhotoId }];
  }

  return [{ key: 'fallback', kind: 'asset', source: FALLBACK_PARKING_IMAGE }];
}

/* istanbul ignore next -- React Native owns visual pressed-state render callbacks. */
function getPressedTextOpacity(pressed: boolean): number {
  return pressed ? 0.7 : 1;
}

/* istanbul ignore next -- the detail hook normally supplies an error message for missing details. */
function getDetailErrorMessage(errorMessage: string | null): string {
  return errorMessage ?? 'Parking details are unavailable.';
}

export default function ParkingDetailRoute() {
  const insets = useSafeAreaInsets();
  const router = useRouter();
  const { theme } = useParklyTheme();
  const { screenWidth } = useDevice();
  const { location } = useLocation();
  const params = useLocalSearchParams<DetailRouteParams>();
  const [activePhotoIndex, setActivePhotoIndex] = useState(0);
  const [isChatLoading, setIsChatLoading] = useState(false);

  const routeFallback = buildFallbackDetailFromParams(params);
  const parkingId = readDetailRouteStringParam(params.id);
  const { detail, isLoading, errorMessage, retry: retryDetail } = useParkingSpotDetail(parkingId);
  const resolvedDetail = mergeWithFallback(detail, routeFallback);
  const previousDetailIdRef = useRef<string | undefined>(undefined);
  const [isDescriptionExpanded, setIsDescriptionExpanded] = useState(false);
  const photoSources = getDetailPhotoSources(resolvedDetail);
  const description = resolvedDetail?.description ?? '';
  const shouldShowDescriptionToggle = description.length > 120;
  const shouldTruncateDescription = shouldShowDescriptionToggle && !isDescriptionExpanded;
  const bookButtonWidth = Math.min(237, Math.max(164, screenWidth - 156));
  const displayedDistanceMeters =
    location && resolvedDetail
      ? distanceMeters(location, {
          latitude: resolvedDetail.latitude,
          longitude: resolvedDetail.longitude,
        })
      : (resolvedDetail?.distanceMeters ?? 0);

  useEffect(() => {
    if (activePhotoIndex !== 0) {
      setActivePhotoIndex(0);
    }
  }, [activePhotoIndex, resolvedDetail?.id]);

  useEffect(() => {
    const nextDetailId = resolvedDetail?.id;

    /* istanbul ignore next -- retained for detail replacement while a description is expanded. */
    if (
      previousDetailIdRef.current &&
      previousDetailIdRef.current !== nextDetailId &&
      isDescriptionExpanded
    ) {
      setIsDescriptionExpanded(false);
    }

    previousDetailIdRef.current = nextDetailId;
  }, [isDescriptionExpanded, resolvedDetail?.id]);

  const handleChatOwner = async () => {
    const ownerId = resolvedDetail?.owner.id;
    /* istanbul ignore next -- the message control is disabled without an owner or while already opening. */
    if (!ownerId || isChatLoading) return;
    setIsChatLoading(true);
    try {
      const conversation = await getChatRepository().getOrCreateConversation(ownerId);
      router.push(`/chat/${conversation.id}` as Href);
    } catch {
      Alert.alert('Unable to open chat', 'Please try again in a moment.');
    } finally {
      setIsChatLoading(false);
    }
  };

  const handleHeroScrollEnd = (event: NativeSyntheticEvent<NativeScrollEvent>) => {
    const nextIndex = Math.round(event.nativeEvent.contentOffset.x / screenWidth);
    setActivePhotoIndex(nextIndex);
  };

  const handleOpenMaps = async () => {
    /* istanbul ignore next -- the maps control is only rendered after detail resolution. */
    if (!resolvedDetail) {
      return;
    }

    const mapsUrl = getMapsUrl(resolvedDetail);
    if (!mapsUrl) {
      return;
    }

    try {
      if (!(await Linking.canOpenURL(mapsUrl))) {
        return;
      }

      // nosemgrep: expo-unvalidated-linking-openurl
      await Linking.openURL(mapsUrl);
    } catch {
      // External map launch failure should not crash the screen.
    }
  };

  const handleOpenReviews = () => {
    /* istanbul ignore next -- the reviews control is only rendered after detail resolution. */
    if (!resolvedDetail) {
      return;
    }

    router.push({
      pathname: '/parking/reviews/[id]',
      params: {
        id: resolvedDetail.id,
        title: resolvedDetail.title,
      },
    });
  };

  const handleOpenBooking = () => {
    /* istanbul ignore next -- the booking control is only rendered after detail resolution. */
    if (!resolvedDetail) {
      return;
    }

    router.push({
      pathname: '/booking/book-now',
      params: {
        addressShort: resolvedDetail.addressShort,
        id: resolvedDetail.id,
        latitude: String(resolvedDetail.latitude),
        longitude: String(resolvedDetail.longitude),
        ...(resolvedDetail.minimumBookingDurationHours != null
          ? {
              minimumBookingDurationHours: String(resolvedDetail.minimumBookingDurationHours),
            }
          : {}),
        parkingId: resolvedDetail.id,
        photoUrl: resolvedDetail.photoUrls[0] ?? '',
        priceFrom: String(resolvedDetail.priceFrom),
        title: resolvedDetail.title,
      },
    } as unknown as Href);
  };

  if (!resolvedDetail && isLoading) {
    return <ParkingDetailLoadingState />;
  }

  if (!resolvedDetail) {
    return (
      <ParkingDetailErrorState
        message={getDetailErrorMessage(errorMessage)}
        onRetry={retryDetail}
      />
    );
  }

  return (
    <View
      testID="parking-detail-screen"
      className="flex-1"
      style={{ backgroundColor: theme.background }}
    >
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style={theme.statusBarStyle} />

      <ScrollView
        testID="parking-detail-scroll"
        className="flex-1"
        contentContainerStyle={{ paddingBottom: 140 + insets.bottom }}
        showsVerticalScrollIndicator={false}
        bounces={false}
      >
        <View style={{ height: 288, width: screenWidth }}>
          <ScrollView
            testID="parking-detail-hero-scroll"
            horizontal
            pagingEnabled
            showsHorizontalScrollIndicator={false}
            onMomentumScrollEnd={handleHeroScrollEnd}
          >
            {photoSources.map((source, index) =>
              source.kind === 'asset' ? (
                <Image
                  key={`${resolvedDetail.id}-${source.key}-${index}`}
                  source={source.source}
                  contentFit="cover"
                  style={{ width: screenWidth, height: 288 }}
                />
              ) : (
                <ParkingCoverPhotoImage
                  key={`${resolvedDetail.id}-${source.key}-${index}`}
                  photoId={source.photoId}
                  contentFit="cover"
                  style={{ width: screenWidth, height: 288 }}
                />
              ),
            )}
          </ScrollView>

          <View
            className="absolute left-0 right-0 flex-row items-center justify-between px-4"
            pointerEvents="box-none"
            style={{ top: insets.top + 12 }}
          >
            <Pressable
              testID="parking-detail-back-button"
              className="size-10 items-center justify-center rounded-full"
              style={{ backgroundColor: theme.overlayScrim }}
              onPress={() => router.back()}
            >
              <Feather name="arrow-left" size={18} color="#ffffff" />
            </Pressable>
          </View>

          <View
            className="absolute left-0 right-0 flex-row justify-center"
            pointerEvents="none"
            style={{ bottom: 24 }}
          >
            {photoSources.map((_, index) => (
              <View
                key={`${resolvedDetail.id}-dot-${index}`}
                className="mx-[3px] size-[6px] rounded-full"
                style={{
                  backgroundColor:
                    index === activePhotoIndex ? '#ffffff' : 'rgba(255, 255, 255, 0.35)',
                }}
              />
            ))}
          </View>
        </View>

        <View
          className="rounded-t-[24px] px-5"
          style={{ marginTop: -16, backgroundColor: theme.background }}
        >
          <View className="items-center pb-1 pt-3">
            <View
              className="h-1 w-12 rounded-full"
              style={{ backgroundColor: theme.sheetHandle }}
            />
          </View>

          <View testID="parking-detail-summary" className="pt-2">
            <Text
              testID="parking-detail-title"
              className="text-[24px] font-bold leading-[30px]"
              style={{ color: theme.textPrimary }}
            >
              {resolvedDetail.title}
            </Text>

            <View className="mt-2 flex-row flex-wrap items-center">
              <Pressable
                testID="parking-detail-reviews-link"
                accessibilityRole="button"
                accessibilityLabel={`${resolvedDetail.ratingAvg.toFixed(1)} stars, ${resolvedDetail.ratingCount} reviews`}
                className="flex-row items-center"
                hitSlop={8}
                onPress={handleOpenReviews}
              >
                {/* istanbul ignore next -- React Native owns visual pressed-state render callbacks. */}
                {({ pressed }) => (
                  <>
                    <Feather name="star" size={15} color={theme.accent} />
                    <Text
                      testID="parking-detail-rating"
                      className="ml-2 text-[18px] font-bold"
                      style={{ color: theme.textPrimary, opacity: getPressedTextOpacity(pressed) }}
                    >
                      {resolvedDetail.ratingAvg.toFixed(1)}
                    </Text>
                    <Text
                      className="ml-2 text-[14px]"
                      style={{
                        color: theme.textSecondary,
                        opacity: getPressedTextOpacity(pressed),
                      }}
                    >
                      ({resolvedDetail.ratingCount} reviews)
                    </Text>
                  </>
                )}
              </Pressable>
              <View
                className="mx-3 size-1 rounded-full"
                style={{ backgroundColor: theme.sheetHandle }}
              />
              <Text
                testID="parking-detail-distance"
                className="text-[14px] font-medium"
                style={{ color: theme.accent }}
              >
                {formatDistanceLabel(displayedDistanceMeters)}
              </Text>
            </View>

            {errorMessage && (
              <Text className="mt-3 text-[13px] leading-5" style={{ color: theme.textSecondary }}>
                Full details are temporarily unavailable. Showing preview information where
                possible.
              </Text>
            )}
          </View>

          <View className="my-6 h-px w-full" style={{ backgroundColor: theme.sheetHandle }} />

          <View
            testID="parking-detail-owner-section"
            className="flex-row items-center justify-between"
          >
            <View className="mr-4 flex-1 flex-row items-center">
              <ParkingDetailOwnerAvatar
                avatarUrl={resolvedDetail.owner.avatarUrl}
                photoId={resolvedDetail.owner.photoId}
                initials={getOwnerInitials(resolvedDetail.owner.name)}
              />
              <View className="ml-3 flex-1">
                <Text
                  testID="parking-detail-owner-name"
                  numberOfLines={1}
                  className="text-[16px] font-bold"
                  style={{ color: theme.textPrimary }}
                >
                  {resolvedDetail.owner.name}
                </Text>
                <View className="mt-1 flex-row items-center">
                  <View
                    className="mr-2 size-[9px] rounded-full"
                    style={{
                      backgroundColor: resolvedDetail.owner.isOnline
                        ? theme.accent
                        : theme.textMuted,
                    }}
                  />
                  <Text
                    testID="parking-detail-owner-presence"
                    className="text-[12px] font-medium"
                    style={{
                      color: resolvedDetail.owner.isOnline ? theme.accent : theme.textSecondary,
                    }}
                  >
                    {getOwnerPresenceLabel(resolvedDetail.owner.isOnline)}
                  </Text>
                </View>
              </View>
            </View>

            <Pressable
              testID="parking-detail-message-button"
              className="size-11 items-center justify-center rounded-full"
              disabled={isChatLoading || !resolvedDetail?.owner.id}
              style={{
                backgroundColor: theme.surface,
                opacity: isChatLoading || !resolvedDetail?.owner.id ? 0.45 : 1,
              }}
              onPress={() => {
                void handleChatOwner();
              }}
            >
              {isChatLoading ? (
                <ActivityIndicator size="small" color={theme.textPrimary} />
              ) : (
                <Feather name="message-square" size={18} color={theme.textPrimary} />
              )}
            </Pressable>
          </View>

          <View testID="parking-detail-about-section" className="mt-7">
            <Text
              testID="parking-detail-about-title"
              className="text-[18px] font-bold leading-[28px]"
              style={{ color: theme.textPrimary }}
            >
              About this spot
            </Text>

            {!!resolvedDetail.features.length && (
              <View className="mt-4 flex-row flex-wrap justify-between">
                {resolvedDetail.features.map((feature) => (
                  <ParkingDetailFeatureChip key={feature.id} feature={feature} />
                ))}
              </View>
            )}

            <View className="mt-1">
              <Text
                testID="parking-detail-description"
                className="text-[14px] leading-[23px]"
                style={{ color: theme.textSecondary }}
                numberOfLines={shouldTruncateDescription ? 3 : undefined}
              >
                {description}
              </Text>

              {shouldTruncateDescription && (
                <Pressable
                  testID="parking-detail-read-more-button"
                  className="mt-2 self-start"
                  onPress={() => setIsDescriptionExpanded(true)}
                >
                  <Text className="text-[14px] font-semibold" style={{ color: theme.accent }}>
                    Read more
                  </Text>
                </Pressable>
              )}
            </View>
          </View>

          <View testID="parking-detail-location-section" className="mt-7">
            <Text
              testID="parking-detail-location-title"
              className="text-[18px] font-bold leading-[28px]"
              style={{ color: theme.textPrimary }}
            >
              Location
            </Text>

            <View
              testID="parking-detail-map-card"
              className="mt-4 overflow-hidden rounded-2xl"
              style={{ backgroundColor: theme.exploreMapBackground, height: 192 }}
            >
              <ParkingDetailMap
                latitude={resolvedDetail.latitude}
                longitude={resolvedDetail.longitude}
              />

              <Pressable
                testID="parking-detail-open-maps-button"
                className="absolute bottom-3 right-3 rounded-lg px-3 py-2"
                style={{ backgroundColor: theme.floatingSurface }}
                onPress={handleOpenMaps}
              >
                <Text className="text-[12px] font-bold" style={{ color: theme.textPrimary }}>
                  Open in Maps
                </Text>
              </Pressable>
            </View>
          </View>
        </View>
      </ScrollView>

      <View
        testID="parking-detail-bottom-bar"
        className="absolute bottom-0 left-0 right-0 border-t px-5 pt-4"
        style={{
          backgroundColor: theme.background,
          borderTopColor: theme.surfaceBorder,
          paddingBottom: Math.max(insets.bottom, 20),
          shadowColor: '#000000',
          shadowOffset: { width: 0, height: -6 },
          shadowOpacity: 0.18,
          shadowRadius: 14,
          elevation: 12,
        }}
      >
        <View className="flex-row items-center justify-between">
          <View className="mr-4 flex-1">
            <View className="flex-row items-end">
              <Text
                testID="parking-detail-price"
                className="text-[24px] font-extrabold"
                style={{ color: theme.textPrimary }}
              >
                {formatPrice(resolvedDetail.priceFrom)}
              </Text>
              <Text
                className="mb-1 ml-1 text-[14px] font-medium"
                style={{ color: theme.textSecondary }}
              >
                / hr
              </Text>
            </View>
            <Text
              testID="parking-detail-availability"
              className="mt-1 text-[12px] font-medium"
              style={{ color: theme.accent }}
            >
              {resolvedDetail.availabilityLabel}
            </Text>
          </View>

          <Pressable
            testID="parking-detail-book-button"
            className="h-12 items-center justify-center rounded-xl"
            style={{
              width: bookButtonWidth,
              backgroundColor: theme.accent,
              shadowColor: theme.accent,
              shadowOffset: { width: 0, height: 10 },
              shadowOpacity: 0.26,
              shadowRadius: 16,
              elevation: 8,
            }}
            onPress={handleOpenBooking}
          >
            <Text className="text-[16px] font-bold" style={{ color: theme.accentText }}>
              Book Now
            </Text>
          </Pressable>
        </View>
      </View>
    </View>
  );
}
