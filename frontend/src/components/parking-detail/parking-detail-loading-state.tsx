import { ActivityIndicator, Text, View } from 'react-native';

import { ParklyTheme } from '@/constants/theme';

export function ParkingDetailLoadingState() {
  return (
    <View
      testID="parking-detail-loading"
      className="flex-1 items-center justify-center px-6"
      style={{ backgroundColor: '#112118' }}
    >
      <ActivityIndicator size="large" color={ParklyTheme.accent} />
      <Text className="mt-4 text-center text-[15px] text-parkly-text-secondary">
        Loading parking details...
      </Text>
    </View>
  );
}
