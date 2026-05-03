import { Feather } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { Pressable, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { OwnerBooking } from '@/services/bookings';
import { formatOwnerBookingDateTime } from '@/utils/bookings';

// ── Figma design tokens (node 542-2) ─────────────────────────────────────────
const CARD_BG = '#162816'; // --elements-bg-secondary
const CARD_BORDER = '#244733'; // --elements-stroke
const INPUT_BG = '#082614'; // --elements-bg-input / --elements-bg

const ACCENT = '#38FF14'; // --elements-primary

// Pending badge  (--warning-bg / --warning-edges / --pending-warn-button)
const PENDING_BG = 'rgba(255, 182, 30, 0.13)';
const PENDING_BORDER = 'rgba(255, 182, 30, 0.32)';
const PENDING_TEXT = '#FFB61E';

// Reject action  (--negative-button-bg / --negative-text-color)
const REJECT_BG = 'rgba(255, 69, 58, 0.10)';
const REJECT_TEXT = '#FF453A';

// ── Fallback thumbnails ───────────────────────────────────────────────────────
const FALLBACK_THUMBNAILS = [
  require('@/assets/images/parking-spot.png'),
  require('@/assets/images/driveway.png'),
  require('@/assets/images/garage-spot.png'),
];

function pickFallback(id: string) {
  const hash = [...id].reduce((sum, c) => sum + c.charCodeAt(0), 0);
  return FALLBACK_THUMBNAILS[hash % FALLBACK_THUMBNAILS.length];
}

// ── Component ─────────────────────────────────────────────────────────────────
type Props = {
  booking: OwnerBooking;
  onConfirm: (id: string) => void;
  onReject: (id: string) => void;
};

export function BookingsOwnerItem({ booking, onConfirm, onReject }: Props) {
  const { theme } = useParklyTheme();

  const isPending = booking.status === 'pending';
  const isConfirmed = booking.status === 'confirmed';
  const isPast = booking.status === 'completed' || booking.status === 'canceled';

  const thumbnail = booking.thumbnailUrl
    ? { uri: booking.thumbnailUrl }
    : pickFallback(booking.parkingId);

  const formattedTime = formatOwnerBookingDateTime(booking.startTime, booking.endTime);

  return (
    <View
      style={{
        backgroundColor: CARD_BG,
        borderColor: CARD_BORDER,
        borderRadius: 16,
        borderWidth: 1,
        elevation: 2,
        overflow: 'hidden',
        shadowColor: '#000',
        shadowOffset: { width: 0, height: 1 },
        shadowOpacity: 0.05,
        shadowRadius: 2,
      }}
    >
      {/* ── Body ─────────────────────────────────────────────── */}
      <View style={{ flexDirection: 'row', gap: 16, padding: 16 }}>
        {/* Thumbnail 96 × 96 rounded-12 */}
        <Image
          source={thumbnail}
          contentFit="cover"
          style={{ backgroundColor: INPUT_BG, borderRadius: 12, height: 96, width: 96 }}
        />

        {/* Right column — space-between top-info and price */}
        <View
          style={{
            alignSelf: 'stretch',
            flex: 1,
            justifyContent: 'space-between',
            minWidth: 0,
            paddingVertical: 2,
          }}
        >
          {/* Top: title → badge → renter → datetime */}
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
                  backgroundColor: PENDING_BG,
                  borderColor: PENDING_BORDER,
                  borderRadius: 6,
                  borderWidth: 1,
                  paddingHorizontal: 11,
                  paddingVertical: 5,
                }}
              >
                <Text
                  style={{
                    color: PENDING_TEXT,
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
                  backgroundColor: INPUT_BG,
                  borderColor: ACCENT,
                  borderRadius: 6,
                  borderWidth: 1,
                  paddingHorizontal: 11,
                  paddingVertical: 5,
                }}
              >
                <Text
                  style={{
                    color: ACCENT,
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
                  backgroundColor: INPUT_BG,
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

            {/* Renter name — user icon 12 px */}
            <View style={{ alignItems: 'center', flexDirection: 'row', gap: 8 }}>
              <Feather name="user" size={12} color={theme.textPrimary} />
              <Text
                numberOfLines={1}
                style={{ color: theme.textPrimary, fontSize: 14, lineHeight: 20 }}
              >
                {booking.renterName}
              </Text>
            </View>

            {/* Date / time — clock icon 13.333 px */}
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

          {/* Price — accent, right-aligned, pt-8 pushes it to bottom */}
          <Text
            style={{
              color: ACCENT,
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

      {/* ── Footer ───────────────────────────────────────────── */}

      {/* Pending → Reject | Confirm */}
      {isPending && (
        <>
          {/* Separator: 1 px in card-bg colour so it reads as gap against card border */}
          <View style={{ backgroundColor: CARD_BG, height: 1 }} />

          <View style={{ flexDirection: 'row' }}>
            {/* Reject — flex: 1 on Pressable itself so it reliably stretches */}
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Reject booking"
              style={{ flex: 1 }}
              onPress={() => onReject(booking.id)}
            >
              {({ pressed }) => (
                <View
                  style={{
                    alignItems: 'center',
                    backgroundColor: REJECT_BG,
                    flexDirection: 'row',
                    gap: 8,
                    justifyContent: 'center',
                    opacity: pressed ? 0.7 : 1,
                    paddingVertical: 14,
                  }}
                >
                  <Feather name="x" size={12} color={REJECT_TEXT} />
                  <Text
                    style={{ color: REJECT_TEXT, fontSize: 14, fontWeight: '700', lineHeight: 20 }}
                  >
                    Reject
                  </Text>
                </View>
              )}
            </Pressable>

            {/* Vertical divider */}
            <View style={{ backgroundColor: CARD_BG, width: 1 }} />

            {/* Confirm */}
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Confirm booking"
              style={{ flex: 1 }}
              onPress={() => onConfirm(booking.id)}
            >
              {({ pressed }) => (
                <View
                  style={{
                    alignItems: 'center',
                    backgroundColor: INPUT_BG,
                    flexDirection: 'row',
                    gap: 8,
                    justifyContent: 'center',
                    opacity: pressed ? 0.7 : 1,
                    paddingVertical: 14,
                  }}
                >
                  <Feather name="check" size={14} color={ACCENT} />
                  <Text style={{ color: ACCENT, fontSize: 14, fontWeight: '700', lineHeight: 20 }}>
                    Confirm
                  </Text>
                </View>
              )}
            </Pressable>
          </View>
        </>
      )}

      {/* Confirmed → Message Driver (full width) */}
      {isConfirmed && (
        <>
          <View style={{ backgroundColor: CARD_BG, height: 1 }} />
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Message driver"
            style={{ width: '100%' }}
          >
            {({ pressed }) => (
              <View
                style={{
                  alignItems: 'center',
                  backgroundColor: INPUT_BG,
                  flexDirection: 'row',
                  gap: 8,
                  justifyContent: 'center',
                  opacity: pressed ? 0.7 : 1,
                  paddingVertical: 14,
                }}
              >
                <Feather name="message-square" size={17} color={theme.textPrimary} />
                <Text
                  style={{
                    color: theme.textPrimary,
                    fontSize: 14,
                    fontWeight: '700',
                    lineHeight: 20,
                  }}
                >
                  Message Driver
                </Text>
              </View>
            )}
          </Pressable>
        </>
      )}

      {/* Past → no footer */}
    </View>
  );
}
