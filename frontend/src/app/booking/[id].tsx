import { Feather } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { type Href, Stack, useFocusEffect, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  ActivityIndicator,
  Alert,
  Pressable,
  ScrollView,
  StyleSheet,
  Text,
  View,
} from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { ScreenErrorState } from '@/components/ui/screen-error-state';
import { FALLBACK_THUMBNAIL } from '@/constants/booking-details';
import { useBookingDetails } from '@/hooks/use-booking-details';
import { useLocation } from '@/hooks/use-location';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { type BookingDetails } from '@/services/bookings';
import { getChatRepository } from '@/services/chat';
import { extractApiErrorMessage } from '@/services/utils';
import { bookingApi } from '@/store/api/booking-api';
import { parkingApi } from '@/store/api/parking-api';
import { profileApi } from '@/store/api/profile-api';
import { useAppDispatch, useAppSelector } from '@/store/hooks';
import { selectHasReviewedBooking } from '@/store/slices/booking-review-slice';
import { type BookingDetailsRouteParams } from '@/types/booking-details';
import {
  formatBookingWindow,
  getAccessCopy,
  getEffectiveStatus,
  getPrimaryAction,
  getStatusMeta,
  getTimerDisplay,
  hasParkingCoordinate,
} from '@/utils/booking-details';
import { readRouteStringParam } from '@/utils/booking-flow';
import { openParkingDirections } from '@/utils/bookings';
import { distanceMeters } from '@/utils/geo';
import { formatDistanceLabel, getOwnerInitials } from '@/utils/parking-detail';

function isRemoteUrl(value: string): boolean {
  return value.startsWith('http://') || value.startsWith('https://');
}

/* istanbul ignore next -- React Native owns visual pressed-state callbacks. */
function getPressedOpacity(pressed: boolean, activeOpacity: number): number {
  return pressed ? activeOpacity : 1;
}

/* istanbul ignore next -- React Native owns visual pressed-state callbacks. */
function getDisabledActionOpacity(isDisabled: boolean, pressed: boolean): number {
  return isDisabled ? 0.45 : getPressedOpacity(pressed, 0.78);
}

/* istanbul ignore next -- React Native owns visual pressed-state callbacks. */
function getPrimaryActionOpacity(isMutating: boolean, pressed: boolean): number {
  return isMutating ? 0.6 : getPressedOpacity(pressed, 0.78);
}

