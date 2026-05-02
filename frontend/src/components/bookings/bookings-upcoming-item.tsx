import { Feather } from '@expo/vector-icons';
import { Pressable, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { UpcomingBooking } from '@/services/bookings';

type Props = {
  booking: UpcomingBooking;
  onPress?: (booking: UpcomingBooking) => void;
};

function formatUpcomingTime(isoString: string): string {
  const date = new Date(isoString);
  const month = date.toLocaleString('en-US', { month: 'short' });
  const day = date.getDate();
  const time = date.toLocaleString('en-US', { hour: 'numeric', minute: '2-digit', hour12: true });
  return `${month} ${day} • ${time}`;
}

export function BookingsUpcomingItem({ booking, onPress }: Props) {
  const { theme } = useParklyTheme();

  const isConfirmed = booking.status === 'confirmed';
  const statusBorderColor = isConfirmed ? theme.accent : theme.warningBorder;
  const statusText = isConfirmed ? theme.accent : theme.warningIcon;
  const statusLabel = isConfirmed ? 'Confirmed' : 'Pending';

  return (
    <Pressable
      accessibilityRole="button"
      className="flex-row items-start rounded-[12px] border p-3"
      style={({ pressed }) => ({
        backgroundColor: theme.inputBackground,
        borderColor: theme.inputBorder,
        opacity: pressed ? 0.85 : 1,
      })}
      onPress={() => onPress?.(booking)}
    >
      {/* Thumbnail */}
      <View
        className="items-center justify-center overflow-hidden rounded-[8px]"
        style={{ backgroundColor: theme.surface, height: 80, width: 80 }}
      >
        <Feather name="image" size={24} color={theme.textSecondary} />
      </View>

      <View
        style={{
          flex: 1,
          justifyContent: 'space-between',
          marginLeft: 12,
          minWidth: 0,
          paddingVertical: 4,
          alignSelf: 'stretch',
        }}
      >
        {/* Title + status row */}
        <View>
          <View
            style={{
              flexDirection: 'row',
              alignItems: 'flex-start',
              justifyContent: 'space-between',
              marginBottom: 2,
            }}
          >
            <Text
              numberOfLines={1}
              className="font-bold"
              style={{
                color: theme.textPrimary,
                flex: 1,
                fontSize: 14,
                lineHeight: 20,
                marginRight: 8,
              }}
            >
              {booking.parkingTitle}
            </Text>
            <View
              className="rounded-full border px-2 py-0.5"
              style={{ borderColor: statusBorderColor, flexShrink: 0 }}
            >
              <Text
                className="font-bold"
                style={{ color: statusText, fontSize: 12, lineHeight: 16 }}
              >
                {statusLabel}
              </Text>
            </View>
          </View>

          {/* Address */}
          <Text
            numberOfLines={1}
            style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16 }}
          >
            {booking.addressShort}
          </Text>
        </View>

        {/* Date + price row */}
        <View
          style={{
            flexDirection: 'row',
            alignItems: 'flex-end',
            justifyContent: 'space-between',
            marginTop: 8,
          }}
        >
          <View style={{ flexDirection: 'row', alignItems: 'center', gap: 4 }}>
            <Feather name="calendar" size={11} color={theme.textSecondary} />
            <Text style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16 }}>
              {formatUpcomingTime(booking.startTime)}
            </Text>
          </View>
          <Text
            className="font-bold"
            style={{ color: theme.textPrimary, fontSize: 14, lineHeight: 20 }}
          >
            ${booking.price.toFixed(2)}
          </Text>
        </View>
      </View>
    </Pressable>
  );
}
