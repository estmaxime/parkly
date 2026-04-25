import { Feather } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { Pressable, Text, View } from 'react-native';

import { ParklyTheme } from '@/constants/theme';
import type { ExploreParkingItem } from '@/services/parking';
import { formatPrice } from '@/utils/explore';

type ExploreParkingListCardProps = {
  distanceMiles: number;
  onPress?: () => void;
  spot: ExploreParkingItem;
  testID?: string;
};

function formatDistanceMiles(distanceMiles: number): string {
  return `${distanceMiles.toFixed(1)} mi`;
}

export function ExploreParkingListCard({
  distanceMiles,
  onPress,
  spot,
  testID,
}: ExploreParkingListCardProps) {
  return (
    <Pressable
      testID={testID}
      disabled={!onPress}
      onPress={onPress}
      className="mb-3 flex-row rounded-2xl border p-3"
      style={{
        backgroundColor: ParklyTheme.surface,
        borderColor: ParklyTheme.surfaceBorder,
      }}
    >
      <Image
        source={require('@/assets/images/explore-preview-card.png')}
        contentFit="cover"
        style={{ width: 94, height: 94, borderRadius: 12 }}
      />

      <View className="ml-3 flex-1">
        <View className="flex-row items-start justify-between">
          <View className="mr-2 flex-1">
            <Text className="text-[16px] font-semibold text-parkly-text-primary">{spot.title}</Text>
            <Text className="mt-1 text-[12px] text-parkly-text-secondary">{spot.addressShort}</Text>
          </View>

          <View
            className="flex-row items-center rounded-full px-2 py-1"
            style={{ backgroundColor: `${ParklyTheme.floatingSurface}CC` }}
          >
            <Feather name="star" size={12} color="#FDBA06" />
            <Text className="ml-1 text-[12px] font-semibold text-parkly-text-primary">
              {spot.ratingAvg.toFixed(1)}
            </Text>
          </View>
        </View>

        <View className="mt-2 flex-row items-center justify-between">
          <Text className="text-[18px] font-bold text-parkly-text-primary">
            {formatPrice(spot.priceFrom)}
            <Text className="text-[13px] font-medium text-parkly-text-secondary">/hr</Text>
          </Text>

          <View
            className="rounded-full px-3 py-1.5"
            style={{ backgroundColor: `${ParklyTheme.accent}33` }}
          >
            <Text className="text-[12px] font-semibold" style={{ color: ParklyTheme.accent }}>
              {formatDistanceMiles(distanceMiles)}
            </Text>
          </View>
        </View>
      </View>
    </Pressable>
  );
}
