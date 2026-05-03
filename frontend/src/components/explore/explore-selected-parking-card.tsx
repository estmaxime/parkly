import { Feather } from '@expo/vector-icons';
import type { StyleProp, ViewStyle } from 'react-native';
import { Pressable, Text, View } from 'react-native';

import { ParkingCoverPhotoImage } from '@/components/parking/parking-cover-photo-image';
import { useParkingSpotDetail } from '@/hooks/use-parking-spot-detail';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { ExploreParkingItem, ParkingSpotDetail } from '@/services/parking';
import { formatPrice } from '@/utils/explore';

type ExploreSelectedParkingCardProps = {
  containerStyle?: StyleProp<ViewStyle>;
  isTablet?: boolean;
  onPress?: () => void;
  spot: ExploreParkingItem;
  width: number;
  testID?: string;
};

function getDetailCoverPhotoId(detail: ParkingSpotDetail | null): string | null {
  if (!detail) {
    return null;
  }

  return detail.photoUrls[0] ?? detail.coverPhotoId ?? null;
}

export function ExploreSelectedParkingCard({
  containerStyle,
  isTablet = false,
  onPress,
  spot,
  width,
  testID,
}: ExploreSelectedParkingCardProps) {
  const { theme } = useParklyTheme();
  const { detail } = useParkingSpotDetail(spot.coverPhotoId ? null : spot.id);
  const coverPhotoId = spot.coverPhotoId ?? getDetailCoverPhotoId(detail);

  return (
    <View
      pointerEvents="box-none"
      style={[
        {
          position: 'absolute',
          width,
        },
        containerStyle,
      ]}
    >
      <Pressable
        testID={testID}
        accessibilityRole="button"
        disabled={!onPress}
        onPress={onPress}
        style={({ pressed }) => ({
          opacity: pressed ? 0.88 : 1,
          width: '100%',
        })}
      >
        <View
          style={{
            backgroundColor: theme.previewCardBackground,
            borderColor: theme.previewCardBorder,
            borderRadius: 14,
            borderWidth: 1,
            elevation: 8,
            flexDirection: 'row',
            padding: isTablet ? 16 : 13,
            shadowColor: '#000000',
            shadowOffset: { width: 0, height: 12 },
            shadowOpacity: 0.26,
            shadowRadius: 24,
            width: '100%',
          }}
        >
          <ParkingCoverPhotoImage
            photoId={coverPhotoId}
            contentFit="cover"
            style={{
              borderRadius: isTablet ? 10 : 8,
              height: isTablet ? 82 : 64,
              width: isTablet ? 82 : 64,
            }}
          />

          <View style={{ flex: 1, justifyContent: 'center', marginLeft: 12, minWidth: 0 }}>
            <Text
              numberOfLines={2}
              style={{
                color: theme.textPrimary,
                fontSize: isTablet ? 16 : 14,
                fontWeight: '800',
                lineHeight: isTablet ? 22 : 20,
              }}
            >
              {spot.title}
            </Text>

            <Text
              numberOfLines={2}
              style={{
                color: theme.textSecondary,
                fontSize: isTablet ? 13 : 12,
                lineHeight: isTablet ? 18 : 16,
                marginTop: 2,
              }}
            >
              {spot.addressShort}
            </Text>

            <View style={{ alignItems: 'center', flexDirection: 'row', marginTop: 8 }}>
              <Feather name="star" size={isTablet ? 13 : 12} color={theme.warningIcon} />
              <Text
                style={{
                  color: theme.textPrimary,
                  fontSize: isTablet ? 13 : 12,
                  fontWeight: '700',
                  marginLeft: 6,
                }}
              >
                {spot.ratingAvg.toFixed(1)}
              </Text>
              <Text
                style={{
                  color: theme.textSecondary,
                  fontSize: isTablet ? 13 : 12,
                  marginLeft: 4,
                }}
              >
                ({spot.ratingCount})
              </Text>
            </View>

            <Text
              style={{
                color: theme.textPrimary,
                fontSize: isTablet ? 15 : 13,
                fontWeight: '700',
                lineHeight: isTablet ? 20 : 18,
                marginTop: 4,
              }}
            >
              {formatPrice(spot.priceFrom)}
              <Text
                style={{
                  color: theme.textSecondary,
                  fontSize: isTablet ? 12 : 11,
                  fontWeight: '400',
                }}
              >
                /hr
              </Text>
            </Text>
          </View>
        </View>
      </Pressable>
    </View>
  );
}
