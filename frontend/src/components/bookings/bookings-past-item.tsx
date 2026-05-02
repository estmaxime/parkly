import { Feather } from '@expo/vector-icons';
import { Pressable, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { PastBooking } from '@/services/bookings';

type Props = {
  booking: PastBooking;
  onBookAgainPress?: (booking: PastBooking) => void;
  onViewDetailsPress?: (booking: PastBooking) => void;
};

function formatPastTimeRange(startIso: string, endIso: string): string {
  const start = new Date(startIso);
  const end = new Date(endIso);
  const month = start.toLocaleString('en-US', { month: 'short' });
  const day = start.getDate();
  const startHH = String(start.getHours()).padStart(2, '0');
  const startMM = String(start.getMinutes()).padStart(2, '0');
  const endHH = String(end.getHours()).padStart(2, '0');
  const endMM = String(end.getMinutes()).padStart(2, '0');
  return `${month} ${day} • ${startHH}:${startMM}–${endHH}:${endMM}`;
}

export function BookingsPastItem({ booking, onBookAgainPress, onViewDetailsPress }: Props) {
  const { theme } = useParklyTheme();

  const isCompleted = booking.status === 'completed';
  const statusBg = theme.inputBackground;
  const statusText = isCompleted ? theme.accent : theme.textSecondary;
  const statusLabel = isCompleted ? 'COMPLETED' : 'CANCELED';

  return (
    <View
      className="rounded-[16px] border"
      style={{
        backgroundColor: theme.surface,
        borderColor: theme.surfaceBorder,
        opacity: booking.status === 'canceled' ? 0.8 : 1,
      }}
    >
      {/* Content row */}
      <View className="flex-row items-start gap-3 p-3">
        {/* Thumbnail */}
        <View
          className="items-center justify-center overflow-hidden rounded-[12px]"
          style={{
            backgroundColor: theme.inputBackground,
            height: 80,
            opacity: booking.status === 'canceled' ? 0.7 : 1,
            width: 80,
          }}
        >
          <Feather name="image" size={24} color={theme.textSecondary} />
        </View>

        <View className="min-w-0 flex-1 self-stretch justify-center">
          {/* Title + status row */}
          <View className="mb-1 flex-row items-start justify-between">
            <Text
              numberOfLines={1}
              className="font-bold"
              style={{
                color: theme.textPrimary,
                flex: 1,
                fontSize: 16,
                lineHeight: 24,
                marginRight: 8,
              }}
            >
              {booking.parkingTitle}
            </Text>
            <View
              className="rounded-[4px] px-2 py-0.5"
              style={{ backgroundColor: statusBg, flexShrink: 0 }}
            >
              <Text
                className="font-bold"
                style={{ color: statusText, fontSize: 10, letterSpacing: 0.25, lineHeight: 15 }}
              >
                {statusLabel}
              </Text>
            </View>
          </View>

          {/* Address */}
          <Text
            numberOfLines={1}
            style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16, marginBottom: 4 }}
          >
            {booking.addressFull}
          </Text>

          {/* Date range */}
          <View className="flex-row items-center gap-1">
            <Feather name="clock" size={13} color={theme.textPrimary} />
            <Text style={{ color: theme.textPrimary, fontSize: 12, lineHeight: 16 }}>
              {formatPastTimeRange(booking.startTime, booking.endTime)}
            </Text>
          </View>
        </View>
      </View>

      {/* Action buttons */}
      <View
        className="flex-row gap-2 px-3 pb-3 pt-2"
        style={{ borderColor: theme.surfaceBorder, borderTopWidth: 1 }}
      >
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="View booking details"
          className="flex-1 items-center justify-center rounded-[8px] py-2"
          style={({ pressed }) => ({
            backgroundColor: theme.inputBackground,
            opacity: pressed ? 0.75 : 1,
          })}
          onPress={() => onViewDetailsPress?.(booking)}
        >
          <Text
            className="font-bold"
            style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16 }}
          >
            View Details
          </Text>
        </Pressable>

        {isCompleted && (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Book this parking again"
            className="flex-1 items-center justify-center rounded-[8px] py-2"
            style={({ pressed }) => ({
              backgroundColor: theme.inputBackground,
              opacity: pressed ? 0.75 : 1,
            })}
            onPress={() => onBookAgainPress?.(booking)}
          >
            <Text
              className="font-bold"
              style={{ color: theme.accent, fontSize: 12, lineHeight: 16 }}
            >
              Book Again
            </Text>
          </Pressable>
        )}
      </View>
    </View>
  );
}
