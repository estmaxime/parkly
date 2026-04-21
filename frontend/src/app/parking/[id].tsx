import { Feather } from '@expo/vector-icons';
import { Image } from 'expo-image';
import * as Linking from 'expo-linking';
import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useEffect, useState } from 'react';
import type { NativeScrollEvent, NativeSyntheticEvent } from 'react-native';
import { Pressable, ScrollView, Text, View } from 'react-native';
import MapView, { Marker } from 'react-native-maps';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { ParkingDetailErrorState } from '@/components/parking-detail/parking-detail-error-state';
import { ParkingDetailFeatureChip } from '@/components/parking-detail/parking-detail-feature-chip';
import { ParkingDetailLoadingState } from '@/components/parking-detail/parking-detail-loading-state';
import { ParkingDetailOwnerAvatar } from '@/components/parking-detail/parking-detail-owner-avatar';
import {
  DETAIL_BACKGROUND,
  DETAIL_DIVIDER,
  DETAIL_MAP_BACKGROUND,
  DETAIL_OVERLAY,
  DETAIL_SURFACE,
  FALLBACK_PARKING_IMAGE,
} from '@/constants/parking-detail';
import { ParklyTheme } from '@/constants/theme';
import { useDevice } from '@/hooks/use-device';
import { getParkingSpotDetail, type ParkingSpotDetail } from '@/services/parking';
import { normalizeError } from '@/utils/error';
import { formatPrice } from '@/utils/explore';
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

