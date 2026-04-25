import { Feather } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { Pressable, Text, View } from 'react-native';

import type { ExploreParkingItem } from '@/services/parking';
import { formatPrice } from '@/utils/explore';

type ExploreSelectedParkingCardProps = {
  onPress?: () => void;
  spot: ExploreParkingItem;
  width: number;
  testID?: string;
};

export function ExploreSelectedParkingCard({
  onPress,
  spot,
  width,
  testID,
}: ExploreSelectedParkingCardProps) {
  return (
    <Pressable
      testID={testID}
      disabled={!onPress}
      onPress={onPress}
      className="absolute left-1/2 flex-row rounded-[14px] border border-white/10 bg-[#20362B]/95 p-[13px]"
      style={{
        top: '42%',
        marginLeft: -(width / 2),
        width,
        shadowColor: '#000000',
        shadowOffset: { width: 0, height: 12 },
        shadowOpacity: 0.26,
        shadowRadius: 24,
        elevation: 8,
      }}
    >
      <Image
        source={require('@/assets/images/explore-preview-card.png')}
        contentFit="cover"
        style={{ width: 64, height: 64, borderRadius: 8 }}
      />
      <View className="ml-3 flex-1 justify-center">
        <Text className="text-[14px] font-bold text-white">{spot.title}</Text>
        <Text className="mt-0.5 text-[12px] text-parkly-text-secondary">{spot.addressShort}</Text>
        <View className="mt-2 flex-row items-center">
          <Feather name="star" size={12} color="#FDBA06" />
          <Text className="ml-1.5 text-[12px] font-semibold text-white">
            {spot.ratingAvg.toFixed(1)}
          </Text>
          <Text className="ml-1 text-[12px] text-parkly-text-secondary">({spot.ratingCount})</Text>
        </View>
        <Text className="mt-1 text-[13px] font-semibold text-parkly-text-primary">
          {formatPrice(spot.priceFrom)}
          <Text className="text-[11px] font-normal text-parkly-text-secondary">/hr</Text>
        </Text>
      </View>
    </Pressable>
  );
}
