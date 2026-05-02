import { Feather } from '@expo/vector-icons';
import { useEffect, useState } from 'react';
import { Pressable, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { ActiveBooking } from '@/services/bookings';

type Props = {
  booking: ActiveBooking;
  onContactPress?: () => void;
  onNavigatePress?: () => void;
};

function secondsUntil(isoTime: string): number {
  return Math.max(0, Math.floor((new Date(isoTime).getTime() - Date.now()) / 1000));
}

function formatCountdown(totalSeconds: number): string {
  const h = Math.floor(totalSeconds / 3600);
  const m = Math.floor((totalSeconds % 3600) / 60);
  const s = totalSeconds % 60;
  return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}

export function BookingsActiveHeroCard({ booking, onContactPress, onNavigatePress }: Props) {
  const { theme } = useParklyTheme();
  const [remaining, setRemaining] = useState(() => secondsUntil(booking.endTime));

  useEffect(() => {
    const id = setInterval(() => {
      setRemaining(secondsUntil(booking.endTime));
    }, 1000);
    return () => clearInterval(id);
  }, [booking.endTime]);

  return (
    <View
      className="overflow-hidden rounded-[16px] border"
      style={{ backgroundColor: theme.surface, borderColor: theme.surfaceBorder }}
    >
      {/* Image / map area */}
      <View
        className="items-center justify-center"
        style={{ backgroundColor: theme.inputBackground, height: 192 }}
      >
        <Feather name="map" size={48} color={theme.textSecondary} />

        {/* Entry code overlay */}
        <View
          className="absolute left-4 top-4 flex-row items-center rounded-[8px] px-3 py-1.5"
          style={{ backgroundColor: theme.surfaceBorder }}
        >
          <Text style={{ color: theme.textSecondary, fontSize: 12 }}>{'Entry Code: '}</Text>
          <Text
            className="font-bold"
            style={{ color: theme.textPrimary, fontSize: 12, letterSpacing: 1.2 }}
          >
            {booking.entryCode}
          </Text>
        </View>

        {/* Address overlay */}
        <View className="absolute bottom-4 left-4 right-4">
          <Text
            numberOfLines={1}
            className="font-bold"
            style={{ color: theme.textPrimary, fontSize: 20, lineHeight: 25 }}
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

      {/* Details & actions */}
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
            style={{ backgroundColor: theme.inputBackground, height: 40, width: 40 }}
          >
            <Feather name="clock" size={20} color={theme.accent} />
          </View>
        </View>

        <View style={{ flexDirection: 'row', gap: 12 }}>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Navigate to parking"
            className="flex-1 flex-row items-center justify-center rounded-[12px]"
            style={({ pressed }) => ({
              backgroundColor: theme.accent,
              opacity: pressed ? 0.8 : 1,
              paddingHorizontal: 28,
              paddingVertical: 13,
            })}
            onPress={onNavigatePress}
          >
            <Feather name="navigation" size={15} color={theme.accentText} />
            <Text
              className="font-bold"
              style={{ color: theme.accentText, fontSize: 16, lineHeight: 24, marginLeft: 8 }}
            >
              Navigate
            </Text>
          </Pressable>

          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Contact host"
            className="flex-1 flex-row items-center justify-center rounded-[12px] border"
            style={({ pressed }) => ({
              backgroundColor: theme.surface,
              borderColor: theme.surfaceBorder,
              opacity: pressed ? 0.8 : 1,
              paddingHorizontal: 28,
              paddingVertical: 13,
            })}
            onPress={onContactPress}
          >
            <Feather name="phone" size={15} color={theme.textPrimary} />
            <Text
              className="font-semibold"
              style={{ color: theme.textPrimary, fontSize: 16, lineHeight: 24, marginLeft: 8 }}
            >
              Contact
            </Text>
          </Pressable>
        </View>
      </View>
    </View>
  );
}
