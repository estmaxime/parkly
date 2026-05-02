import * as Linking from 'expo-linking';
import { Platform } from 'react-native';

import type { ActiveBooking } from '@/services/bookings';

export function secondsUntil(isoTime: string): number {
  return Math.max(0, Math.floor((new Date(isoTime).getTime() - Date.now()) / 1000));
}

export function formatCountdown(totalSeconds: number): string {
  const h = Math.floor(totalSeconds / 3600);
  const m = Math.floor((totalSeconds % 3600) / 60);
  const s = totalSeconds % 60;
  return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}

export async function openParkingDirections(latitude: number, longitude: number) {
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

export function hasParkingCoordinate(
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

export function formatOwnerBookingDateTime(startTime: string, endTime: string): string {
  const start = new Date(startTime);
  const end = new Date(endTime);
  const now = new Date();
  const tomorrow = new Date(now);
  tomorrow.setDate(now.getDate() + 1);

  const isSameDay = (a: Date, b: Date) =>
    a.getFullYear() === b.getFullYear() &&
    a.getMonth() === b.getMonth() &&
    a.getDate() === b.getDate();

  const formatTime = (d: Date) =>
    d.toLocaleTimeString('en-US', { hour: 'numeric', minute: '2-digit', hour12: true });

  const formatShortDate = (d: Date) =>
    d.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });

  let dayLabel: string;
  if (isSameDay(start, now)) {
    dayLabel = 'Today';
  } else if (isSameDay(start, tomorrow)) {
    dayLabel = 'Tomorrow';
  } else {
    dayLabel = formatShortDate(start);
  }

  return `${dayLabel}, ${formatTime(start)} – ${formatTime(end)}`;
}

export function buildParkingDirectionsUrls(latitude: number, longitude: number): string[] {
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