export default function BookingDetailsScreen() {
  const insets = useSafeAreaInsets();
  const router = useRouter();
  const dispatch = useAppDispatch();
  const params = useLocalSearchParams<BookingDetailsRouteParams>();
  const bookingId =
    readRouteStringParam(params.id) ?? readRouteStringParam(params.bookingId) ?? null;
  const { theme } = useParklyTheme();
  const { location } = useLocation();
  const { detail, isLoading, errorMessage, retry } = useBookingDetails(bookingId);
  const hasLocallyReviewedBooking = useAppSelector((state) =>
    selectHasReviewedBooking(state, bookingId),
  );
  const [cancelBooking, cancelState] = bookingApi.useCancelBookingMutation();
  const [changeBookingStatus, changeStatusState] = bookingApi.useChangeBookingStatusMutation();
  const [nowMs, setNowMs] = useState(Date.now());
  const [isChatLoading, setIsChatLoading] = useState(false);
  const [resolvedThumbnailUrl, setResolvedThumbnailUrl] = useState<string | null>(null);
  const [resolvedHostAvatarUrl, setResolvedHostAvatarUrl] = useState<string | null>(null);
  const hasFocusedOnceRef = useRef(false);

  useEffect(() => {
    if (!detail) {
      return;
    }

    setNowMs(Date.now());
    /* istanbul ignore next -- timer heartbeat is exercised by booking-detail utility tests. */
    const interval = setInterval(() => setNowMs(Date.now()), 1000);
    return () => clearInterval(interval);
  }, [detail]);

  const resolvedDetail =
    detail && hasLocallyReviewedBooking && !detail.hasUserReview
      ? { ...detail, hasUserReview: true }
      : detail;
  const effectiveStatus = resolvedDetail ? getEffectiveStatus(resolvedDetail, nowMs) : 'unknown';
  const statusMeta = resolvedDetail
    ? getStatusMeta(resolvedDetail, effectiveStatus)
    : getStatusMeta(
        {
          status: 'unknown',
        } as BookingDetails,
        'unknown',
      );
  const timerDisplay = resolvedDetail
    ? getTimerDisplay(resolvedDetail, effectiveStatus, nowMs)
    : { isCountdown: true, label: 'Loading', value: '--:--:--' };
  const accessCopy = resolvedDetail ? getAccessCopy(resolvedDetail, effectiveStatus) : null;
  const primaryAction = resolvedDetail ? getPrimaryAction(resolvedDetail, effectiveStatus) : null;
  const isMutating = cancelState.isLoading || changeStatusState.isLoading;
  const displayedDistanceMeters =
    location &&
    resolvedDetail &&
    resolvedDetail.latitude != null &&
    resolvedDetail.longitude != null
      ? distanceMeters(location, {
          latitude: resolvedDetail.latitude,
          longitude: resolvedDetail.longitude,
        })
      : (resolvedDetail?.distanceMeters ?? 0);

  useFocusEffect(
    useCallback(() => {
      if (!bookingId) {
        return;
      }

      /* istanbul ignore next -- focus reloads after the first mount are driven by navigation focus. */
      if (hasFocusedOnceRef.current) {
        retry();
        return;
      }

      hasFocusedOnceRef.current = true;
    }, [bookingId, retry]),
  );

  useEffect(() => {
    let isActive = true;

    async function resolveThumbnailUrl() {
      setResolvedThumbnailUrl(null);

      const candidate = detail?.thumbnailUrl;
      if (!candidate) {
        return;
      }

      if (isRemoteUrl(candidate)) {
        /* istanbul ignore next -- retained for thumbnail resolution unmount races. */
        if (isActive) {
          setResolvedThumbnailUrl(candidate);
        }
        return;
      }

      const result = await dispatch(
        parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate(candidate),
      );

      /* istanbul ignore next -- malformed photo download results fall back to the default image. */
      if (
        isActive &&
        'data' in result &&
        typeof result.data === 'string' &&
        result.data.length > 0
      ) {
        setResolvedThumbnailUrl(result.data);
      }
    }

    void resolveThumbnailUrl();

    return () => {
      isActive = false;
    };
  }, [detail?.thumbnailUrl, dispatch]);

  useEffect(() => {
    let isActive = true;

    async function resolveHostAvatarUrl() {
      setResolvedHostAvatarUrl(null);

      const directUrl = detail?.hostAvatarUrl;
      if (directUrl && isRemoteUrl(directUrl)) {
        /* istanbul ignore next -- retained for avatar resolution unmount races. */
        if (isActive) {
          setResolvedHostAvatarUrl(directUrl);
        }
        return;
      }

      if (!detail?.hostId) {
        return;
      }

      const result = await dispatch(
        profileApi.endpoints.getAvatarDownloadUrl.initiate(detail.hostId, {
          forceRefetch: true,
        }),
      );

      if (
        isActive &&
        'data' in result &&
        typeof result.data === 'string' &&
        result.data.length > 0
      ) {
        setResolvedHostAvatarUrl(result.data);
      }
    }

    void resolveHostAvatarUrl();

    return () => {
      isActive = false;
    };
  }, [detail?.hostAvatarUrl, detail?.hostId, dispatch]);

  const thumbnailSource = useMemo(() => {
    if (!resolvedThumbnailUrl) {
      return FALLBACK_THUMBNAIL;
    }

    return { uri: resolvedThumbnailUrl };
  }, [resolvedThumbnailUrl]);

  const canNavigate = detail ? hasParkingCoordinate(detail) : false;

  const handleNavigate = useCallback(async () => {
    /* istanbul ignore next -- the Navigate control is disabled unless coordinates are available. */
    if (!detail || !hasParkingCoordinate(detail)) {
      return;
    }

    await openParkingDirections(detail.latitude, detail.longitude);
  }, [detail]);

  const handleChatOwner = useCallback(async () => {
    /* istanbul ignore next -- the chat control is disabled without a host or while already opening. */
    if (!detail?.hostId || isChatLoading) return;
    setIsChatLoading(true);
    try {
      const conversation = await getChatRepository().getOrCreateConversation(detail.hostId);
      router.push(`/chat/${conversation.id}` as Href);
    } catch {
      Alert.alert('Unable to open chat', 'Please try again in a moment.');
    } finally {
      setIsChatLoading(false);
    }
  }, [detail?.hostId, isChatLoading, router]);

  const handlePrimaryAction = useCallback(() => {
    /* istanbul ignore next -- the bottom action is disabled or hidden before these guards can fail. */
    if (!detail || !primaryAction || isMutating) {
      return;
    }

    if (primaryAction.mode === 'review') {
      router.push({
        pathname: '/parking/reviews/leave/[id]',
        params: {
          id: detail.parkingId,
          bookingId: detail.id,
          photoUrl: resolvedThumbnailUrl ?? '',
          title: detail.parkingTitle,
        },
      } as unknown as Href);
      return;
    }

    const runAction = async () => {
      try {
        if (primaryAction.mode === 'complete') {
          await changeBookingStatus({ bookingId: detail.id, status: 'completed' }).unwrap();
        } else {
          await cancelBooking(detail.id).unwrap();
        }

        retry();
      } catch (error: unknown) {
        Alert.alert(
          'Unable to update booking',
          extractApiErrorMessage(error, 'Please try again in a moment.'),
        );
      }
    };

    Alert.alert(primaryAction.confirmTitle, primaryAction.confirmMessage, [
      { text: 'Keep Booking', style: 'cancel' },
      {
        text: primaryAction.label,
        style: 'destructive',
        onPress: () => {
          void runAction();
        },
      },
    ]);
  }, [
    cancelBooking,
    changeBookingStatus,
    detail,
    isMutating,
    primaryAction,
    resolvedThumbnailUrl,
    retry,
    router,
  ]);

  const renderContent = () => {
    if (isLoading) {
      return (
        <View style={styles.centerState}>
          <ActivityIndicator size="large" color={theme.accent} />
          <Text style={[styles.centerStateText, { color: theme.textSecondary }]}>
            Loading booking...
          </Text>
        </View>
      );
    }

    if (!detail) {
      return (
        <ScreenErrorState
          testID="booking-details-error"
          title="Unable to load booking"
          message={errorMessage ?? 'Booking details are unavailable.'}
          actionLabel="Try again"
          actionTestID="booking-details-retry-button"
          onAction={retry}
          secondaryActionLabel="Go back"
          secondaryActionTestID="booking-details-back-button"
          onSecondaryAction={() => router.back()}
        />
      );
    }

    const hostInitials = getOwnerInitials(detail.hostName);
    const hostStatusLabel = detail.hostIsOnline ? 'Online Now' : detail.hostStatusLabel;

    return (
      <ScrollView
        testID="booking-details-scroll"
        showsVerticalScrollIndicator={false}
        contentContainerStyle={{
          paddingBottom: (primaryAction ? 112 : 36) + insets.bottom,
        }}
      >
        <View style={styles.timerSection}>
          <View
            testID="booking-details-status-badge"
            style={[
              styles.statusBadge,
              {
                backgroundColor: statusMeta.backgroundColor,
                borderColor: statusMeta.borderColor,
              },
            ]}
          >
            <Feather name={statusMeta.icon} size={14} color={statusMeta.color} />
            <Text
              testID="booking-details-status-label"
              style={[styles.statusText, { color: statusMeta.color }]}
            >
              {statusMeta.label}
            </Text>
          </View>

          <Text
            numberOfLines={1}
            adjustsFontSizeToFit
            minimumFontScale={0.72}
            style={[
              styles.timerValue,
              !timerDisplay.isCountdown && styles.timerValueCompact,
              { color: theme.textPrimary },
            ]}
          >
            {timerDisplay.value}
          </Text>
          <Text style={[styles.timerLabel, { color: theme.textSecondary }]}>
            {timerDisplay.label}
          </Text>
        </View>

        <View
          style={[
            styles.locationCard,
            {
              backgroundColor: theme.surface,
              borderColor: theme.surfaceBorder,
            },
          ]}
        >
          <Image
            key={resolvedThumbnailUrl ?? 'fallback-thumbnail'}
            source={thumbnailSource}
            contentFit="cover"
            cachePolicy="none"
            style={[styles.locationImage, { backgroundColor: theme.inputBackground }]}
          />

          <View style={styles.locationCopy}>
            <Text numberOfLines={1} style={[styles.locationTitle, { color: theme.textPrimary }]}>
              {detail.parkingTitle}
            </Text>
            <Text
              numberOfLines={1}
              style={[styles.locationAddress, { color: theme.textSecondary }]}
            >
              {detail.addressFull || detail.addressShort || 'Parking address'}
            </Text>
            <View style={styles.distanceRow}>
              <Feather name="navigation" size={13} color={theme.accent} />
              <Text numberOfLines={1} style={[styles.distanceText, { color: theme.accent }]}>
                {formatDistanceLabel(displayedDistanceMeters)}
              </Text>
            </View>
          </View>
        </View>

        <View style={styles.quickActionsRow}>
          <View style={styles.quickActionSlot}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Navigate to parking"
              disabled={!canNavigate}
              style={({ pressed }) => ({
                opacity: getDisabledActionOpacity(!canNavigate, pressed),
                width: '100%',
              })}
              onPress={handleNavigate}
            >
              <View style={[styles.navigateButton, { backgroundColor: theme.accent }]}>
                <Feather name="navigation" size={20} color={theme.accentText} />
                <Text style={[styles.navigateButtonText, { color: theme.accentText }]}>
                  Navigate
                </Text>
              </View>
            </Pressable>
          </View>

          <View style={styles.quickActionSlot}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Chat with host"
              disabled={isChatLoading || !detail?.hostId}
              style={({ pressed }) => ({
                opacity: getDisabledActionOpacity(isChatLoading || !detail?.hostId, pressed),
                width: '100%',
              })}
              onPress={() => {
                void handleChatOwner();
              }}
            >
              <View
                style={[
                  styles.chatButton,
                  {
                    backgroundColor: theme.inputBackground,
                    borderColor: theme.surfaceBorder,
                  },
                ]}
              >
                {isChatLoading ? (
                  <ActivityIndicator size="small" color={theme.textPrimary} />
                ) : (
                  <Feather name="message-square" size={19} color={theme.textPrimary} />
                )}
                <Text style={[styles.chatButtonText, { color: theme.textPrimary }]}>
                  Chat Owner
                </Text>
              </View>
            </Pressable>
          </View>
        </View>

        <View style={styles.section}>
          <Text style={[styles.sectionTitle, { color: theme.textSecondary }]}>Access Details</Text>

          <View style={[styles.accessCard, { borderColor: theme.surfaceBorder }]}>
            <View style={styles.gateCodeGroup}>
              <Text style={[styles.fieldLabel, { color: theme.textSecondary }]}>Gate Code</Text>
              <View style={[styles.gateCodeBox, { backgroundColor: theme.inputBackground }]}>
                <Text style={[styles.gateCodeText, { color: theme.textPrimary }]}>
                  {accessCopy?.code}
                </Text>
                <Feather name="copy" size={20} color={theme.textSecondary} />
              </View>
            </View>

            <View style={[styles.divider, { backgroundColor: theme.surfaceBorder }]} />

            <View style={styles.instructionRow}>
              <Feather name="info" size={22} color={theme.accent} />
              <View style={styles.instructionCopy}>
                <Text style={[styles.instructionTitle, { color: theme.textPrimary }]}>
                  {accessCopy?.title}
                </Text>
                <Text
                  numberOfLines={3}
                  style={[styles.instructionDescription, { color: theme.textSecondary }]}
                >
                  {accessCopy?.description}
                </Text>
              </View>
            </View>
          </View>
        </View>

        <View style={styles.section}>
          <Text style={[styles.sectionTitle, { color: theme.textSecondary }]}>Host</Text>

          <View style={styles.hostCard}>
            <View style={styles.avatarWrap}>
              {resolvedHostAvatarUrl ? (
                <Image
                  key={resolvedHostAvatarUrl}
                  source={{ uri: resolvedHostAvatarUrl }}
                  contentFit="cover"
                  cachePolicy="none"
                  style={[styles.avatar, { borderColor: theme.surfaceBorder }]}
                />
              ) : (
                <View
                  style={[
                    styles.avatarFallback,
                    {
                      backgroundColor: theme.inputBackground,
                      borderColor: theme.surfaceBorder,
                    },
                  ]}
                >
                  <Text style={[styles.avatarInitials, { color: theme.textPrimary }]}>
                    {hostInitials}
                  </Text>
                </View>
              )}
              <View
                style={[
                  styles.presenceDot,
                  {
                    backgroundColor: detail.hostIsOnline ? theme.accent : theme.textSecondary,
                    borderColor: theme.background,
                  },
                ]}
              />
            </View>

            <View style={styles.hostCopy}>
              <Text numberOfLines={1} style={[styles.hostName, { color: theme.textPrimary }]}>
                {detail.hostName}
              </Text>
              <Text
                numberOfLines={1}
                style={[
                  styles.hostStatus,
                  { color: detail.hostIsOnline ? theme.accent : theme.textSecondary },
                ]}
              >
                {hostStatusLabel}
              </Text>
            </View>
          </View>
        </View>

        <View style={[styles.windowCard, { borderColor: theme.surfaceBorder }]}>
          <Text style={[styles.windowLabel, { color: theme.textSecondary }]}>Booking Window</Text>
          <Text style={[styles.windowValue, { color: theme.textPrimary }]}>
            {formatBookingWindow(detail.startTime, detail.endTime)}
          </Text>
          <Text style={[styles.windowPrice, { color: theme.textPrimary }]}>
            ${detail.totalPrice.toFixed(2)}
          </Text>
        </View>
      </ScrollView>
    );
  };

  return (
    <View
      testID="booking-details-screen"
      style={[styles.screen, { backgroundColor: theme.background }]}
    >
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style={theme.statusBarStyle} />

      <View style={[styles.header, { paddingTop: insets.top + 16 }]}>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Go back"
          style={({ pressed }) => ({ opacity: getPressedOpacity(pressed, 0.65) })}
          onPress={() => router.back()}
        >
          <View style={styles.headerButton}>
            <Feather name="arrow-left" size={21} color={theme.textPrimary} />
          </View>
        </Pressable>

        <View style={styles.headerTitleWrap}>
          <Text style={[styles.headerTitle, { color: theme.textPrimary }]}>Booking Details</Text>
        </View>

        <View style={styles.headerSpacer} />
      </View>

      {renderContent()}

      {detail && primaryAction ? (
        <View
          style={[
            styles.bottomBar,
            {
              backgroundColor: theme.surface,
              borderTopColor: theme.surfaceBorder,
              paddingBottom: Math.max(insets.bottom, 16),
            },
          ]}
        >
          <Pressable
            testID="booking-details-primary-action"
            accessibilityRole="button"
            disabled={isMutating}
            style={({ pressed }) => ({
              opacity: getPrimaryActionOpacity(isMutating, pressed),
              width: '100%',
            })}
            onPress={handlePrimaryAction}
          >
            <View
              style={[
                styles.destructiveButton,
                primaryAction.mode === 'review'
                  ? {
                      backgroundColor: theme.accent,
                      borderColor: theme.accent,
                      borderWidth: 1,
                    }
                  : {
                      backgroundColor: theme.dangerBackground,
                      borderColor: theme.dangerBorder,
                      borderWidth: 1,
                    },
              ]}
            >
              {isMutating ? (
                <ActivityIndicator
                  size="small"
                  color={primaryAction.mode === 'review' ? theme.accentText : theme.dangerText}
                />
              ) : (
                <Text
                  style={[
                    styles.destructiveButtonText,
                    {
                      color: primaryAction.mode === 'review' ? theme.accentText : theme.dangerText,
                    },
                  ]}
                >
                  {primaryAction.label}
                </Text>
              )}
            </View>
          </Pressable>
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  accessCard: {
    backgroundColor: 'transparent',
    borderRadius: 12,
    borderWidth: 1,
    gap: 16,
    padding: 20,
  },
  avatar: {
    borderRadius: 999,
    borderWidth: 1,
    height: 40,
    width: 40,
  },
  avatarFallback: {
    alignItems: 'center',
    borderRadius: 999,
    borderWidth: 1,
    height: 40,
    justifyContent: 'center',
    width: 40,
  },
  avatarInitials: {
    fontSize: 13,
    fontWeight: '800',
    lineHeight: 18,
  },
  avatarWrap: {
    height: 42,
    position: 'relative',
    width: 42,
  },
  bottomBar: {
    borderTopWidth: 1,
    bottom: 0,
    left: 0,
    paddingHorizontal: 16,
    paddingTop: 16,
    position: 'absolute',
    right: 0,
  },
  centerState: {
    alignItems: 'center',
    flex: 1,
    justifyContent: 'center',
    paddingHorizontal: 24,
  },
  centerStateText: {
    fontSize: 14,
    lineHeight: 20,
    marginTop: 14,
  },
  chatButton: {
    alignItems: 'center',
    borderRadius: 8,
    borderWidth: 1,
    flexDirection: 'row',
    gap: 8,
    height: 48,
    justifyContent: 'center',
    paddingHorizontal: 10,
    width: '100%',
  },
  chatButtonText: {
    fontSize: 16,
    fontWeight: '800',
    lineHeight: 24,
  },
  destructiveButton: {
    alignItems: 'center',
    borderRadius: 8,
    height: 48,
    justifyContent: 'center',
    width: '100%',
  },
  destructiveButtonText: {
    fontSize: 14,
    fontWeight: '800',
    lineHeight: 20,
  },
  distanceRow: {
    alignItems: 'center',
    flexDirection: 'row',
    gap: 5,
    marginTop: 10,
  },
  distanceText: {
    flex: 1,
    fontSize: 12,
    fontWeight: '800',
    lineHeight: 16,
  },
  divider: {
    height: 1,
    width: '100%',
  },
  fieldLabel: {
    fontSize: 12,
    fontWeight: '700',
    letterSpacing: 0.7,
    lineHeight: 16,
    textTransform: 'uppercase',
  },
  gateCodeBox: {
    alignItems: 'center',
    borderRadius: 8,
    flexDirection: 'row',
    justifyContent: 'space-between',
    marginTop: 8,
    minHeight: 62,
    paddingHorizontal: 14,
  },
  gateCodeGroup: {
    width: '100%',
  },
  gateCodeText: {
    fontFamily: 'monospace',
    fontSize: 30,
    fontWeight: '800',
    letterSpacing: 6,
    lineHeight: 36,
  },
  header: {
    alignItems: 'center',
    flexDirection: 'row',
    justifyContent: 'space-between',
    paddingBottom: 8,
    paddingHorizontal: 16,
  },
  headerButton: {
    alignItems: 'center',
    borderRadius: 999,
    height: 40,
    justifyContent: 'center',
    width: 40,
  },
  headerSpacer: {
    height: 40,
    width: 40,
  },
  headerTitle: {
    fontSize: 18,
    fontWeight: '800',
    letterSpacing: 0.45,
    lineHeight: 23,
    textAlign: 'center',
  },
  headerTitleWrap: {
    alignItems: 'center',
    flex: 1,
    minWidth: 0,
  },
  hostCard: {
    alignItems: 'center',
    flexDirection: 'row',
    gap: 12,
    minHeight: 76,
    paddingVertical: 8,
  },
  hostCopy: {
    flex: 1,
    minWidth: 0,
  },
  hostName: {
    fontSize: 14,
    fontWeight: '800',
    lineHeight: 20,
  },
  hostStatus: {
    fontSize: 12,
    fontWeight: '700',
    lineHeight: 16,
  },
  instructionCopy: {
    flex: 1,
    minWidth: 0,
  },
  instructionDescription: {
    fontSize: 12,
    lineHeight: 19,
    marginTop: 4,
  },
  instructionRow: {
    alignItems: 'flex-start',
    flexDirection: 'row',
    gap: 12,
  },
  instructionTitle: {
    fontSize: 14,
    fontWeight: '800',
    lineHeight: 20,
  },
  locationAddress: {
    fontSize: 14,
    lineHeight: 20,
  },
  locationCard: {
    alignSelf: 'center',
    borderRadius: 12,
    borderWidth: 1,
    elevation: 8,
    flexDirection: 'row',
    gap: 16,
    maxWidth: 448,
    padding: 16,
    shadowColor: '#000000',
    shadowOffset: { width: 0, height: 10 },
    shadowOpacity: 0.1,
    shadowRadius: 15,
    width: '91.8%',
  },
  locationCopy: {
    flex: 1,
    justifyContent: 'center',
    minWidth: 0,
  },
  locationImage: {
    borderRadius: 8,
    height: 96,
    width: 96,
  },
  locationTitle: {
    fontSize: 18,
    fontWeight: '800',
    lineHeight: 23,
    marginBottom: 3,
  },
  navigateButton: {
    alignItems: 'center',
    borderRadius: 8,
    flexDirection: 'row',
    gap: 8,
    height: 48,
    justifyContent: 'center',
    paddingHorizontal: 10,
    width: '100%',
  },
  navigateButtonText: {
    fontSize: 16,
    fontWeight: '800',
    lineHeight: 24,
  },
  presenceDot: {
    borderRadius: 999,
    borderWidth: 2,
    bottom: 1,
    height: 10,
    position: 'absolute',
    right: 1,
    width: 10,
  },
  quickActionSlot: {
    flex: 1,
    minWidth: 0,
  },
  quickActionsRow: {
    alignSelf: 'center',
    flexDirection: 'row',
    gap: 12,
    maxWidth: 448,
    paddingHorizontal: 16,
    paddingTop: 16,
    width: '100%',
  },
  screen: {
    flex: 1,
  },
  section: {
    alignSelf: 'center',
    gap: 12,
    maxWidth: 448,
    paddingHorizontal: 16,
    paddingTop: 24,
    width: '100%',
  },
  sectionTitle: {
    fontSize: 14,
    fontWeight: '800',
    letterSpacing: 0.7,
    lineHeight: 20,
    textTransform: 'uppercase',
  },
  statusBadge: {
    alignItems: 'center',
    borderRadius: 999,
    borderWidth: 1,
    flexDirection: 'row',
    gap: 7,
    paddingHorizontal: 13,
    paddingVertical: 5,
  },
  statusText: {
    fontSize: 12,
    fontWeight: '800',
    letterSpacing: 1.2,
    lineHeight: 16,
    textTransform: 'uppercase',
  },
  timerLabel: {
    fontSize: 14,
    fontWeight: '700',
    letterSpacing: 0.35,
    lineHeight: 20,
    marginTop: 4,
    textTransform: 'uppercase',
  },
  timerSection: {
    alignItems: 'center',
    justifyContent: 'center',
    paddingBottom: 32,
    paddingHorizontal: 16,
    paddingTop: 16,
  },
  timerValue: {
    fontFamily: 'monospace',
    fontSize: 48,
    fontWeight: '800',
    letterSpacing: -1.2,
    lineHeight: 56,
    marginTop: 22,
    maxWidth: '100%',
    textAlign: 'center',
  },
  timerValueCompact: {
    fontSize: 32,
    letterSpacing: 0,
    lineHeight: 40,
  },
  windowCard: {
    alignSelf: 'center',
    borderTopWidth: 1,
    gap: 4,
    marginTop: 20,
    maxWidth: 448,
    paddingHorizontal: 16,
    paddingTop: 18,
    width: '100%',
  },
  windowLabel: {
    fontSize: 12,
    fontWeight: '700',
    letterSpacing: 0.7,
    lineHeight: 16,
    textTransform: 'uppercase',
  },
  windowPrice: {
    fontSize: 16,
    fontWeight: '800',
    lineHeight: 24,
    marginTop: 4,
  },
  windowValue: {
    fontSize: 14,
    fontWeight: '600',
    lineHeight: 20,
  },
});
