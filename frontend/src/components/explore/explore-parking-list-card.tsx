import { Feather } from '@expo/vector-icons';
import { Pressable, Text, View } from 'react-native';

import { ParkingCoverPhotoImage } from '@/components/parking/parking-cover-photo-image';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { ExploreParkingItem } from '@/services/parking';
import { formatPrice } from '@/utils/explore';

type ExploreParkingListCardProps = {
  distanceMiles: number;
  isTablet?: boolean;
  onPress?: () => void;
  spot: ExploreParkingItem;
  testID?: string;
  width?: number;
};

function formatDistanceMiles(distanceMiles: number): string {
  return `${distanceMiles.toFixed(1)} mi`;
}

export function ExploreParkingListCard({
  distanceMiles,
  isTablet = false,
  onPress,
  spot,
  testID,
  width,
}: ExploreParkingListCardProps) {
  const { theme } = useParklyTheme();

  return (
    <Pressable
      testID={testID}
      className="mb-4 flex-row rounded-2xl border"
      disabled={!onPress}
      onPress={onPress}
      style={({ pressed }) => ({
        backgroundColor: theme.surface,
        borderColor: theme.surfaceBorder,
        opacity: pressed ? 0.84 : 1,
        padding: isTablet ? 16 : 12,
        width,
      })}
    >
      <ParkingCoverPhotoImage
        photoId={spot.coverPhotoId}
        style={{
          width: isTablet ? 104 : 94,
          height: isTablet ? 104 : 94,
          borderRadius: 12,
        }}
      />

      <View className="ml-3 flex-1">
        <View className="flex-row items-start justify-between">
          <View className="mr-2 flex-1">
            <Text
              className="font-semibold"
              style={{
                color: theme.textPrimary,
                fontSize: isTablet ? 17 : 16,
                lineHeight: isTablet ? 23 : 21,
              }}
            >
              {spot.title}
            </Text>
            <Text
              className="mt-1"
              style={{
                color: theme.textSecondary,
                fontSize: isTablet ? 13 : 12,
                lineHeight: isTablet ? 18 : 16,
              }}
            >
              {spot.addressShort}
            </Text>
          </View>

          <View
            className="flex-row items-center rounded-full px-2 py-1"
            style={{ backgroundColor: theme.floatingSurface }}
          >
            <Feather name="star" size={12} color={theme.warningIcon} />
            <Text
              className="ml-1 font-semibold"
              style={{
                color: theme.textPrimary,
                fontSize: isTablet ? 13 : 12,
              }}
            >
              {spot.ratingAvg.toFixed(1)}
            </Text>
          </View>
        </View>

        <View className="mt-2 flex-row items-center justify-between">
          <Text
            className="font-bold"
            style={{
              color: theme.textPrimary,
              fontSize: isTablet ? 20 : 18,
              lineHeight: isTablet ? 24 : 22,
            }}
          >
            {formatPrice(spot.priceFrom)}
            <Text
              className="font-medium"
              style={{
                color: theme.textSecondary,
                fontSize: isTablet ? 14 : 13,
              }}
            >
              /hr
            </Text>
          </Text>

          <View className="rounded-full px-3 py-1.5" style={{ backgroundColor: theme.accentSoft }}>
            <Text
              className="font-semibold"
              style={{
                color: theme.accent,
                fontSize: isTablet ? 13 : 12,
              }}
            >
              {formatDistanceMiles(distanceMiles)}
            </Text>
          </View>
        </View>
      </View>
    </Pressable>
  );
}
