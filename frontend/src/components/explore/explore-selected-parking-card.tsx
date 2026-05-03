import { Feather } from '@expo/vector-icons';
import type { StyleProp, ViewStyle } from 'react-native';
import { Pressable, Text, View } from 'react-native';

import { ParkingCoverPhotoImage } from '@/components/parking/parking-cover-photo-image';
import { ParklyTheme } from '@/constants/theme';
import { useParkingSpotDetail } from '@/hooks/use-parking-spot-detail';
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
  const { detail } = useParkingSpotDetail(spot.coverPhotoId ? null : spot.id);
  const coverPhotoId = spot.coverPhotoId ?? getDetailCoverPhotoId(detail);

  return (
    <Pressable
      testID={testID}
      disabled={!onPress}
      onPress={onPress}
      className="absolute flex-row rounded-[14px] border"
      style={[
        {
          backgroundColor: ParklyTheme.previewCardBackground,
          borderColor: ParklyTheme.previewCardBorder,
          width,
          padding: isTablet ? 16 : 13,
          shadowColor: '#000000',
          shadowOffset: { width: 0, height: 12 },
          shadowOpacity: 0.26,
          shadowRadius: 24,
          elevation: 8,
        },
        containerStyle,
      ]}
    >
      <ParkingCoverPhotoImage
        photoId={coverPhotoId}
        contentFit="cover"
        style={{
          width: isTablet ? 82 : 64,
          height: isTablet ? 82 : 64,
          borderRadius: isTablet ? 10 : 8,
        }}
      />
      <View className="ml-3 flex-1 justify-center">
        <Text
          className="font-bold"
          style={{
            color: ParklyTheme.textPrimary,
            fontSize: isTablet ? 16 : 14,
            lineHeight: isTablet ? 22 : 20,
          }}
        >
          {spot.title}
        </Text>
        <Text
          className="mt-0.5"
          style={{
            color: ParklyTheme.textSecondary,
            fontSize: isTablet ? 13 : 12,
            lineHeight: isTablet ? 18 : 16,
          }}
        >
          {spot.addressShort}
        </Text>
        <View className="mt-2 flex-row items-center">
          <Feather name="star" size={isTablet ? 13 : 12} color="#FDBA06" />
          <Text
            className="ml-1.5 font-semibold"
            style={{
              color: ParklyTheme.textPrimary,
              fontSize: isTablet ? 13 : 12,
            }}
          >
            {spot.ratingAvg.toFixed(1)}
          </Text>
          <Text
            className="ml-1"
            style={{
              color: ParklyTheme.textSecondary,
              fontSize: isTablet ? 13 : 12,
            }}
          >
            ({spot.ratingCount})
          </Text>
        </View>
        <Text
          className="mt-1 font-semibold"
          style={{
            color: ParklyTheme.textPrimary,
            fontSize: isTablet ? 15 : 13,
            lineHeight: isTablet ? 20 : 18,
          }}
        >
          {formatPrice(spot.priceFrom)}
          <Text
            className="font-normal"
            style={{
              color: ParklyTheme.textSecondary,
              fontSize: isTablet ? 12 : 11,
            }}
          >
            /hr
          </Text>
        </Text>
      </View>
    </Pressable>
  );
}
