import { Feather } from '@expo/vector-icons';
import { type Href, Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { StyleSheet, Text, TouchableOpacity, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import type { ParklyThemePalette } from '@/constants/theme';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { readRouteNumberParam, readRouteStringParam } from '@/utils/booking-flow';
import { openParkingDirections } from '@/utils/bookings';

type FinishBookingRouteParams = {
  addressShort?: string | string[];
  bookingId?: string | string[];
  dateLabel?: string | string[];
  latitude?: string | string[];
  longitude?: string | string[];
  parkingId?: string | string[];
  timeRange?: string | string[];
  title?: string | string[];
};

export default function FinishBookingScreen() {
  const router = useRouter();
  const params = useLocalSearchParams<FinishBookingRouteParams>();
  const { theme } = useParklyTheme();
  const themeStyles = getFinishBookingThemeStyles(theme);
  const title = readRouteStringParam(params.title) ?? 'Parking spot';
  const addressShort = readRouteStringParam(params.addressShort) ?? 'Parking address';
  const dateLabel = readRouteStringParam(params.dateLabel) ?? '';
  const timeRange = readRouteStringParam(params.timeRange) ?? '';
  const bookingId = readRouteStringParam(params.bookingId);
  const latitude = readRouteNumberParam(params.latitude);
  const longitude = readRouteNumberParam(params.longitude);
  const canNavigate = latitude != null && longitude != null;

  const handleNavigate = async () => {
    /* istanbul ignore else -- the Navigate control is disabled when coordinates are unavailable. */
    if (canNavigate) {
      await openParkingDirections(latitude, longitude);
    }
  };

  const handleViewDetails = () => {
    if (!bookingId) {
      router.push('/(tabs)/bookings' as Href);
      return;
    }

    router.push({
      pathname: '/booking/[id]',
      params: {
        id: bookingId,
      },
    } as unknown as Href);
  };

  return (
    <SafeAreaView
      testID="finish-booking-screen"
      style={[styles.screen, themeStyles.screen]}
      edges={['top', 'bottom']}
    >
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style={theme.statusBarStyle} />

      <View style={styles.content}>
        <View style={[styles.successBadge, themeStyles.successBadge]}>
          <Feather name="check" size={40} color={theme.accent} />
        </View>

        <Text style={[styles.title, themeStyles.title]}>Booking waiting for approval</Text>

        <View
          testID="finish-booking-summary-card"
          style={[styles.summaryCard, themeStyles.summaryCard]}
        >
          <View style={styles.parkingRow}>
            <View style={[styles.parkingIcon, themeStyles.parkingIcon]}>
              <Text style={[styles.parkingIconText, themeStyles.parkingIconText]}>P</Text>
            </View>

            <View style={styles.parkingCopy}>
              <Text numberOfLines={1} style={[styles.parkingTitle, themeStyles.parkingTitle]}>
                {title}
              </Text>
              <View style={styles.addressRow}>
                <Feather name="map-pin" size={12} color={theme.textSecondary} />
                <Text numberOfLines={1} style={[styles.addressText, themeStyles.addressText]}>
                  {addressShort}
                </Text>
              </View>
            </View>
          </View>

          <View style={[styles.divider, themeStyles.divider]} />

          <View style={styles.detailRows}>
            <View style={styles.detailRow}>
              <View style={styles.detailLabelRow}>
                <Feather name="calendar" size={15} color={theme.textSecondary} />
                <Text style={[styles.detailLabel, themeStyles.detailLabel]}>Date</Text>
              </View>
              <Text numberOfLines={1} style={[styles.detailValue, themeStyles.detailValue]}>
                {dateLabel}
              </Text>
            </View>

            <View style={styles.detailRow}>
              <View style={styles.detailLabelRow}>
                <Feather name="clock" size={15} color={theme.textSecondary} />
                <Text style={[styles.detailLabel, themeStyles.detailLabel]}>Time</Text>
              </View>
              <Text numberOfLines={1} style={[styles.detailValue, themeStyles.detailValue]}>
                {timeRange}
              </Text>
            </View>
          </View>
        </View>

        <View style={styles.actions}>
          <TouchableOpacity
            testID="finish-booking-navigate-button"
            accessibilityRole="button"
            activeOpacity={0.82}
            disabled={!canNavigate}
            onPress={handleNavigate}
            style={[
              styles.primaryButton,
              themeStyles.primaryButton,
              !canNavigate && styles.disabledButton,
            ]}
          >
            <Feather name="navigation" size={18} color={theme.accentText} />
            <Text style={[styles.primaryButtonText, themeStyles.primaryButtonText]}>Navigate</Text>
          </TouchableOpacity>

          <TouchableOpacity
            testID="finish-booking-details-button"
            accessibilityRole="button"
            activeOpacity={0.75}
            onPress={handleViewDetails}
            style={[styles.secondaryButton, themeStyles.secondaryButton]}
          >
            <Text style={[styles.secondaryButtonText, themeStyles.secondaryButtonText]}>
              View booking details
            </Text>
          </TouchableOpacity>

          <TouchableOpacity
            testID="finish-booking-done-button"
            accessibilityRole="button"
            activeOpacity={0.75}
            onPress={() => router.replace('/(tabs)/bookings' as Href)}
            style={styles.doneButton}
          >
            <Text style={[styles.doneButtonText, themeStyles.doneButtonText]}>Done</Text>
          </TouchableOpacity>
        </View>
      </View>
    </SafeAreaView>
  );
}

function getFinishBookingThemeStyles(theme: ParklyThemePalette) {
  return {
    addressText: {
      color: theme.textSecondary,
    },
    detailLabel: {
      color: theme.textSecondary,
    },
    detailValue: {
      color: theme.textPrimary,
    },
    divider: {
      backgroundColor: theme.surfaceBorder,
    },
    doneButtonText: {
      color: theme.accent,
    },
    parkingIcon: {
      backgroundColor: theme.inputBackground,
      borderColor: theme.surfaceBorder,
    },
    parkingIconText: {
      color: theme.accent,
    },
    parkingTitle: {
      color: theme.textPrimary,
    },
    primaryButton: {
      backgroundColor: theme.accent,
      shadowColor: theme.accent,
    },
    primaryButtonText: {
      color: theme.accentText,
    },
    screen: {
      backgroundColor: theme.background,
    },
    secondaryButton: {
      backgroundColor: theme.inputBackground,
      borderColor: theme.surfaceBorder,
    },
    secondaryButtonText: {
      color: theme.textPrimary,
    },
    successBadge: {
      backgroundColor: theme.accentSoft,
      borderColor: theme.accent,
    },
    summaryCard: {
      backgroundColor: theme.surface,
      borderColor: theme.surfaceBorder,
    },
    title: {
      color: theme.textPrimary,
    },
  };
}

const styles = StyleSheet.create({
  actions: {
    gap: 16,
    width: '100%',
  },
  addressRow: {
    alignItems: 'center',
    flexDirection: 'row',
    gap: 4,
    marginTop: 2,
  },
  addressText: {
    color: '#8fa890',
    flex: 1,
    fontSize: 14,
    lineHeight: 20,
  },
  content: {
    alignItems: 'center',
    flex: 1,
    justifyContent: 'center',
    paddingHorizontal: 24,
  },
  detailLabel: {
    color: '#8fa890',
    fontSize: 14,
    fontWeight: '600',
    lineHeight: 20,
  },
  detailLabelRow: {
    alignItems: 'center',
    flexDirection: 'row',
    gap: 8,
  },
  detailRow: {
    alignItems: 'center',
    flexDirection: 'row',
    justifyContent: 'space-between',
  },
  detailRows: {
    gap: 16,
  },
  detailValue: {
    color: '#ffffff',
    flexShrink: 1,
    fontSize: 16,
    fontWeight: '700',
    lineHeight: 24,
    marginLeft: 12,
    textAlign: 'right',
  },
  disabledButton: {
    opacity: 0.5,
  },
  divider: {
    backgroundColor: 'rgba(255, 255, 255, 0.08)',
    height: 1,
    marginVertical: 20,
    width: '100%',
  },
  doneButton: {
    alignItems: 'center',
    justifyContent: 'center',
    paddingTop: 24,
  },
  doneButtonText: {
    color: '#38FF14',
    fontSize: 14,
    fontWeight: '800',
    lineHeight: 20,
  },
  parkingCopy: {
    flex: 1,
    minWidth: 0,
  },
  parkingIcon: {
    alignItems: 'center',
    borderWidth: 1,
    borderRadius: 12,
    height: 64,
    justifyContent: 'center',
    width: 64,
  },
  parkingIconText: {
    color: '#38FF14',
    fontSize: 24,
    fontWeight: '900',
  },
  parkingRow: {
    flexDirection: 'row',
    gap: 16,
  },
  parkingTitle: {
    color: '#38FF14',
    fontSize: 20,
    fontWeight: '800',
    lineHeight: 28,
  },
  primaryButton: {
    alignItems: 'center',
    backgroundColor: '#38FF14',
    borderRadius: 12,
    elevation: 8,
    flexDirection: 'row',
    gap: 8,
    height: 56,
    justifyContent: 'center',
    shadowColor: '#38FF14',
    shadowOffset: { width: 0, height: 8 },
    shadowOpacity: 0.24,
    shadowRadius: 14,
    width: '100%',
  },
  primaryButtonText: {
    color: '#0a0f0a',
    fontSize: 16,
    fontWeight: '800',
    lineHeight: 24,
  },
  screen: {
    backgroundColor: '#0d1f0d',
    flex: 1,
  },
  secondaryButton: {
    alignItems: 'center',
    borderRadius: 12,
    borderWidth: 1,
    height: 56,
    justifyContent: 'center',
  },
  secondaryButtonText: {
    color: '#ffffff',
    fontSize: 16,
    fontWeight: '700',
    lineHeight: 24,
  },
  successBadge: {
    alignItems: 'center',
    backgroundColor: '#082614',
    borderColor: '#183426',
    borderRadius: 999,
    borderWidth: 1,
    height: 96,
    justifyContent: 'center',
    marginBottom: 28,
    shadowColor: '#38FF14',
    shadowOffset: { width: 0, height: 0 },
    shadowOpacity: 0.22,
    shadowRadius: 18,
    width: 96,
  },
  summaryCard: {
    backgroundColor: '#0d1f0d',
    borderColor: 'rgba(255, 255, 255, 0.08)',
    borderRadius: 16,
    borderWidth: 1,
    elevation: 10,
    marginBottom: 32,
    marginTop: 32,
    maxWidth: 400,
    padding: 24,
    shadowColor: '#000000',
    shadowOffset: { width: 0, height: 20 },
    shadowOpacity: 0.1,
    shadowRadius: 25,
    width: '100%',
  },
  title: {
    color: '#ffffff',
    fontSize: 30,
    fontWeight: '800',
    letterSpacing: -0.75,
    lineHeight: 36,
    textAlign: 'center',
  },
});
