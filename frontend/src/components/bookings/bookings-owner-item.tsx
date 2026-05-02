import { Feather } from '@expo/vector-icons';
import { Image, Pressable, Text, View } from 'react-native';

import {
  CARD_BACKGROUND,
  CARD_BORDER,
  DARK_BUTTON_BACKGROUND,
  OWNER_PENDING_BADGE_BG,
  OWNER_PENDING_BADGE_BORDER,
  OWNER_PENDING_BADGE_TEXT,
  OWNER_REJECT_BG,
  OWNER_REJECT_TEXT,
  PRIMARY_ACTION,
} from '@/constants/bookings';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { OwnerBooking } from '@/services/bookings';
import { formatOwnerBookingDateTime } from '@/utils/bookings';

type Props = {
  booking: OwnerBooking;
  onConfirm: (id: string) => void;
  onReject: (id: string) => void;
};

export function BookingsOwnerItem({ booking, onConfirm, onReject }: Props) {
  const { theme } = useParklyTheme();
  const formattedTime = formatOwnerBookingDateTime(booking.startTime, booking.endTime);
  const isPending = booking.status === 'pending';
  const isConfirmed = booking.status === 'confirmed';
  const isPast = booking.status === 'completed' || booking.status === 'canceled';

  return (
    <View
      style={{
        backgroundColor: CARD_BACKGROUND,
        borderColor: CARD_BORDER,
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
      {/* Card body */}
      <View style={{ flexDirection: 'row', gap: 16, padding: 16 }}>
        {/* Thumbnail */}
        <View
          style={{
            backgroundColor: theme.inputBackground,
            borderRadius: 12,
            height: 96,
            overflow: 'hidden',
            width: 96,
          }}
        >
          {booking.thumbnailUrl ? (
            <Image
              source={{ uri: booking.thumbnailUrl }}
              style={{ height: '100%', width: '100%' }}
              resizeMode="cover"
            />
          ) : (
            <View style={{ alignItems: 'center', flex: 1, justifyContent: 'center' }}>
              <Feather name="map-pin" size={28} color={theme.textSecondary} />
            </View>
          )}
        </View>

        {/* Right column */}
        <View style={{ flex: 1, justifyContent: 'space-between', paddingVertical: 2 }}>
          <View style={{ gap: 6 }}>
            {/* Title */}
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

            {/* Status badge */}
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
                    lineHeight: 16,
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
                  backgroundColor: DARK_BUTTON_BACKGROUND,
                  borderColor: PRIMARY_ACTION,
                  borderRadius: 6,
                  borderWidth: 1,
                  paddingHorizontal: 11,
                  paddingVertical: 5,
                }}
              >
                <Text
                  style={{
                    color: PRIMARY_ACTION,
                    fontSize: 11,
                    fontWeight: '700',
                    letterSpacing: 0.275,
                    lineHeight: 16,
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
                    color: theme.textSecondary,
                    fontSize: 11,
                    fontWeight: '700',
                    letterSpacing: 0.275,
                    lineHeight: 16,
                    textTransform: 'uppercase',
                  }}
                >
                  {booking.status === 'canceled' ? 'Canceled' : 'Completed'}
                </Text>
              </View>
            )}

            {/* Renter name */}
            <View style={{ alignItems: 'center', flexDirection: 'row', gap: 8, marginTop: 2 }}>
              <Feather name="user" size={12} color={theme.textPrimary} />
              <Text style={{ color: theme.textPrimary, fontSize: 14, lineHeight: 20 }}>
                {booking.renterName}
              </Text>
            </View>

            {/* Date/time */}
            <View style={{ alignItems: 'center', flexDirection: 'row', gap: 8 }}>
              <Feather name="clock" size={12} color={theme.textSecondary} />
              <Text style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16 }}>
                {formattedTime}
              </Text>
            </View>
          </View>

          {/* Price */}
          <Text
            style={{
              color: PRIMARY_ACTION,
              fontSize: 18,
              fontWeight: '700',
              lineHeight: 28,
              marginTop: 8,
              textAlign: 'right',
            }}
          >
            ${booking.price.toFixed(2)}
          </Text>
        </View>
      </View>

      {/* Action row — pending: Reject + Confirm */}
      {isPending && (
        <>
          <View style={{ backgroundColor: CARD_BACKGROUND, height: 1 }} />
          <View style={{ flexDirection: 'row' }}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Reject booking"
              style={({ pressed }) => ({
                alignItems: 'center',
                backgroundColor: OWNER_REJECT_BG,
                flex: 1,
                flexDirection: 'row',
                gap: 8,
                justifyContent: 'center',
                opacity: pressed ? 0.7 : 1,
                paddingVertical: 14,
              })}
              onPress={() => onReject(booking.id)}
            >
              <Feather name="x" size={14} color={OWNER_REJECT_TEXT} />
              <Text style={{ color: OWNER_REJECT_TEXT, fontSize: 14, fontWeight: '700' }}>
                Reject
              </Text>
            </Pressable>

            <View style={{ backgroundColor: CARD_BACKGROUND, width: 1 }} />

            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Confirm booking"
              style={({ pressed }) => ({
                alignItems: 'center',
                backgroundColor: DARK_BUTTON_BACKGROUND,
                flex: 1,
                flexDirection: 'row',
                gap: 8,
                justifyContent: 'center',
                opacity: pressed ? 0.7 : 1,
                paddingVertical: 14,
              })}
              onPress={() => onConfirm(booking.id)}
            >
              <Feather name="check" size={14} color={PRIMARY_ACTION} />
              <Text style={{ color: PRIMARY_ACTION, fontSize: 14, fontWeight: '700' }}>
                Confirm
              </Text>
            </Pressable>
          </View>
        </>
      )}

      {/* Action row — confirmed upcoming: Message Driver */}
      {isConfirmed && (
        <>
          <View style={{ backgroundColor: CARD_BACKGROUND, height: 1 }} />
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Message driver"
            style={({ pressed }) => ({
              alignItems: 'center',
              backgroundColor: DARK_BUTTON_BACKGROUND,
              flexDirection: 'row',
              gap: 8,
              justifyContent: 'center',
              opacity: pressed ? 0.7 : 1,
              paddingVertical: 14,
            })}
          >
            <Feather name="message-square" size={16} color={theme.textPrimary} />
            <Text style={{ color: theme.textPrimary, fontSize: 14, fontWeight: '700' }}>
              Message Driver
            </Text>
          </Pressable>
        </>
      )}
    </View>
  );
}
