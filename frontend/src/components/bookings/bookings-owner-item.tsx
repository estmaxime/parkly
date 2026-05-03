import { Feather } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { Pressable, Text, View } from 'react-native';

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
import type { OwnerBooking } from '@/services/bookings/types';
import { formatOwnerBookingDateTime } from '@/utils/bookings';

type Props = {
  booking: OwnerBooking;
  onConfirm: (id: string) => void;
  onReject: (id: string) => void;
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

export function BookingsOwnerItem({ booking, onConfirm, onReject }: Props) {
  const { theme } = useParklyTheme();

  const isPending = booking.status === 'pending';
  const isConfirmed = booking.status === 'confirmed';
  const isPast = booking.status === 'completed' || booking.status === 'canceled';

  const formattedTime = formatOwnerBookingDateTime(booking.startTime, booking.endTime);

  const thumbnailSource = booking.thumbnailUrl
    ? { uri: booking.thumbnailUrl }
    : selectFallbackThumbnail(booking.parkingId);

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
      {/* ── Card body ── */}
      <View style={{ flexDirection: 'row', gap: 16, padding: 16 }}>
        {/* Thumbnail */}
        <Image
          source={thumbnailSource}
          contentFit="cover"
          style={{
            backgroundColor: DARK_BUTTON_BACKGROUND,
            borderRadius: 12,
            height: 96,
            width: 96,
          }}
        />

        {/* Right column */}
        <View style={{ flex: 1, justifyContent: 'space-between', minWidth: 0, paddingVertical: 2 }}>
          {/* Top group: title + badge + renter + time */}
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
                  backgroundColor: DARK_BUTTON_BACKGROUND,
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
                    lineHeight: 17,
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

            {/* Date / time */}
            <View style={{ alignItems: 'center', flexDirection: 'row', gap: 8 }}>
              <Feather name="clock" size={13} color={theme.textSecondary} />
              <Text style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16 }}>
                {formattedTime}
              </Text>
            </View>
          </View>

          {/* Price — right-aligned, pushed to bottom */}
          <Text
            style={{
              color: PRIMARY_ACTION,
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

      {/* ── Footer: pending → Reject | Confirm ── */}
      {isPending && (
        <>
          {/* 1-px divider matching card bg */}
          <View style={{ backgroundColor: CARD_BACKGROUND, height: 1 }} />

          <View style={{ flexDirection: 'row' }}>
            {/* Reject */}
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
              <Feather name="x" size={12} color={OWNER_REJECT_TEXT} />
              <Text
                style={{
                  color: OWNER_REJECT_TEXT,
                  fontSize: 14,
                  fontWeight: '700',
                  lineHeight: 20,
                }}
              >
                Reject
              </Text>
            </Pressable>

            {/* Vertical divider */}
            <View style={{ backgroundColor: CARD_BACKGROUND, width: 1 }} />

            {/* Confirm */}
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
              <Text
                style={{ color: PRIMARY_ACTION, fontSize: 14, fontWeight: '700', lineHeight: 20 }}
              >
                Confirm
              </Text>
            </Pressable>
          </View>
        </>
      )}

      {/* ── Footer: confirmed → Message Driver ── */}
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
            <Feather name="message-square" size={17} color={theme.textPrimary} />
            <Text
              style={{ color: theme.textPrimary, fontSize: 14, fontWeight: '700', lineHeight: 20 }}
            >
              Message Driver
            </Text>
          </Pressable>
        </>
      )}

      {/* Past cards have no footer */}
    </View>
  );
}
