import { Feather } from '@expo/vector-icons';
import * as Linking from 'expo-linking';
import { useEffect, useState } from 'react';
import { Platform, Pressable, Text, View } from 'react-native';
import MapView, { Marker } from 'react-native-maps';

import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { ActiveBooking } from '@/services/bookings';

type Props = {
  booking: ActiveBooking;
  onContactPress?: () => void;
  onNavigatePress?: () => void;
};

const CARD_BACKGROUND = '#162816';
const CARD_BORDER = '#244733';
const DARK_BUTTON_BACKGROUND = '#082614';
const PRIMARY_ACTION = '#38FF14';
const PRIMARY_ACTION_TEXT = '#0a0f0a';
const HERO_BUTTON_HEIGHT = 56;
const HERO_BUTTON_RADIUS = 16;
const HERO_BUTTON_GAP = 16;

function secondsUntil(isoTime: string): number {
  return Math.max(0, Math.floor((new Date(isoTime).getTime() - Date.now()) / 1000));
}

function formatCountdown(totalSeconds: number): string {
  const h = Math.floor(totalSeconds / 3600);
  const m = Math.floor((totalSeconds % 3600) / 60);
  const s = totalSeconds % 60;
  return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}

function hasParkingCoordinate(
  booking: ActiveBooking,
): booking is ActiveBooking & { latitude: number; longitude: number } {
  return (
    typeof booking.latitude === 'number' &&
    Number.isFinite(booking.latitude) &&
    booking.latitude >= -90 &&
    booking.latitude <= 90 &&
    typeof booking.longitude === 'number' &&
    Number.isFinite(booking.longitude) &&
    booking.longitude >= -180 &&
    booking.longitude <= 180
  );
}

function buildParkingDirectionsUrls(latitude: number, longitude: number): string[] {
  const destination = `${latitude},${longitude}`;
  const encodedDestination = encodeURIComponent(destination);
  const googleDirectionsUrl = `https://www.google.com/maps/dir/?api=1&destination=${encodedDestination}&travelmode=driving`;

  if (Platform.OS === 'ios') {
    return [`http://maps.apple.com/?daddr=${encodedDestination}&dirflg=d`, googleDirectionsUrl];
  }

  if (Platform.OS === 'android') {
    return [`google.navigation:q=${encodedDestination}&mode=d`, googleDirectionsUrl];
  }

  return [googleDirectionsUrl];
}

async function openParkingDirections(latitude: number, longitude: number) {
  const urls = buildParkingDirectionsUrls(latitude, longitude);

  for (const url of urls) {
    try {
      if (await Linking.canOpenURL(url)) {
        // nosemgrep: expo-unvalidated-linking-openurl
        await Linking.openURL(url);
        return;
      }
    } catch {
      // Try the next maps URL if this platform rejects the scheme.
    }
  }

  try {
    // nosemgrep: expo-unvalidated-linking-openurl
    await Linking.openURL(urls[urls.length - 1]!);
  } catch {
    // External map launch failure should not crash the booking screen.
  }
}

