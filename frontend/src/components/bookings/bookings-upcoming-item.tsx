import { Feather } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { Pressable, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { UpcomingBooking } from '@/services/bookings';

type Props = {
  booking: UpcomingBooking;
  onPress?: (booking: UpcomingBooking) => void;
  testID?: string;
};

const PENDING_BADGE_BACKGROUND = 'rgba(234, 179, 8, 0.16)';

const FALLBACK_THUMBNAILS = [
  require('@/assets/images/garage-spot.png'),
  require('@/assets/images/parking-spot.png'),
  require('@/assets/images/driveway.png'),
];

function formatUpcomingTime(isoString: string): string {
  const date = new Date(isoString);
  if (!Number.isFinite(date.getTime())) {
    return 'Unavailable';
  }

  const month = date.toLocaleString('en-US', { month: 'short' });
  const day = date.getDate();
  const time = date.toLocaleString('en-US', { hour: 'numeric', minute: '2-digit', hour12: true });
  return `${month} ${day} • ${time}`;
}

export function BookingsUpcomingItem({ booking, onPress, testID }: Props) {
  const { theme } = useParklyTheme();

  const isActive = booking.status === 'active';
  const isConfirmed = booking.status === 'confirmed';
  const statusBackground = isConfirmed || isActive ? theme.accentSoft : PENDING_BADGE_BACKGROUND;
  const statusText = isConfirmed || isActive ? theme.accent : theme.warningIcon;
  const statusLabel = isActive ? 'Active' : isConfirmed ? 'Confirmed' : 'Pending';
  const timeIcon = isActive ? 'clock' : 'calendar';
  const timeLabel = isActive
    ? `Ends ${formatUpcomingTime(booking.endTime)}`
    : formatUpcomingTime(booking.startTime);
  const thumbnailSource = booking.thumbnailUrl
    ? { uri: booking.thumbnailUrl }
    : FALLBACK_THUMBNAILS[0];

  return (
    <Pressable
      testID={testID}
      accessibilityRole="button"
      style={({ pressed }) => ({
        opacity: pressed ? 0.85 : 1,
        width: '100%',
      })}
      onPress={() => onPress?.(booking)}
    >
      <View
        className="flex-row items-start rounded-[12px] p-[13px]"
        style={{
          backgroundColor: theme.surface,
          borderColor: theme.surfaceBorder,
          borderWidth: 1.25,
          shadowColor: '#000000',
          shadowOffset: { width: 0, height: 1 },
          shadowOpacity: 0.05,
          shadowRadius: 1,
          width: '100%',
          elevation: 2,
        }}
      >
        <Image
          key={booking.thumbnailUrl ?? 'booking-placeholder'}
          source={thumbnailSource}
          contentFit="cover"
          cachePolicy="none"
          style={{
            backgroundColor: theme.inputBackground,
            borderRadius: 8,
            height: 80,
            width: 80,
          }}
        />

        <View
          style={{
            alignSelf: 'stretch',
            flex: 1,
            justifyContent: 'space-between',
            marginLeft: 12,
            minWidth: 0,
            paddingVertical: 4,
          }}
        >
          <View>
            <View className="mb-0.5 flex-row items-start justify-between">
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
                className="rounded-full px-2 py-0.5"
                style={{ backgroundColor: statusBackground, flexShrink: 0 }}
              >
                <Text
                  className="font-bold"
                  style={{ color: statusText, fontSize: 12, lineHeight: 16 }}
                >
                  {statusLabel}
                </Text>
              </View>
            </View>

            <Text
              numberOfLines={1}
              style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16 }}
            >
              {booking.addressShort}
            </Text>
          </View>

          <View
            style={{
              alignItems: 'flex-end',
              flexDirection: 'row',
              justifyContent: 'space-between',
              marginTop: 8,
            }}
          >
            <View className="flex-row items-center gap-1">
              <Feather name={timeIcon} size={11} color={theme.textSecondary} />
              <Text
                className="font-medium"
                style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16 }}
              >
                {timeLabel}
              </Text>
            </View>

            <Text
              className="font-bold"
              style={{ color: theme.accent, fontSize: 14, lineHeight: 20 }}
            >
              ${booking.price.toFixed(2)}
            </Text>
          </View>
        </View>
      </View>
    </Pressable>
  );
}
