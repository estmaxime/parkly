import { Feather } from '@expo/vector-icons';
import { skipToken } from '@reduxjs/toolkit/query';
import { Image } from 'expo-image';
import { type Href, Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useEffect, useMemo, useState } from 'react';
import {
  ActivityIndicator,
  ScrollView,
  StyleSheet,
  Text,
  TouchableOpacity,
  View,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { type BookingTimeSlot, SelectTimeModal } from '@/components/bookings/select-time-modal';
import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { ScreenErrorState } from '@/components/ui/screen-error-state';
import { FALLBACK_PARKING_IMAGE } from '@/constants/parking-detail';
import type { ParklyThemePalette } from '@/constants/theme';
import { useParkingSpotDetail } from '@/hooks/use-parking-spot-detail';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { useStripeCheckout } from '@/hooks/use-stripe-checkout';
import { DEFAULT_PAYMENT_CURRENCY } from '@/services/payment/constants';
import { extractApiErrorMessage } from '@/services/utils';
import { bookingApi } from '@/store/api/booking-api';
import { parkingApi } from '@/store/api/parking-api';
import { useAppDispatch, useAppSelector } from '@/store/hooks';
import {
  addDays,
  BOOKING_DAY_END_MINUTES,
  BOOKING_DAY_START_MINUTES,
  BOOKING_SLOT_MINUTES,
  bookingDurationMeetsMinimum,
  bookingWindowIsUnavailable,
  buildBookingDateOptions,
  buildLocalDateTime,
  dateKey,
  DEFAULT_BOOKING_END_MINUTES,
  DEFAULT_BOOKING_START_MINUTES,
  formatBackendTimestamp,
  formatDurationLabel,
  formatFullDateLabel,
  formatTimeRange,
  getDurationHours,
  getEarliestSelectableStartMinutes,
  getMinimumBookingDurationMinutes,
  isSameLocalDay,
  minutesToTimeLabel,
  normalizeMinimumBookingDurationHours,
  readRouteNumberParam,
  readRouteStringParam,
} from '@/utils/booking-flow';
import { formatPrice } from '@/utils/explore';

type BookNowRouteParams = {
  addressShort?: string | string[];
  id?: string | string[];
  latitude?: string | string[];
  longitude?: string | string[];
  minimumBookingDurationHours?: string | string[];
  parkingId?: string | string[];
  photoUrl?: string | string[];
  priceFrom?: string | string[];
  title?: string | string[];
};

type TimeSelectionMode = 'end' | 'start';

type ResolvedBookableParking = {
  addressShort: string;
  id: string;
  latitude?: number;
  longitude?: number;
  minimumBookingDurationHours: number;
  photoUrl: string | null;
  priceFrom: number;
  title: string;
};

function buildTimeSlots({
  bookings,
  date,
  endMinutes,
  requiredDurationMinutes,
  mode,
  startMinutes,
}: {
  bookings: NonNullable<ReturnType<typeof bookingApi.useGetBookingsByParkingIdQuery>['data']>;
  date: Date;
  endMinutes: number;
  requiredDurationMinutes: number;
  mode: TimeSelectionMode;
  startMinutes: number;
}): BookingTimeSlot[] {
  const earliestSelectableStartMinutes = getEarliestSelectableStartMinutes(date);
  const firstMinute =
    mode === 'start' ? BOOKING_DAY_START_MINUTES : BOOKING_DAY_START_MINUTES + BOOKING_SLOT_MINUTES;
  const lastMinute =
    mode === 'start' ? BOOKING_DAY_END_MINUTES - requiredDurationMinutes : BOOKING_DAY_END_MINUTES;
  const slots: BookingTimeSlot[] = [];

  for (let minutes = firstMinute; minutes <= lastMinute; minutes += BOOKING_SLOT_MINUTES) {
    const minimumEndMinutes =
      mode === 'start' ? minutes + requiredDurationMinutes : startMinutes + requiredDurationMinutes;
    const windowStartMinutes = mode === 'start' ? minutes : startMinutes;
    const windowEndMinutes = mode === 'start' ? Math.max(endMinutes, minimumEndMinutes) : minutes;
    const windowStart = buildLocalDateTime(date, windowStartMinutes);
    const windowEnd = buildLocalDateTime(date, windowEndMinutes);
    const isBeforeNow = mode === 'start' && minutes < earliestSelectableStartMinutes;
    const isBeforeStart = mode === 'end' && minutes <= startMinutes;
    const isBelowMinimum = mode === 'end' && minutes < minimumEndMinutes;
    const isTooLateForMinimum = minimumEndMinutes > BOOKING_DAY_END_MINUTES;
    const isBooked =
      !isBeforeNow &&
      !isBeforeStart &&
      !isBelowMinimum &&
      !isTooLateForMinimum &&
      bookingWindowIsUnavailable(bookings, windowStart, windowEnd);

    slots.push({
      disabled: isBeforeNow || isBeforeStart || isBelowMinimum || isTooLateForMinimum || isBooked,
      label: minutesToTimeLabel(minutes),
      minutes,
    });
  }

  return slots;
}

function resolveParkingFromRoute(
  detail: ReturnType<typeof useParkingSpotDetail>['detail'],
  params: BookNowRouteParams,
  parkingId: string | undefined,
): ResolvedBookableParking | null {
  if (detail) {
    return {
      addressShort: detail.addressShort,
      id: detail.id,
      latitude: detail.latitude,
      longitude: detail.longitude,
      minimumBookingDurationHours: normalizeMinimumBookingDurationHours(
        detail.minimumBookingDurationHours,
      ),
      photoUrl: detail.coverPhotoId ?? detail.photoUrls[0] ?? null,
      priceFrom: detail.priceFrom,
      title: detail.title,
    };
  }

  if (!parkingId) {
    return null;
  }

  return {
    addressShort: readRouteStringParam(params.addressShort) ?? 'Parking address',
    id: parkingId,
    latitude: readRouteNumberParam(params.latitude),
    longitude: readRouteNumberParam(params.longitude),
    minimumBookingDurationHours: normalizeMinimumBookingDurationHours(
      readRouteNumberParam(params.minimumBookingDurationHours),
    ),
    photoUrl: readRouteStringParam(params.photoUrl) ?? null,
    priceFrom: readRouteNumberParam(params.priceFrom) ?? 4.5,
    title: readRouteStringParam(params.title) ?? 'Parking spot',
  };
}

export default function BookNowScreen() {
  const router = useRouter();
  const params = useLocalSearchParams<BookNowRouteParams>();
  const { theme } = useParklyTheme();
  const themeStyles = getBookNowThemeStyles(theme);
  const userId = useAppSelector((state) => state.auth.user?.id);
  const parkingId = readRouteStringParam(params.parkingId) ?? readRouteStringParam(params.id);
  const {
    detail,
    errorMessage: parkingErrorMessage,
    isLoading,
  } = useParkingSpotDetail(parkingId ?? null);
  const [createBooking, { isLoading: isSubmitting }] = bookingApi.useCreateBookingMutation();
  const [cancelBooking] = bookingApi.useCancelBookingMutation();
  const [deleteBooking] = bookingApi.useDeleteBookingMutation();
  const { isProcessing: isPaying, startCheckout } = useStripeCheckout();
  const { data: bookedWindows = [] } = bookingApi.useGetBookingsByParkingIdQuery(
    parkingId ? { limit: 200, parkingId } : skipToken,
  );

  const parking = resolveParkingFromRoute(detail, params, parkingId);

  const today = useMemo(() => new Date(), []);
  const [dateWindowStart, setDateWindowStart] = useState(today);
  const [selectedDate, setSelectedDate] = useState(today);
  const [startMinutes, setStartMinutes] = useState(DEFAULT_BOOKING_START_MINUTES);
  const [endMinutes, setEndMinutes] = useState(DEFAULT_BOOKING_END_MINUTES);
  const [timeMode, setTimeMode] = useState<TimeSelectionMode | null>(null);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const dispatch = useAppDispatch();
  const [resolvedPhotoUrl, setResolvedPhotoUrl] = useState<string | null>(null);

  useEffect(() => {
    let isActive = true;

    async function resolvePhotoUrl() {
      setResolvedPhotoUrl(null);

      const candidate = parking?.photoUrl;

      if (!candidate) {
        return;
      }

      if (candidate.startsWith('http://') || candidate.startsWith('https://')) {
        /* istanbul ignore next -- retained for photo resolution unmount races. */
        if (isActive) {
          setResolvedPhotoUrl(candidate);
        }
        return;
      }

      const result = await dispatch(
        parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate(candidate),
      );

      if (
        isActive &&
        'data' in result &&
        typeof result.data === 'string' &&
        result.data.length > 0
      ) {
        setResolvedPhotoUrl(result.data);
      }
    }

    void resolvePhotoUrl();

    return () => {
      isActive = false;
    };
  }, [dispatch, parking?.photoUrl]);

  const dateOptions = useMemo(
    () => buildBookingDateOptions(dateWindowStart, today),
    [dateWindowStart, today],
  );
  const startDateTime = useMemo(
    () => buildLocalDateTime(selectedDate, startMinutes),
    [selectedDate, startMinutes],
  );
  const endDateTime = useMemo(
    () => buildLocalDateTime(selectedDate, endMinutes),
    [endMinutes, selectedDate],
  );
  const durationHours = getDurationHours(startDateTime, endDateTime);
  const minimumBookingDurationHours = normalizeMinimumBookingDurationHours(
    parking?.minimumBookingDurationHours,
  );
  const minimumDurationMinutes = getMinimumBookingDurationMinutes(minimumBookingDurationHours);
  const requiredDurationMinutes = Math.max(minimumDurationMinutes, BOOKING_SLOT_MINUTES);
  const subtotal = Math.round((parking?.priceFrom ?? 0) * durationHours * 100) / 100;
  const selectedDateId = dateKey(selectedDate);
  const modalSlots = useMemo(
    () =>
      timeMode
        ? buildTimeSlots({
            bookings: bookedWindows,
            date: selectedDate,
            endMinutes,
            requiredDurationMinutes,
            mode: timeMode,
            startMinutes,
          })
        : [],
    [bookedWindows, endMinutes, requiredDurationMinutes, selectedDate, startMinutes, timeMode],
  );

  useEffect(() => {
    const now = new Date();
    const earliestSelectableStartMinutes = getEarliestSelectableStartMinutes(selectedDate, now);
    const latestSelectableStartMinutes = BOOKING_DAY_END_MINUTES - requiredDurationMinutes;

    /* istanbul ignore next -- this time rollover depends on the wall clock crossing the booking day cutoff. */
    if (earliestSelectableStartMinutes > latestSelectableStartMinutes) {
      if (isSameLocalDay(selectedDate, now)) {
        setSelectedDate(addDays(selectedDate, 1));
        setErrorMessage(null);
      }
      return;
    }

    setStartMinutes((current) =>
      Math.min(Math.max(current, earliestSelectableStartMinutes), latestSelectableStartMinutes),
    );
  }, [requiredDurationMinutes, selectedDate]);

  useEffect(() => {
    setEndMinutes((current) => {
      const minimumEndMinutes = Math.min(
        BOOKING_DAY_END_MINUTES,
        startMinutes + requiredDurationMinutes,
      );

      if (current >= minimumEndMinutes) {
        return current;
      }

      return minimumEndMinutes;
    });
  }, [requiredDurationMinutes, startMinutes]);

  const handlePickAnotherDate = () => {
    const nextWindowStart = addDays(dateWindowStart, 4);
    setDateWindowStart(nextWindowStart);
    setSelectedDate(nextWindowStart);
    setErrorMessage(null);
  };

  const handleApplyTime = (minutes: number) => {
    if (timeMode === 'start') {
      setStartMinutes(minutes);
      setEndMinutes((current) => {
        const minimumEndMinutes = Math.min(
          BOOKING_DAY_END_MINUTES,
          minutes + requiredDurationMinutes,
        );
        return Math.min(BOOKING_DAY_END_MINUTES, Math.max(current, minimumEndMinutes));
      });
    }

    if (timeMode === 'end') {
      setEndMinutes(minutes);
    }

    setTimeMode(null);
    setErrorMessage(null);
  };

  const rollbackCreatedBooking = async (bookingId: string) => {
    try {
      await cancelBooking(bookingId).unwrap();
      return;
    } catch {
      // New unpaid bookings may be within the normal cancellation cutoff.
    }

    try {
      await deleteBooking(bookingId).unwrap();
    } catch {
      // The submit error below is still the actionable state for the user.
    }
  };

  const handleConfirmBooking = async () => {
    /* istanbul ignore next -- the confirm control is only rendered once parking details are resolved. */
    if (!parking) {
      setErrorMessage('Parking details are unavailable.');
      return;
    }

    if (!userId) {
      setErrorMessage('Sign in again to create this booking.');
      return;
    }

    if (durationHours <= 0) {
      setErrorMessage('Select an end time after the start time.');
      return;
    }

    if (startDateTime.getTime() <= Date.now()) {
      setErrorMessage('Select a start time in the future.');
      return;
    }

    if (!bookingDurationMeetsMinimum(startDateTime, endDateTime, minimumBookingDurationHours)) {
      setErrorMessage(
        `Minimum booking duration is ${formatDurationLabel(minimumBookingDurationHours)}.`,
      );
      return;
    }

    setErrorMessage(null);

    try {
      const booking = await createBooking({
        end_time: formatBackendTimestamp(endDateTime),
        parking_id: parking.id,
        start_time: formatBackendTimestamp(startDateTime),
        total_price: subtotal,
        user_id: userId,
      }).unwrap();

      const checkout = await startCheckout({
        amountCents: Math.round(subtotal * 100),
        bookingId: booking.id,
        currency: DEFAULT_PAYMENT_CURRENCY,
        parkingId: parking.id,
        merchantDisplayName: parking.title,
      });

      if (!checkout) {
        await rollbackCreatedBooking(booking.id);
        setErrorMessage('Payment was not completed. Please try again.');
        return;
      }

      router.replace({
        pathname: '/booking/finish',
        params: {
          addressShort: parking.addressShort,
          bookingId: booking.id,
          dateLabel: formatFullDateLabel(startDateTime),
          latitude: parking.latitude != null ? String(parking.latitude) : '',
          longitude: parking.longitude != null ? String(parking.longitude) : '',
          parkingId: parking.id,
          timeRange: formatTimeRange(startDateTime, endDateTime),
          title: parking.title,
        },
      } as unknown as Href);
    } catch (error) {
      setErrorMessage(extractApiErrorMessage(error, 'Unable to create booking.'));
    }
  };

  if (!parking && isLoading) {
    return (
      <SafeAreaView
        style={[styles.screen, styles.centered, themeStyles.screen]}
        edges={['top', 'bottom']}
      >
        <Stack.Screen options={{ headerShown: false }} />
        <StatusBar style={theme.statusBarStyle} />
        <ActivityIndicator size="large" color={theme.accent} />
      </SafeAreaView>
    );
  }

  if (!parking) {
    return (
      <SafeAreaView style={[styles.screen, themeStyles.screen]} edges={['top', 'bottom']}>
        <Stack.Screen options={{ headerShown: false }} />
        <StatusBar style={theme.statusBarStyle} />
        <ScreenErrorState
          testID="book-now-error"
          title="Unable to open booking"
          message={parkingErrorMessage ?? 'Parking details are unavailable.'}
          secondaryActionLabel="Go back"
          secondaryActionTestID="book-now-back-fallback-button"
          onSecondaryAction={() => router.back()}
        />
      </SafeAreaView>
    );
  }

  const thumbnailSource = resolvedPhotoUrl ? { uri: resolvedPhotoUrl } : FALLBACK_PARKING_IMAGE;

  return (
    <SafeAreaView
      testID="book-now-screen"
      style={[styles.screen, themeStyles.screen]}
      edges={['top', 'bottom']}
    >
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style={theme.statusBarStyle} />

      <View style={[styles.header, themeStyles.header]}>
        <TouchableOpacity
          testID="book-now-back-button"
          accessibilityRole="button"
          activeOpacity={0.75}
          onPress={() => router.back()}
          style={styles.headerButton}
        >
          <Feather name="arrow-left" size={24} color={theme.textPrimary} />
        </TouchableOpacity>
        <Text style={[styles.headerTitle, themeStyles.headerTitle]}>Book Now</Text>
      </View>

      <ScrollView
        showsVerticalScrollIndicator={false}
        contentContainerStyle={styles.mainContent}
        style={styles.main}
      >
        <View style={[styles.spotCard, themeStyles.spotCard]}>
          <Image
            key={resolvedPhotoUrl ?? 'fallback-parking-image'}
            source={thumbnailSource}
            contentFit="cover"
            cachePolicy="none"
            style={[styles.spotImage, themeStyles.spotImage]}
          />
          <View style={styles.spotCopy}>
            <Text numberOfLines={1} style={[styles.spotTitle, themeStyles.spotTitle]}>
              {parking.title}
            </Text>
            <Text numberOfLines={1} style={[styles.spotAddress, themeStyles.spotAddress]}>
              {parking.addressShort}
            </Text>
            <Text style={[styles.spotPrice, themeStyles.spotPrice]}>
              {formatPrice(parking.priceFrom)}/hr
            </Text>
          </View>
        </View>

        <View style={styles.section}>
          <View style={styles.sectionHeader}>
            <Text style={[styles.sectionTitle, themeStyles.sectionTitle]}>Select Date</Text>
            <TouchableOpacity
              accessibilityRole="button"
              activeOpacity={0.75}
              onPress={handlePickAnotherDate}
            >
              <Text style={[styles.linkText, themeStyles.linkText]}>Pick another date</Text>
            </TouchableOpacity>
          </View>

          <ScrollView
            horizontal
            showsHorizontalScrollIndicator={false}
            contentContainerStyle={styles.dateChips}
          >
            {dateOptions.map((option) => {
              const isSelected = option.id === selectedDateId;

              return (
                <TouchableOpacity
                  key={option.id}
                  accessibilityRole="button"
                  accessibilityState={{ selected: isSelected }}
                  activeOpacity={0.78}
                  onPress={() => {
                    setSelectedDate(option.date);
                    setErrorMessage(null);
                  }}
                  style={[
                    styles.dateChip,
                    themeStyles.dateChip,
                    isSelected && styles.dateChipSelected,
                    isSelected && themeStyles.dateChipSelected,
                  ]}
                >
                  <Text
                    style={[
                      styles.dateChipText,
                      themeStyles.dateChipText,
                      isSelected && styles.dateChipTextSelected,
                      isSelected && themeStyles.dateChipTextSelected,
                    ]}
                  >
                    {option.label}
                  </Text>
                </TouchableOpacity>
              );
            })}
          </ScrollView>
        </View>

        <View style={styles.timeRow}>
          <View style={styles.timeColumn}>
            <Text style={[styles.timeLabel, themeStyles.timeLabel]}>Start Time</Text>
            <TouchableOpacity
              testID="book-now-start-time-button"
              accessibilityRole="button"
              activeOpacity={0.78}
              onPress={() => setTimeMode('start')}
              style={[styles.timeButton, themeStyles.timeButton]}
            >
              <Text style={[styles.timeValue, themeStyles.timeValue]}>
                {minutesToTimeLabel(startMinutes)}
              </Text>
            </TouchableOpacity>
          </View>

          <View style={styles.timeColumn}>
            <Text style={[styles.timeLabel, themeStyles.timeLabel]}>End Time</Text>
            <TouchableOpacity
              testID="book-now-end-time-button"
              accessibilityRole="button"
              activeOpacity={0.78}
              onPress={() => setTimeMode('end')}
              style={[styles.timeButton, themeStyles.timeButton]}
            >
              <Text style={[styles.timeValue, themeStyles.timeValue]}>
                {minutesToTimeLabel(endMinutes)}
              </Text>
            </TouchableOpacity>
          </View>
        </View>

        <View style={[styles.summary, themeStyles.summary]}>
          <Text style={[styles.sectionTitle, themeStyles.sectionTitle]}>Summary</Text>
          <View style={styles.summaryRow}>
            <Text style={[styles.summaryLabel, themeStyles.summaryLabel]}>Rate</Text>
            <Text style={[styles.summaryValue, themeStyles.summaryValue]}>
              {formatPrice(parking.priceFrom)}/hr
            </Text>
          </View>
          <View style={styles.summaryRow}>
            <Text style={[styles.summaryLabel, themeStyles.summaryLabel]}>Duration</Text>
            <Text style={[styles.summaryValue, themeStyles.summaryValue]}>
              {formatDurationLabel(durationHours)}
            </Text>
          </View>
          {minimumBookingDurationHours > 0 ? (
            <View style={styles.summaryRow}>
              <Text style={[styles.summaryLabel, themeStyles.summaryLabel]}>Minimum</Text>
              <Text style={[styles.summaryValue, themeStyles.summaryValue]}>
                {formatDurationLabel(minimumBookingDurationHours)}
              </Text>
            </View>
          ) : null}
          <View style={styles.summaryRow}>
            <Text style={[styles.summaryLabel, themeStyles.summaryLabel]}>Subtotal</Text>
            <Text style={[styles.summaryValue, themeStyles.summaryValue]}>
              {formatPrice(subtotal)}
            </Text>
          </View>
          <View style={[styles.totalRow, themeStyles.totalRow]}>
            <Text style={[styles.totalLabel, themeStyles.totalLabel]}>Total</Text>
            <Text style={[styles.totalLabel, themeStyles.totalLabel]}>{formatPrice(subtotal)}</Text>
          </View>
        </View>

        {errorMessage ? (
          <InlineErrorBanner
            testID="book-now-form-error"
            title="Booking unavailable"
            message={errorMessage}
          />
        ) : null}
      </ScrollView>

      <View style={[styles.footer, themeStyles.footer]}>
        <TouchableOpacity
          testID="book-now-confirm-button"
          accessibilityRole="button"
          activeOpacity={0.82}
          disabled={isSubmitting || isPaying}
          onPress={handleConfirmBooking}
          style={[
            styles.confirmButton,
            themeStyles.confirmButton,
            (isSubmitting || isPaying) && styles.buttonDisabled,
          ]}
        >
          {isSubmitting || isPaying ? (
            <ActivityIndicator color={theme.accentText} />
          ) : (
            <Text style={[styles.confirmButtonText, themeStyles.confirmButtonText]}>
              Confirm Booking
            </Text>
          )}
        </TouchableOpacity>

        <TouchableOpacity
          accessibilityRole="button"
          activeOpacity={0.75}
          onPress={() => router.back()}
          style={styles.cancelButton}
        >
          <Text style={[styles.cancelButtonText, themeStyles.cancelButtonText]}>Cancel</Text>
        </TouchableOpacity>
      </View>

      <SelectTimeModal
        selectedMinutes={timeMode === 'end' ? endMinutes : startMinutes}
        slots={modalSlots}
        visible={timeMode !== null}
        onApply={handleApplyTime}
        onCancel={() => setTimeMode(null)}
      />
    </SafeAreaView>
  );
}

function getBookNowThemeStyles(theme: ParklyThemePalette) {
  return {
    cancelButtonText: {
      color: theme.textSecondary,
    },
    confirmButton: {
      backgroundColor: theme.accent,
      shadowColor: theme.accent,
    },
    confirmButtonText: {
      color: theme.accentText,
    },
    dateChip: {
      backgroundColor: theme.inputBackground,
      borderColor: theme.inputBorder,
    },
    dateChipSelected: {
      backgroundColor: theme.accent,
      borderColor: theme.accent,
    },
    dateChipText: {
      color: theme.textPrimary,
    },
    dateChipTextSelected: {
      color: theme.accentText,
    },
    footer: {
      backgroundColor: theme.background,
      borderTopColor: theme.surfaceBorder,
    },
    header: {
      backgroundColor: theme.background,
      borderBottomColor: theme.surfaceBorder,
    },
    headerTitle: {
      color: theme.textPrimary,
    },
    linkText: {
      color: theme.accent,
    },
    screen: {
      backgroundColor: theme.background,
    },
    sectionTitle: {
      color: theme.textPrimary,
    },
    spotAddress: {
      color: theme.textSecondary,
    },
    spotCard: {
      backgroundColor: theme.surface,
      borderColor: theme.surfaceBorder,
    },
    spotImage: {
      backgroundColor: theme.inputBackground,
      borderColor: theme.inputBorder,
    },
    spotPrice: {
      color: theme.textPrimary,
    },
    spotTitle: {
      color: theme.textPrimary,
    },
    summary: {
      borderTopColor: theme.surfaceBorder,
    },
    summaryLabel: {
      color: theme.textSecondary,
    },
    summaryValue: {
      color: theme.textPrimary,
    },
    timeButton: {
      backgroundColor: theme.inputBackground,
      borderColor: theme.inputBorder,
    },
    timeLabel: {
      color: theme.textPrimary,
    },
    timeValue: {
      color: theme.textPrimary,
    },
    totalLabel: {
      color: theme.accent,
    },
    totalRow: {
      borderTopColor: theme.inputBorder,
    },
  };
}

const styles = StyleSheet.create({
  buttonDisabled: {
    opacity: 0.65,
  },
  cancelButton: {
    alignItems: 'center',
    justifyContent: 'center',
    paddingVertical: 8,
  },
  cancelButtonText: {
    color: '#8fa890',
    fontSize: 14,
    lineHeight: 20,
  },
  centered: {
    alignItems: 'center',
    justifyContent: 'center',
    paddingHorizontal: 24,
  },
  confirmButton: {
    alignItems: 'center',
    backgroundColor: '#38FF14',
    borderRadius: 16,
    elevation: 8,
    justifyContent: 'center',
    minHeight: 56,
    shadowColor: '#38FF14',
    shadowOffset: { width: 0, height: 10 },
    shadowOpacity: 0.25,
    shadowRadius: 16,
  },
  confirmButtonText: {
    color: '#0a0f0a',
    fontSize: 16,
    fontWeight: '800',
    lineHeight: 24,
  },
  dateChip: {
    alignItems: 'center',
    backgroundColor: '#0d1f0d',
    borderColor: '#244733',
    borderRadius: 999,
    borderWidth: 1,
    justifyContent: 'center',
    minHeight: 38,
    paddingHorizontal: 20,
  },
  dateChipSelected: {
    backgroundColor: '#38FF14',
    borderColor: '#38FF14',
  },
  dateChipText: {
    color: '#ffffff',
    fontSize: 14,
    lineHeight: 20,
  },
  dateChipTextSelected: {
    color: '#0a0f0a',
    fontWeight: '800',
  },
  dateChips: {
    gap: 8,
    paddingRight: 16,
  },
  footer: {
    backgroundColor: '#0d1f0d',
    borderTopColor: '#244733',
    borderTopWidth: 1,
    gap: 16,
    paddingBottom: 16,
    paddingHorizontal: 16,
    paddingTop: 16,
  },
  header: {
    alignItems: 'center',
    backgroundColor: '#0d1f0d',
    borderBottomColor: '#244733',
    borderBottomWidth: 1,
    flexDirection: 'row',
    gap: 16,
    paddingBottom: 17,
    paddingHorizontal: 16,
    paddingTop: 16,
  },
  headerButton: {
    alignItems: 'center',
    height: 32,
    justifyContent: 'center',
    width: 32,
  },
  headerTitle: {
    color: '#ffffff',
    fontSize: 20,
    fontWeight: '800',
    lineHeight: 28,
  },
  linkText: {
    color: '#38FF14',
    fontSize: 14,
    lineHeight: 20,
    textDecorationLine: 'underline',
  },
  main: {
    flex: 1,
  },
  mainContent: {
    gap: 24,
    padding: 16,
    paddingBottom: 32,
  },
  screen: {
    backgroundColor: '#0d1f0d',
    flex: 1,
  },
  section: {
    gap: 12,
  },
  sectionHeader: {
    alignItems: 'center',
    flexDirection: 'row',
    justifyContent: 'space-between',
  },
  sectionTitle: {
    color: '#ffffff',
    fontSize: 16,
    fontWeight: '800',
    lineHeight: 24,
  },
  spotAddress: {
    color: '#8fa890',
    fontSize: 14,
    lineHeight: 20,
  },
  spotCard: {
    backgroundColor: '#0d1f0d',
    borderColor: '#244733',
    borderRadius: 16,
    borderWidth: 1,
    flexDirection: 'row',
    gap: 16,
    padding: 16,
  },
  spotCopy: {
    flex: 1,
    justifyContent: 'center',
    minWidth: 0,
  },
  spotImage: {
    backgroundColor: '#162816',
    borderColor: '#244733',
    borderRadius: 12,
    borderWidth: 1,
    height: 80,
    width: 80,
  },
  spotPrice: {
    color: '#ffffff',
    fontSize: 16,
    fontWeight: '800',
    lineHeight: 24,
    marginTop: 4,
  },
  spotTitle: {
    color: '#ffffff',
    fontSize: 18,
    fontWeight: '800',
    lineHeight: 28,
  },
  summary: {
    borderTopColor: '#244733',
    borderTopWidth: 1,
    gap: 12,
    paddingTop: 17,
  },
  summaryLabel: {
    color: '#8fa890',
    fontSize: 14,
    lineHeight: 20,
  },
  summaryRow: {
    alignItems: 'center',
    flexDirection: 'row',
    justifyContent: 'space-between',
  },
  summaryValue: {
    color: '#ffffff',
    fontSize: 14,
    lineHeight: 20,
  },
  timeButton: {
    alignItems: 'center',
    backgroundColor: '#0d1f0d',
    borderColor: '#244733',
    borderRadius: 12,
    borderWidth: 1,
    justifyContent: 'center',
    marginTop: 4,
    minHeight: 54,
    paddingHorizontal: 12,
    paddingVertical: 13,
  },
  timeColumn: {
    flex: 1,
    minWidth: 0,
  },
  timeLabel: {
    color: '#ffffff',
    fontSize: 14,
    fontWeight: '800',
    lineHeight: 20,
  },
  timeRow: {
    flexDirection: 'row',
    gap: 16,
  },
  timeValue: {
    color: '#ffffff',
    fontSize: 18,
    lineHeight: 28,
    textAlign: 'center',
  },
  totalLabel: {
    color: '#38FF14',
    fontSize: 18,
    fontWeight: '800',
    lineHeight: 28,
  },
  totalRow: {
    alignItems: 'center',
    borderTopColor: '#162816',
    borderTopWidth: 1,
    flexDirection: 'row',
    justifyContent: 'space-between',
    paddingTop: 9,
  },
});
