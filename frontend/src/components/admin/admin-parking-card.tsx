import { Feather } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { Pressable, Text, View } from 'react-native';

import { ParklyTheme } from '@/constants/theme';
import type { AdminParkingListing } from '@/services/admin';

type AdminParkingCardProps = {
  onDeletePress: (parking: AdminParkingListing) => void;
  parking: AdminParkingListing;
  testID?: string;
};

function getImageSource(parking: AdminParkingListing) {
  if (parking.coverPhotoId?.startsWith('http://') || parking.coverPhotoId?.startsWith('https://')) {
    return { uri: parking.coverPhotoId };
  }

  return require('@/assets/images/explore-preview-card.png');
}

function formatHourlyPrice(value: number): string {
  if (!Number.isFinite(value)) {
    return '$0';
  }

  return Number.isInteger(value) ? `$${value}` : `$${value.toFixed(2)}`;
}

export function AdminParkingCard({ onDeletePress, parking, testID }: AdminParkingCardProps) {
  return (
    <View
      testID={testID}
      className="w-full flex-row rounded-[24px] border p-[17px]"
      style={{
        minHeight: 141,
        backgroundColor: '#112519',
        borderColor: '#112519',
        shadowColor: '#000000',
        shadowOffset: { width: 0, height: 14 },
        shadowOpacity: 0.14,
        shadowRadius: 24,
        elevation: 6,
      }}
    >
      <Image
        source={getImageSource(parking)}
        contentFit="cover"
        style={{ width: 96, height: 96, borderRadius: 16, backgroundColor: '#82AEB0' }}
      />

      <View className="ml-4 flex-1 justify-between py-1">
        <View>
          <Text
            className="text-[18px] font-bold text-parkly-text-primary"
            numberOfLines={2}
            style={{ lineHeight: 22.5 }}
          >
            {parking.title}
          </Text>

          <View className="mt-1 flex-row items-center">
            <Feather name="map-pin" size={13} color={ParklyTheme.textSecondary} />
            <Text
              className="ml-1 flex-1 text-[12px] text-parkly-text-secondary"
              numberOfLines={1}
              style={{ lineHeight: 16 }}
            >
              {parking.addressShort}
            </Text>
          </View>
        </View>

        <View className="flex-row items-center justify-between">
          <Text className="text-[20px] font-bold" style={{ color: ParklyTheme.accent }}>
            {formatHourlyPrice(parking.priceFrom)}
            <Text className="text-[12px] font-medium text-parkly-text-secondary">/hr</Text>
          </Text>

          <Pressable
            testID={`admin-parking-delete-${parking.id}`}
            accessibilityLabel={`Delete ${parking.title}`}
            accessibilityRole="button"
            className="size-10 items-center justify-center rounded-full"
            hitSlop={8}
            onPress={() => onDeletePress(parking)}
          >
            <Feather name="trash-2" size={16} color="#9EA8A0" />
          </Pressable>
        </View>
      </View>
    </View>
  );
}