export default function ParkingDetailRoute() {
  const insets = useSafeAreaInsets();
  const router = useRouter();
  const { screenWidth } = useDevice();
  const params = useLocalSearchParams<DetailRouteParams>();
  const [detail, setDetail] = useState<ParkingSpotDetail | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [requestKey, setRequestKey] = useState(0);
  const [activePhotoIndex, setActivePhotoIndex] = useState(0);

  const routeFallback = buildFallbackDetailFromParams(params);
  const parkingId = readDetailRouteStringParam(params.id);
  const resolvedDetail = mergeWithFallback(detail, routeFallback);
  const photoSources = resolvedDetail?.photoUrls.length
    ? resolvedDetail.photoUrls
    : [FALLBACK_PARKING_IMAGE];
  const description = resolvedDetail?.description ?? '';
  const shouldShowDescriptionToggle = description.length > 120;
  const bookButtonWidth = Math.min(237, Math.max(164, screenWidth - 156));

  useEffect(() => {
    if (!parkingId) {
      setDetail(null);
      setErrorMessage('Parking ID is missing.');
      setIsLoading(false);
      return;
    }

    let isActive = true;
    setIsLoading(true);
    setErrorMessage(null);

    void getParkingSpotDetail(parkingId)
      .then((nextDetail) => {
        if (!isActive) {
          return;
        }

        setDetail(nextDetail);
      })
      .catch((error: unknown) => {
        if (!isActive) {
          return;
        }

        setErrorMessage(normalizeError(error).message);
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
    if (activePhotoIndex !== 0) {
      setActivePhotoIndex(0);
    }
  }, [activePhotoIndex, resolvedDetail?.id]);

  const handleHeroScrollEnd = (event: NativeSyntheticEvent<NativeScrollEvent>) => {
    const nextIndex = Math.round(event.nativeEvent.contentOffset.x / screenWidth);
    setActivePhotoIndex(nextIndex);
  };

  const handleRetry = () => {
    setRequestKey((current) => current + 1);
  };

  const handleOpenMaps = async () => {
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

  if (!resolvedDetail && isLoading) {
    return <ParkingDetailLoadingState />;
  }

  if (!resolvedDetail) {
    return (
      <ParkingDetailErrorState
        message={errorMessage ?? 'Parking details are unavailable.'}
        onRetry={handleRetry}
      />
    );
  }

  return (
    <View
      testID="parking-detail-screen"
      className="flex-1"
      style={{ backgroundColor: DETAIL_BACKGROUND }}
    >
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style="light" />

      <ScrollView
        testID="parking-detail-scroll"
        className="flex-1"
        contentContainerStyle={{ paddingBottom: 140 + insets.bottom }}
        showsVerticalScrollIndicator={false}
        bounces={false}
      >
        <View style={{ height: 288, width: screenWidth }}>
          <ScrollView
            horizontal
            pagingEnabled
            showsHorizontalScrollIndicator={false}
            onMomentumScrollEnd={handleHeroScrollEnd}
          >
            {photoSources.map((source, index) => (
              <Image
                key={`${resolvedDetail.id}-${index}`}
                source={source}
                contentFit="cover"
                style={{ width: screenWidth, height: 288 }}
              />
            ))}
          </ScrollView>

          <View
            className="absolute left-0 right-0 flex-row items-center justify-between px-4"
            pointerEvents="box-none"
            style={{ top: insets.top + 12 }}
          >
            <Pressable
              testID="parking-detail-back-button"
              className="size-10 items-center justify-center rounded-full"
              style={{ backgroundColor: DETAIL_OVERLAY }}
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
          style={{ marginTop: -16, backgroundColor: DETAIL_BACKGROUND }}
        >
          <View className="items-center pb-1 pt-3">
            <View className="h-1 w-12 rounded-full" style={{ backgroundColor: DETAIL_DIVIDER }} />
          </View>

          <View testID="parking-detail-summary" className="pt-2">
            <Text
              testID="parking-detail-title"
              className="text-[24px] font-bold leading-[30px] text-white"
            >
              {resolvedDetail.title}
            </Text>

            <View className="mt-2 flex-row flex-wrap items-center">
              <Feather name="star" size={15} color={ParklyTheme.accent} />
              <Text
                testID="parking-detail-rating"
                className="ml-2 text-[18px] font-bold text-white"
              >
                {resolvedDetail.ratingAvg.toFixed(1)}
              </Text>
              <Text className="ml-2 text-[14px] text-parkly-text-secondary">
                ({resolvedDetail.ratingCount} reviews)
              </Text>
              <View
                className="mx-3 size-1 rounded-full"
                style={{ backgroundColor: DETAIL_DIVIDER }}
              />
              <Text
                testID="parking-detail-distance"
                className="text-[14px] font-medium"
                style={{ color: ParklyTheme.accent }}
              >
                {formatDistanceLabel(resolvedDetail.distanceMeters)}
              </Text>
            </View>

            {errorMessage && (
              <Text className="mt-3 text-[13px] leading-5 text-parkly-text-secondary">
                Full details are temporarily unavailable. Showing preview information where
                possible.
              </Text>
            )}
          </View>

          <View className="my-6 h-px w-full" style={{ backgroundColor: DETAIL_DIVIDER }} />

          <View
            testID="parking-detail-owner-section"
            className="flex-row items-center justify-between"
          >
            <View className="mr-4 flex-1 flex-row items-center">
              <ParkingDetailOwnerAvatar
                avatarUrl={resolvedDetail.owner.avatarUrl}
                initials={getOwnerInitials(resolvedDetail.owner.name)}
              />
              <View className="ml-3 flex-1">
                <Text
                  testID="parking-detail-owner-name"
                  numberOfLines={1}
                  className="text-[16px] font-bold text-white"
                >
                  {resolvedDetail.owner.name}
                </Text>
                <View className="mt-1 flex-row items-center">
                  <View
                    className="mr-2 size-[9px] rounded-full"
                    style={{
                      backgroundColor: resolvedDetail.owner.isOnline
                        ? ParklyTheme.accent
                        : ParklyTheme.textMuted,
                    }}
                  />
                  <Text
                    testID="parking-detail-owner-presence"
                    className="text-[12px] font-medium"
                    style={{
                      color: resolvedDetail.owner.isOnline
                        ? ParklyTheme.accent
                        : ParklyTheme.textSecondary,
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
              style={{ backgroundColor: DETAIL_SURFACE }}
              onPress={() => router.push('/(tabs)/inbox')}
            >
              <Feather name="message-square" size={18} color="#ffffff" />
            </Pressable>
          </View>

          <View testID="parking-detail-about-section" className="mt-7">
            <Text
              testID="parking-detail-about-title"
              className="text-[18px] font-bold leading-[28px] text-white"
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
                className="text-[14px] leading-[23px] text-parkly-text-secondary"
                numberOfLines={shouldShowDescriptionToggle ? 3 : undefined}
              >
                {description}
              </Text>

              {shouldShowDescriptionToggle && (
                <Pressable
                  testID="parking-detail-read-more-button"
                  className="mt-2 self-start"
                  onPress={() =>
                    router.push({
                      pathname: '/parking/reviews/[id]',
                      params: {
                        id: resolvedDetail.id,
                        title: resolvedDetail.title,
                      },
                    })
                  }
                >
                  <Text className="text-[14px] font-semibold" style={{ color: ParklyTheme.accent }}>
                    Read more
                  </Text>
                </Pressable>
              )}
            </View>
          </View>

          <View testID="parking-detail-location-section" className="mt-7">
            <Text
              testID="parking-detail-location-title"
              className="text-[18px] font-bold leading-[28px] text-white"
            >
              Location
            </Text>

            <View
              testID="parking-detail-map-card"
              className="mt-4 overflow-hidden rounded-2xl"
              style={{ backgroundColor: DETAIL_MAP_BACKGROUND, height: 192 }}
            >
              <MapView
                style={{ flex: 1 }}
                initialRegion={{
                  latitude: resolvedDetail.latitude,
                  longitude: resolvedDetail.longitude,
                  latitudeDelta: 0.01,
                  longitudeDelta: 0.01,
                }}
                scrollEnabled={false}
                zoomEnabled={false}
                rotateEnabled={false}
                pitchEnabled={false}
                toolbarEnabled={false}
                pointerEvents="none"
              >
                <Marker
                  coordinate={{
                    latitude: resolvedDetail.latitude,
                    longitude: resolvedDetail.longitude,
                  }}
                >
                  <View
                    className="size-12 items-center justify-center rounded-full"
                    style={{ backgroundColor: `${DETAIL_BACKGROUND}E6` }}
                  >
                    <View
                      className="size-4 rounded-full"
                      style={{
                        backgroundColor: ParklyTheme.accent,
                        shadowColor: ParklyTheme.accent,
                        shadowOffset: { width: 0, height: 0 },
                        shadowOpacity: 0.55,
                        shadowRadius: 12,
                        elevation: 6,
                      }}
                    />
                  </View>
                </Marker>
              </MapView>

              <Pressable
                testID="parking-detail-open-maps-button"
                className="absolute bottom-3 right-3 rounded-lg px-3 py-2"
                style={{ backgroundColor: `${DETAIL_BACKGROUND}EE` }}
                onPress={handleOpenMaps}
              >
                <Text className="text-[12px] font-bold text-white">Open in Maps</Text>
              </Pressable>
            </View>
          </View>
        </View>
      </ScrollView>

      <View
        testID="parking-detail-bottom-bar"
        className="absolute bottom-0 left-0 right-0 border-t px-5 pt-4"
        style={{
          backgroundColor: DETAIL_BACKGROUND,
          borderTopColor: DETAIL_DIVIDER,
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
              <Text testID="parking-detail-price" className="text-[24px] font-extrabold text-white">
                {formatPrice(resolvedDetail.priceFrom)}
              </Text>
              <Text className="mb-1 ml-1 text-[14px] font-medium text-parkly-text-secondary">
                / hr
              </Text>
            </View>
            <Text
              testID="parking-detail-availability"
              className="mt-1 text-[12px] font-medium"
              style={{ color: ParklyTheme.accent }}
            >
              {resolvedDetail.availabilityLabel}
            </Text>
          </View>

          <Pressable
            testID="parking-detail-book-button"
            className="h-12 items-center justify-center rounded-xl"
            style={{
              width: bookButtonWidth,
              backgroundColor: ParklyTheme.accent,
              shadowColor: ParklyTheme.accent,
              shadowOffset: { width: 0, height: 10 },
              shadowOpacity: 0.26,
              shadowRadius: 16,
              elevation: 8,
            }}
            onPress={() => router.push('/(tabs)/bookings')}
          >
            <Text className="text-[16px] font-bold text-parkly-accent-text">Book Now</Text>
          </Pressable>
        </View>
      </View>
    </View>
  );
}
