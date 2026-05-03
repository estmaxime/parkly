import { Feather } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { Pressable, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { PastBooking } from '@/services/bookings';

type Props = {
  booking: PastBooking;
  onBookAgainPress?: (booking: PastBooking) => void;
  onViewDetailsPress?: (booking: PastBooking) => void;
};

const PAST_CARD_BACKGROUND = '#162816';
const PAST_CARD_BORDER = '#244733';
const PAST_THUMBNAIL_BACKGROUND = '#082614';
const PAST_ACTION_BACKGROUND = '#082614';
const PAST_STATUS_BACKGROUND = '#20361c';
const PAST_REJECTED_TEXT = '#FF453A';
const PAST_ACTION_HEIGHT = 56;
const PAST_ACTION_RADIUS = 10;

const FALLBACK_THUMBNAILS = [
  require('@/assets/images/parking-spot.png'),
  require('@/assets/images/driveway.png'),
  require('@/assets/images/garage-spot.png'),
];

function selectFallbackThumbnail(id: string) {
  const hash = [...id].reduce((total, char) => total + char.charCodeAt(0), 0);
  return FALLBACK_THUMBNAILS[hash % FALLBACK_THUMBNAILS.length];
}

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
  const isRejected = booking.status === 'rejected';
  const statusText = isCompleted
    ? theme.accent
    : isRejected
      ? PAST_REJECTED_TEXT
      : theme.textSecondary;
  const statusLabel = isCompleted ? 'COMPLETED' : isRejected ? 'REJECTED' : 'CANCELED';
  const thumbnailSource = booking.thumbnailUrl
    ? { uri: booking.thumbnailUrl }
    : selectFallbackThumbnail(booking.parkingId);

  return (
    <View
      className="rounded-[16px]"
      style={{
        backgroundColor: PAST_CARD_BACKGROUND,
        borderColor: PAST_CARD_BORDER,
        borderWidth: 1,
        opacity: isCompleted ? 1 : 0.8,
        shadowColor: '#000000',
        shadowOffset: { width: 0, height: 1 },
        shadowOpacity: 0.05,
        shadowRadius: 1,
        elevation: 2,
      }}
    >
      <View className="flex-row items-start gap-3 p-3">
        <Image
          key={booking.thumbnailUrl ?? 'booking-placeholder'}
          source={thumbnailSource}
          contentFit="cover"
          cachePolicy="none"
          style={{
            backgroundColor: PAST_THUMBNAIL_BACKGROUND,
            borderRadius: 12,
            height: 80,
            opacity: isCompleted ? 1 : 0.7,
            width: 80,
          }}
        />

        <View className="min-w-0 flex-1 self-stretch justify-center">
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
              style={{ backgroundColor: PAST_STATUS_BACKGROUND, flexShrink: 0 }}
            >
              <Text
                className="font-bold"
                style={{ color: statusText, fontSize: 10, letterSpacing: 0.25, lineHeight: 15 }}
              >
                {statusLabel}
              </Text>
            </View>
          </View>

          <Text
            numberOfLines={1}
            style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16, marginBottom: 4 }}
          >
            {booking.addressFull}
          </Text>

          <View className="flex-row items-center gap-1">
            <Feather name="clock" size={13} color={theme.textPrimary} />
            <Text
              className="font-medium"
              style={{ color: theme.textPrimary, fontSize: 12, lineHeight: 16 }}
            >
              {formatPastTimeRange(booking.startTime, booking.endTime)}
            </Text>
          </View>
        </View>
      </View>

      <View
        className="flex-row gap-3 px-3 pb-3 pt-3"
        style={{ borderColor: PAST_CARD_BORDER, borderTopWidth: 1 }}
      >
        <View style={{ flex: 1, minWidth: 0 }}>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="View booking details"
            style={({ pressed }) => ({
              opacity: pressed ? 0.75 : 1,
              width: '100%',
            })}
            onPress={() => onViewDetailsPress?.(booking)}
          >
            <View
              style={{
                alignItems: 'center',
                backgroundColor: PAST_ACTION_BACKGROUND,
                borderRadius: PAST_ACTION_RADIUS,
                height: PAST_ACTION_HEIGHT,
                justifyContent: 'center',
                width: '100%',
              }}
            >
              <Text
                className="font-bold"
                style={{ color: theme.textSecondary, fontSize: 18, lineHeight: 26 }}
              >
                View Details
              </Text>
            </View>
          </Pressable>
        </View>

        {isCompleted && (
          <View style={{ flex: 1, minWidth: 0 }}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Book this parking again"
              style={({ pressed }) => ({
                opacity: pressed ? 0.75 : 1,
                width: '100%',
              })}
              onPress={() => onBookAgainPress?.(booking)}
            >
              <View
                style={{
                  alignItems: 'center',
                  backgroundColor: PAST_ACTION_BACKGROUND,
                  borderRadius: PAST_ACTION_RADIUS,
                  height: PAST_ACTION_HEIGHT,
                  justifyContent: 'center',
                  width: '100%',
                }}
              >
                <Text
                  className="font-bold"
                  style={{ color: theme.accent, fontSize: 18, lineHeight: 26 }}
                >
                  Book Again
                </Text>
              </View>
            </Pressable>
          </View>
        )}
      </View>
    </View>
  );
}