export function BookingsActiveHeroCard({ booking, onContactPress, onNavigatePress }: Props) {
  const { theme } = useParklyTheme();
  const [remaining, setRemaining] = useState(() => secondsUntil(booking.endTime));
  const hasCoordinate = hasParkingCoordinate(booking);
  const parkingCoordinate = hasCoordinate
    ? {
        latitude: booking.latitude,
        longitude: booking.longitude,
      }
    : null;
  const parkingRegion = parkingCoordinate
    ? {
        latitude: parkingCoordinate.latitude,
        longitude: parkingCoordinate.longitude,
        latitudeDelta: 0.018,
        longitudeDelta: 0.018,
      }
    : null;

  useEffect(() => {
    const id = setInterval(() => {
      setRemaining(secondsUntil(booking.endTime));
    }, 1000);
    return () => clearInterval(id);
  }, [booking.endTime]);

  const handleNavigatePress = () => {
    if (onNavigatePress) {
      onNavigatePress();
      return;
    }

    if (!parkingCoordinate) {
      return;
    }

    void openParkingDirections(parkingCoordinate.latitude, parkingCoordinate.longitude);
  };

  return (
    <View
      className="overflow-hidden rounded-[16px] border"
      style={{
        backgroundColor: CARD_BACKGROUND,
        borderColor: CARD_BORDER,
        shadowColor: '#000000',
        shadowOffset: { width: 0, height: 1 },
        shadowOpacity: 0.18,
        shadowRadius: 2,
        elevation: 2,
      }}
    >
      <View
        className="items-center justify-center overflow-hidden"
        style={{ backgroundColor: theme.inputBackground, height: 192 }}
      >
        {parkingCoordinate && parkingRegion ? (
          <MapView
            key={`${parkingCoordinate.latitude}:${parkingCoordinate.longitude}`}
            style={{ bottom: 0, left: 0, position: 'absolute', right: 0, top: 0 }}
            initialRegion={parkingRegion}
            region={parkingRegion}
            showsUserLocation={false}
            followsUserLocation={false}
            showsMyLocationButton={false}
            scrollEnabled={false}
            zoomEnabled={false}
            rotateEnabled={false}
            pitchEnabled={false}
            toolbarEnabled={false}
            pointerEvents="none"
          >
            <Marker coordinate={parkingCoordinate}>
              <View
                className="items-center justify-center rounded-full"
                style={{
                  backgroundColor: PRIMARY_ACTION,
                  borderColor: '#ffffff',
                  borderWidth: 2,
                  height: 32,
                  shadowColor: PRIMARY_ACTION,
                  shadowOffset: { width: 0, height: 0 },
                  shadowOpacity: 0.38,
                  shadowRadius: 12,
                  width: 32,
                  elevation: 6,
                }}
              >
                <Feather name="map-pin" size={17} color={PRIMARY_ACTION_TEXT} />
              </View>
            </Marker>
          </MapView>
        ) : (
          <Feather name="map" size={48} color={theme.textSecondary} />
        )}

        <View
          className="absolute bottom-0 left-0 right-0"
          style={{ backgroundColor: 'rgba(10, 15, 10, 0.5)', height: 76 }}
        />

        {booking.entryCode ? (
          <View
            className="absolute left-4 top-4 rounded-[8px] border px-3 py-1.5"
            style={{
              backgroundColor: CARD_BORDER,
              borderColor: CARD_BORDER,
            }}
          >
            <Text style={{ color: PRIMARY_ACTION, fontSize: 12, lineHeight: 16 }}>
              Entry Code:{' '}
              <Text className="font-bold" style={{ color: '#ffffff', letterSpacing: 1.2 }}>
                {booking.entryCode}
              </Text>
            </Text>
          </View>
        ) : null}

        <View className="absolute bottom-4 left-4 right-4">
          <Text
            numberOfLines={1}
            className="font-bold"
            style={{ color: '#ffffff', fontSize: 20, lineHeight: 25 }}
          >
            {booking.parkingTitle}
          </Text>
          <Text
            numberOfLines={1}
            style={{ color: theme.textSecondary, fontSize: 14, lineHeight: 20, marginTop: 2 }}
          >
            {booking.addressShort}
            {booking.addressDetail ? ` • ${booking.addressDetail}` : ''}
          </Text>
        </View>
      </View>

      <View className="gap-6 p-5">
        <View className="flex-row items-center justify-between">
          <View>
            <Text style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16 }}>
              Time Remaining
            </Text>
            <Text
              className="mt-1 font-bold"
              style={{
                color: theme.accent,
                fontFamily: 'monospace',
                fontSize: 24,
                letterSpacing: -0.6,
                lineHeight: 32,
              }}
            >
              {formatCountdown(remaining)}
            </Text>
          </View>
          <View
            className="items-center justify-center rounded-full"
            style={{ backgroundColor: DARK_BUTTON_BACKGROUND, height: 40, width: 40 }}
          >
            <Feather name="clock" size={20} color={PRIMARY_ACTION} />
          </View>
        </View>

        <View
          style={{
            alignSelf: 'stretch',
            flexDirection: 'row',
            gap: HERO_BUTTON_GAP,
            justifyContent: 'center',
            width: '100%',
          }}
        >
          <View style={{ flex: 1, minWidth: 0 }}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Navigate to parking"
              style={({ pressed }) => ({
                opacity: pressed ? 0.8 : 1,
                width: '100%',
              })}
              onPress={handleNavigatePress}
            >
              <View
                style={{
                  alignItems: 'center',
                  backgroundColor: PRIMARY_ACTION,
                  borderRadius: HERO_BUTTON_RADIUS,
                  flexDirection: 'row',
                  height: HERO_BUTTON_HEIGHT,
                  justifyContent: 'center',
                  paddingHorizontal: 8,
                  width: '100%',
                }}
              >
                <Feather name="navigation" size={22} color={PRIMARY_ACTION_TEXT} />
                <Text
                  className="font-bold"
                  style={{
                    color: PRIMARY_ACTION_TEXT,
                    fontSize: 18,
                    lineHeight: 26,
                    marginLeft: 10,
                  }}
                >
                  Navigate
                </Text>
              </View>
            </Pressable>
          </View>

          <View style={{ flex: 1, minWidth: 0 }}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Contact host"
              style={({ pressed }) => ({
                opacity: pressed ? 0.8 : 1,
                width: '100%',
              })}
              onPress={onContactPress}
            >
              <View
                style={{
                  alignItems: 'center',
                  backgroundColor: DARK_BUTTON_BACKGROUND,
                  borderColor: CARD_BORDER,
                  borderRadius: HERO_BUTTON_RADIUS,
                  borderWidth: 1,
                  flexDirection: 'row',
                  height: HERO_BUTTON_HEIGHT,
                  justifyContent: 'center',
                  paddingHorizontal: 8,
                  width: '100%',
                }}
              >
                <Feather name="phone" size={21} color={theme.textPrimary} />
                <Text
                  className="font-semibold"
                  style={{
                    color: theme.textPrimary,
                    fontSize: 18,
                    lineHeight: 26,
                    marginLeft: 10,
                  }}
                >
                  Contact
                </Text>
              </View>
            </Pressable>
          </View>
        </View>
      </View>
    </View>
  );
}
