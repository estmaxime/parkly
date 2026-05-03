import { Feather } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { type Href, Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useEffect, useMemo, useState } from 'react';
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

import { DIVIDER, FALLBACK_THUMBNAIL, MUTED_TEXT } from '@/constants/booking-details';
import {
  CARD_BACKGROUND,
  CARD_BORDER,
  DARK_BUTTON_BACKGROUND,
  PRIMARY_ACTION,
  PRIMARY_ACTION_TEXT,
} from '@/constants/bookings';
import { useBookingDetails } from '@/hooks/use-booking-details';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { type BookingDetails } from '@/services/bookings';
import { getChatRepository } from '@/services/chat';
import { extractApiErrorMessage } from '@/services/utils';
import { bookingApi } from '@/store/api/booking-api';
import { parkingApi } from '@/store/api/parking-api';
import { profileApi } from '@/store/api/profile-api';
import { useAppDispatch } from '@/store/hooks';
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
import { formatDistanceLabel, getOwnerInitials } from '@/utils/parking-detail';

export default function BookingDetailsScreen() {
  const insets = useSafeAreaInsets();
  const router = useRouter();
  const params = useLocalSearchParams<BookingDetailsRouteParams>();
  const bookingId =
    readRouteStringParam(params.id) ?? readRouteStringParam(params.bookingId) ?? null;
  const { theme } = useParklyTheme();
  const { detail, isLoading, errorMessage, retry } = useBookingDetails(bookingId);
  const [cancelBooking, cancelState] = bookingApi.useCancelBookingMutation();
  const [changeBookingStatus, changeStatusState] = bookingApi.useChangeBookingStatusMutation();
  const [nowMs, setNowMs] = useState(Date.now());
  const [isChatLoading, setIsChatLoading] = useState(false);

  const dispatch = useAppDispatch();
  const [resolvedThumbnailUrl, setResolvedThumbnailUrl] = useState<string | null>(null);
  const [resolvedHostAvatarUrl, setResolvedHostAvatarUrl] = useState<string | null>(null);

  useEffect(() => {
    if (!detail) {
      return;
    }

    setNowMs(Date.now());
    const interval = setInterval(() => setNowMs(Date.now()), 1000);
    return () => clearInterval(interval);
  }, [detail]);

  const effectiveStatus = detail ? getEffectiveStatus(detail, nowMs) : 'unknown';
  const statusMeta = detail
    ? getStatusMeta(detail, effectiveStatus)
    : getStatusMeta(
        {
          status: 'unknown',
        } as BookingDetails,
        'unknown',
      );
  const timerDisplay = detail
    ? getTimerDisplay(detail, effectiveStatus, nowMs)
    : { isCountdown: true, label: 'Loading', value: '--:--:--' };
  const accessCopy = detail ? getAccessCopy(detail, effectiveStatus) : null;
  const primaryAction = getPrimaryAction(effectiveStatus);
  const isMutating = cancelState.isLoading || changeStatusState.isLoading;

  useEffect(() => {
    let isActive = true;

    async function resolveHostAvatarUrl() {
      setResolvedHostAvatarUrl(null);

      // If backend already gives a real URL, use it directly.
      if (
        detail?.hostAvatarUrl?.startsWith('http://') ||
        detail?.hostAvatarUrl?.startsWith('https://')
      ) {
        if (isActive) {
          setResolvedHostAvatarUrl(detail.hostAvatarUrl);
        }
        return;
      }

      // Otherwise fetch avatar URL by hostId.
      if (!detail?.hostId) {
        return;
      }

      const result = await dispatch(
        profileApi.endpoints.getAvatarDownloadUrl.initiate(detail.hostId, {
          subscribe: false,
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

  useEffect(() => {
    let isActive = true;

    async function resolveThumbnailUrl() {
      setResolvedThumbnailUrl(null);

      const candidate = detail?.thumbnailUrl;

      if (!candidate) {
        return;
      }

      if (candidate.startsWith('http://') || candidate.startsWith('https://')) {
        if (isActive) {
          setResolvedThumbnailUrl(candidate);
        }
        return;
      }

      const result = await dispatch(
        parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate(candidate, {
          subscribe: false,
          forceRefetch: true,
        }),
      );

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

  const thumbnailSource = useMemo(() => {
    if (!resolvedThumbnailUrl) {
      return FALLBACK_THUMBNAIL;
    }

    return { uri: resolvedThumbnailUrl };
  }, [resolvedThumbnailUrl]);

  const canNavigate = detail ? hasParkingCoordinate(detail) : false;

  const handleNavigate = useCallback(async () => {
    if (!detail || !hasParkingCoordinate(detail)) {
      return;
    }

    await openParkingDirections(detail.latitude, detail.longitude);
  }, [detail]);

  const handleChatOwner = useCallback(async () => {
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
    if (!detail || !primaryAction || isMutating) {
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
  }, [cancelBooking, changeBookingStatus, detail, isMutating, primaryAction, retry]);

  const renderContent = () => {
    if (isLoading) {
      return (
        <View style={styles.centerState}>
          <ActivityIndicator size="large" color={PRIMARY_ACTION} />
          <Text style={styles.centerStateText}>Loading booking...</Text>
        </View>
      );
    }

    if (!detail) {
      return (
        <View style={styles.centerState}>
          <Text style={styles.errorTitle}>Unable to load booking</Text>
          <Text style={styles.errorMessage}>
            {errorMessage ?? 'Booking details are unavailable.'}
          </Text>
          <Pressable
            accessibilityRole="button"
            style={({ pressed }) => ({ opacity: pressed ? 0.75 : 1 })}
            onPress={retry}
          >
            <View style={styles.retryButton}>
              <Text style={styles.retryButtonText}>Try Again</Text>
            </View>
          </Pressable>
        </View>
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
            style={[
              styles.statusBadge,
              {
                backgroundColor: statusMeta.backgroundColor,
                borderColor: statusMeta.borderColor,
              },
            ]}
          >
            <Feather name={statusMeta.icon} size={14} color={statusMeta.color} />
            <Text style={[styles.statusText, { color: statusMeta.color }]}>{statusMeta.label}</Text>
          </View>

          <Text
            numberOfLines={1}
            adjustsFontSizeToFit
            minimumFontScale={0.72}
            style={[styles.timerValue, !timerDisplay.isCountdown && styles.timerValueCompact]}
          >
            {timerDisplay.value}
          </Text>
          <Text style={styles.timerLabel}>{timerDisplay.label}</Text>
        </View>

        <View style={styles.locationCard}>
          <Image
            key={resolvedThumbnailUrl ?? 'fallback-thumbnail'}
            source={thumbnailSource}
            contentFit="cover"
            cachePolicy="none"
            style={styles.locationImage}
          />

          <View style={styles.locationCopy}>
            <Text numberOfLines={1} style={styles.locationTitle}>
              {detail.parkingTitle}
            </Text>
            <Text numberOfLines={1} style={styles.locationAddress}>
              {detail.addressFull || detail.addressShort || 'Parking address'}
            </Text>
            <View style={styles.distanceRow}>
              <Feather name="navigation" size={13} color={PRIMARY_ACTION} />
              <Text numberOfLines={1} style={styles.distanceText}>
                {formatDistanceLabel(detail.distanceMeters)}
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
                opacity: !canNavigate ? 0.45 : pressed ? 0.78 : 1,
                width: '100%',
              })}
              onPress={handleNavigate}
            >
              <View style={styles.navigateButton}>
                <Feather name="navigation" size={20} color={PRIMARY_ACTION_TEXT} />
                <Text style={styles.navigateButtonText}>Navigate</Text>
              </View>
            </Pressable>
          </View>

          <View style={styles.quickActionSlot}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Chat with host"
              disabled={isChatLoading || !detail?.hostId}
              style={({ pressed }) => ({
                opacity: isChatLoading || !detail?.hostId ? 0.45 : pressed ? 0.78 : 1,
                width: '100%',
              })}
              onPress={() => {
                void handleChatOwner();
              }}
            >
              <View style={styles.chatButton}>
                {isChatLoading ? (
                  <ActivityIndicator size="small" color="#ffffff" />
                ) : (
                  <Feather name="message-square" size={19} color="#ffffff" />
                )}
                <Text style={styles.chatButtonText}>Chat Owner</Text>
              </View>
            </Pressable>
          </View>
        </View>

        <View style={styles.section}>
          <Text style={styles.sectionTitle}>Access Details</Text>

          <View style={styles.accessCard}>
            <View style={styles.gateCodeGroup}>
              <Text style={styles.fieldLabel}>Gate Code</Text>
              <View style={styles.gateCodeBox}>
                <Text style={styles.gateCodeText}>{accessCopy?.code}</Text>
                <Feather name="copy" size={20} color={MUTED_TEXT} />
              </View>
            </View>

            <View style={styles.divider} />

            <View style={styles.instructionRow}>
              <Feather name="info" size={22} color={PRIMARY_ACTION} />
              <View style={styles.instructionCopy}>
                <Text style={styles.instructionTitle}>{accessCopy?.title}</Text>
                <Text numberOfLines={3} style={styles.instructionDescription}>
                  {accessCopy?.description}
                </Text>
              </View>
            </View>
          </View>
        </View>

        <View style={styles.section}>
          <Text style={styles.sectionTitle}>Host</Text>

          <View style={styles.hostCard}>
            <View style={styles.avatarWrap}>
              {resolvedHostAvatarUrl ? (
                <Image
                  key={resolvedHostAvatarUrl}
                  source={{ uri: resolvedHostAvatarUrl }}
                  contentFit="cover"
                  cachePolicy="none"
                  style={styles.avatar}
                />
              ) : (
                <View style={styles.avatarFallback}>
                  <Text style={styles.avatarInitials}>{hostInitials}</Text>
                </View>
              )}
              <View
                style={[
                  styles.presenceDot,
                  { backgroundColor: detail.hostIsOnline ? PRIMARY_ACTION : MUTED_TEXT },
                ]}
              />
            </View>

            <View style={styles.hostCopy}>
              <Text numberOfLines={1} style={styles.hostName}>
                {detail.hostName}
              </Text>
              <Text
                numberOfLines={1}
                style={[
                  styles.hostStatus,
                  { color: detail.hostIsOnline ? PRIMARY_ACTION : MUTED_TEXT },
                ]}
              >
                {hostStatusLabel}
              </Text>
            </View>
          </View>
        </View>

        <View style={styles.windowCard}>
          <Text style={styles.windowLabel}>Booking Window</Text>
          <Text style={styles.windowValue}>
            {formatBookingWindow(detail.startTime, detail.endTime)}
          </Text>
          <Text style={styles.windowPrice}>${detail.totalPrice.toFixed(2)}</Text>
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
          style={({ pressed }) => ({ opacity: pressed ? 0.65 : 1 })}
          onPress={() => router.back()}
        >
          <View style={styles.headerButton}>
            <Feather name="arrow-left" size={21} color="#ffffff" />
          </View>
        </Pressable>

        <View style={styles.headerTitleWrap}>
          <Text style={styles.headerTitle}>Booking Details</Text>
        </View>

        <View style={styles.headerSpacer} />
      </View>

      {renderContent()}

      {detail && primaryAction ? (
        <View
          style={[
            styles.bottomBar,
            {
              paddingBottom: Math.max(insets.bottom, 16),
            },
          ]}
        >
          <Pressable
            accessibilityRole="button"
            disabled={isMutating}
            style={({ pressed }) => ({
              opacity: isMutating ? 0.6 : pressed ? 0.78 : 1,
              width: '100%',
            })}
            onPress={handlePrimaryAction}
          >
            <View style={styles.destructiveButton}>
              {isMutating ? (
                <ActivityIndicator size="small" color="#FF3030" />
              ) : (
                <Text style={styles.destructiveButtonText}>{primaryAction.label}</Text>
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
    borderColor: '#ffffff',
    borderRadius: 12,
    borderWidth: 1,
    gap: 16,
    padding: 20,
  },
  avatar: {
    borderColor: CARD_BORDER,
    borderRadius: 999,
    borderWidth: 1,
    height: 40,
    width: 40,
  },
  avatarFallback: {
    alignItems: 'center',
    backgroundColor: '#426b62',
    borderColor: CARD_BORDER,
    borderRadius: 999,
    borderWidth: 1,
    height: 40,
    justifyContent: 'center',
    width: 40,
  },
  avatarInitials: {
    color: '#ffffff',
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
    backgroundColor: 'rgba(13, 31, 13, 0.92)',
    borderTopColor: DIVIDER,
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
    color: MUTED_TEXT,
    fontSize: 14,
    lineHeight: 20,
    marginTop: 14,
  },
  chatButton: {
    alignItems: 'center',
    borderColor: MUTED_TEXT,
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
    color: '#ffffff',
    fontSize: 16,
    fontWeight: '800',
    lineHeight: 24,
  },
  destructiveButton: {
    alignItems: 'center',
    backgroundColor: '#2B1012',
    borderRadius: 8,
    height: 48,
    justifyContent: 'center',
    width: '100%',
  },
  destructiveButtonText: {
    color: '#FF3030',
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
    color: PRIMARY_ACTION,
    flex: 1,
    fontSize: 12,
    fontWeight: '800',
    lineHeight: 16,
  },
  divider: {
    backgroundColor: DIVIDER,
    height: 1,
    width: '100%',
  },
  errorMessage: {
    color: MUTED_TEXT,
    fontSize: 14,
    lineHeight: 20,
    marginTop: 8,
    textAlign: 'center',
  },
  errorTitle: {
    color: '#ffffff',
    fontSize: 18,
    fontWeight: '800',
    lineHeight: 24,
    textAlign: 'center',
  },
  fieldLabel: {
    color: MUTED_TEXT,
    fontSize: 12,
    fontWeight: '700',
    letterSpacing: 0.7,
    lineHeight: 16,
    textTransform: 'uppercase',
  },
  gateCodeBox: {
    alignItems: 'center',
    backgroundColor: DARK_BUTTON_BACKGROUND,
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
    color: '#ffffff',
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
    color: '#ffffff',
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
    color: '#ffffff',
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
    color: MUTED_TEXT,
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
    color: '#ffffff',
    fontSize: 14,
    fontWeight: '800',
    lineHeight: 20,
  },
  locationAddress: {
    color: MUTED_TEXT,
    fontSize: 14,
    lineHeight: 20,
  },
  locationCard: {
    alignSelf: 'center',
    backgroundColor: CARD_BACKGROUND,
    borderColor: DIVIDER,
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
    backgroundColor: DARK_BUTTON_BACKGROUND,
    borderRadius: 8,
    height: 96,
    width: 96,
  },
  locationTitle: {
    color: '#ffffff',
    fontSize: 18,
    fontWeight: '800',
    lineHeight: 23,
    marginBottom: 3,
  },
  navigateButton: {
    alignItems: 'center',
    backgroundColor: PRIMARY_ACTION,
    borderRadius: 8,
    flexDirection: 'row',
    gap: 8,
    height: 48,
    justifyContent: 'center',
    paddingHorizontal: 10,
    width: '100%',
  },
  navigateButtonText: {
    color: PRIMARY_ACTION_TEXT,
    fontSize: 16,
    fontWeight: '800',
    lineHeight: 24,
  },
  presenceDot: {
    borderColor: '#244733',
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
  retryButton: {
    alignItems: 'center',
    borderColor: PRIMARY_ACTION,
    borderRadius: 8,
    borderWidth: 1,
    justifyContent: 'center',
    marginTop: 20,
    paddingHorizontal: 20,
    paddingVertical: 10,
  },
  retryButtonText: {
    color: PRIMARY_ACTION,
    fontSize: 14,
    fontWeight: '800',
    lineHeight: 20,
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
    color: '#ffffff',
    fontSize: 14,
    fontWeight: '800',
    letterSpacing: 0.7,
    lineHeight: 20,
    opacity: 0.8,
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
    color: MUTED_TEXT,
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
    color: '#ffffff',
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
    borderColor: DIVIDER,
    borderTopWidth: 1,
    gap: 4,
    marginTop: 20,
    maxWidth: 448,
    paddingHorizontal: 16,
    paddingTop: 18,
    width: '100%',
  },
  windowLabel: {
    color: MUTED_TEXT,
    fontSize: 12,
    fontWeight: '700',
    letterSpacing: 0.7,
    lineHeight: 16,
    textTransform: 'uppercase',
  },
  windowPrice: {
    color: '#ffffff',
    fontSize: 16,
    fontWeight: '800',
    lineHeight: 24,
    marginTop: 4,
  },
  windowValue: {
    color: '#ffffff',
    fontSize: 14,
    fontWeight: '600',
    lineHeight: 20,
  },
});
