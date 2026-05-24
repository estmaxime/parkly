import { Feather } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { Pressable, Text, View } from 'react-native';

import {
  OWNER_PENDING_BADGE_BG,
  OWNER_PENDING_BADGE_BORDER,
  OWNER_PENDING_BADGE_TEXT,
  OWNER_REJECT_BG,
  OWNER_REJECT_TEXT,
} from '@/constants/bookings';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { OwnerBooking } from '@/services/bookings/types';
import { formatOwnerBookingDateTime } from '@/utils/bookings';

type Props = {
  booking: OwnerBooking;
  confirmTestID?: string;
  messageTestID?: string;
  onConfirm: (id: string) => void;
  onMessageDriver: (booking: OwnerBooking) => void;
  onReject: (id: string) => void;
  rejectTestID?: string;
  testID?: string;
};

const FALLBACK_THUMBNAILS = [
  require('@/assets/images/parking-spot.png'),
  require('@/assets/images/driveway.png'),
  require('@/assets/images/garage-spot.png'),
];

function selectFallbackThumbnail(id: string) {
  const hash = [...id].reduce((total, char) => total + char.charCodeAt(0), 0);
  return FALLBACK_THUMBNAILS[hash % FALLBACK_THUMBNAILS.length];
}

export function BookingsOwnerItem({
  booking,
  confirmTestID,
  messageTestID,
  onConfirm,
  onMessageDriver,
  onReject,
  rejectTestID,
  testID,
}: Props) {
  const { theme } = useParklyTheme();

  const isPending = booking.status === 'pending';
  const isConfirmed = booking.status === 'confirmed';
  const isRejected = booking.status === 'rejected';
  const isPast = booking.status === 'completed' || booking.status === 'canceled' || isRejected;

  const formattedTime = formatOwnerBookingDateTime(booking.startTime, booking.endTime);
  const thumbnailSource = booking.thumbnailUrl
    ? { uri: booking.thumbnailUrl }
    : selectFallbackThumbnail(booking.parkingId);

  return (
    <View
      testID={testID}
      style={{
        backgroundColor: theme.surface,
        borderColor: theme.surfaceBorder,
        borderRadius: 16,
        borderWidth: 1,
        elevation: 2,
        overflow: 'hidden',
        shadowColor: '#000000',
        shadowOffset: { width: 0, height: 1 },
        shadowOpacity: 0.05,
        shadowRadius: 2,
      }}
    >
      <View style={{ flexDirection: 'row', gap: 16, padding: 16 }}>
        <Image
          key={booking.thumbnailUrl ?? 'booking-placeholder'}
          source={thumbnailSource}
          contentFit="cover"
          cachePolicy="none"
          style={{
            backgroundColor: theme.inputBackground,
            borderRadius: 12,
            height: 96,
            width: 96,
          }}
        />

        <View style={{ flex: 1, justifyContent: 'space-between', minWidth: 0, paddingVertical: 2 }}>
          <View style={{ gap: 6 }}>
            <Text
              numberOfLines={1}
              style={{
                color: theme.textPrimary,
                fontSize: 18,
                fontWeight: '700',
                lineHeight: 28,
              }}
            >
              {booking.parkingTitle}
            </Text>

            {isPending && (
              <View
                style={{
                  alignSelf: 'flex-start',
                  backgroundColor: OWNER_PENDING_BADGE_BG,
                  borderColor: OWNER_PENDING_BADGE_BORDER,
                  borderRadius: 6,
                  borderWidth: 1,
                  paddingHorizontal: 11,
                  paddingVertical: 5,
                }}
              >
                <Text
                  style={{
                    color: OWNER_PENDING_BADGE_TEXT,
                    fontSize: 11,
                    fontWeight: '700',
                    letterSpacing: 0.275,
                    lineHeight: 17,
                    textTransform: 'uppercase',
                  }}
                >
                  Pending
                </Text>
              </View>
            )}

            {isConfirmed && (
              <View
                style={{
                  alignSelf: 'flex-start',
                  backgroundColor: theme.accentSoft,
                  borderColor: theme.accent,
                  borderRadius: 6,
                  borderWidth: 1,
                  paddingHorizontal: 11,
                  paddingVertical: 5,
                }}
              >
                <Text
                  style={{
                    color: theme.accent,
                    fontSize: 11,
                    fontWeight: '700',
                    letterSpacing: 0.275,
                    lineHeight: 17,
                    textTransform: 'uppercase',
                  }}
                >
                  Confirmed
                </Text>
              </View>
            )}

            {isPast && (
              <View
                style={{
                  alignSelf: 'flex-start',
                  backgroundColor: theme.inputBackground,
                  borderRadius: 6,
                  paddingHorizontal: 11,
                  paddingVertical: 5,
                }}
              >
                <Text
                  style={{
                    color: isRejected ? OWNER_REJECT_TEXT : theme.textSecondary,
                    fontSize: 11,
                    fontWeight: '700',
                    letterSpacing: 0.275,
                    lineHeight: 17,
                    textTransform: 'uppercase',
                  }}
                >
                  {isRejected
                    ? 'Rejected'
                    : booking.status === 'canceled'
                      ? 'Canceled'
                      : 'Completed'}
                </Text>
              </View>
            )}

            <View style={{ alignItems: 'center', flexDirection: 'row', gap: 8, marginTop: 2 }}>
              <Feather name="user" size={12} color={theme.textSecondary} />
              <Text
                numberOfLines={1}
                style={{ color: theme.textPrimary, fontSize: 14, lineHeight: 20 }}
              >
                {booking.renterName}
              </Text>
            </View>

            <View style={{ alignItems: 'center', flexDirection: 'row', gap: 8 }}>
              <Feather name="clock" size={13} color={theme.textSecondary} />
              <Text
                numberOfLines={1}
                style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16 }}
              >
                {formattedTime}
              </Text>
            </View>
          </View>

          <Text
            style={{
              color: theme.accent,
              fontSize: 18,
              fontWeight: '700',
              lineHeight: 28,
              paddingTop: 8,
              textAlign: 'right',
            }}
          >
            ${booking.price.toFixed(2)}
          </Text>
        </View>
      </View>

      {isPending && (
        <View
          style={{
            borderTopColor: theme.surfaceBorder,
            borderTopWidth: 1,
            flexDirection: 'row',
            height: 60,
            overflow: 'hidden',
            width: '100%',
          }}
        >
          <View style={{ flex: 1, minWidth: 0 }}>
            <Pressable
              testID={rejectTestID}
              accessibilityRole="button"
              accessibilityLabel="Reject booking"
              onPress={() => onReject(booking.id)}
              style={({ pressed }) => ({
                height: '100%',
                opacity: pressed ? 0.72 : 1,
                width: '100%',
              })}
            >
              <View
                style={{
                  alignItems: 'center',
                  backgroundColor: theme.dangerBackground || OWNER_REJECT_BG,
                  flexDirection: 'row',
                  height: '100%',
                  justifyContent: 'center',
                  paddingHorizontal: 8,
                  width: '100%',
                }}
              >
                <Feather name="x" size={18} color={theme.dangerText || OWNER_REJECT_TEXT} />
                <Text
                  numberOfLines={1}
                  style={{
                    color: theme.dangerText || OWNER_REJECT_TEXT,
                    flexShrink: 1,
                    fontSize: 16,
                    fontWeight: '800',
                    lineHeight: 22,
                    marginLeft: 8,
                  }}
                >
                  Reject
                </Text>
              </View>
            </Pressable>
          </View>

          <View style={{ backgroundColor: theme.surfaceBorder, width: 1 }} />

          <View style={{ flex: 1, minWidth: 0 }}>
            <Pressable
              testID={confirmTestID}
              accessibilityRole="button"
              accessibilityLabel="Confirm booking"
              onPress={() => onConfirm(booking.id)}
              style={({ pressed }) => ({
                height: '100%',
                opacity: pressed ? 0.72 : 1,
                width: '100%',
              })}
            >
              <View
                style={{
                  alignItems: 'center',
                  backgroundColor: theme.inputBackground,
                  flexDirection: 'row',
                  height: '100%',
                  justifyContent: 'center',
                  paddingHorizontal: 8,
                  width: '100%',
                }}
              >
                <Feather name="check" size={18} color={theme.accent} />
                <Text
                  numberOfLines={1}
                  style={{
                    color: theme.accent,
                    flexShrink: 1,
                    fontSize: 16,
                    fontWeight: '800',
                    lineHeight: 22,
                    marginLeft: 8,
                  }}
                >
                  Confirm
                </Text>
              </View>
            </Pressable>
          </View>
        </View>
      )}

      {isConfirmed && (
        <View
          style={{
            borderTopColor: theme.surfaceBorder,
            borderTopWidth: 1,
            height: 64,
            width: '100%',
          }}
        >
          <Pressable
            testID={messageTestID}
            accessibilityRole="button"
            accessibilityLabel="Message driver"
            onPress={() => onMessageDriver(booking)}
            style={({ pressed }) => ({
              height: '100%',
              opacity: pressed ? 0.72 : 1,
              width: '100%',
            })}
          >
            <View
              style={{
                alignItems: 'center',
                backgroundColor: theme.inputBackground,
                flexDirection: 'row',
                height: '100%',
                justifyContent: 'center',
                paddingHorizontal: 8,
                width: '100%',
              }}
            >
              <Feather name="message-square" size={18} color={theme.textPrimary} />
              <Text
                style={{
                  color: theme.textPrimary,
                  fontSize: 15,
                  fontWeight: '800',
                  lineHeight: 22,
                  marginLeft: 8,
                }}
              >
                Message Driver
              </Text>
            </View>
          </Pressable>
        </View>
      )}
    </View>
  );
}
