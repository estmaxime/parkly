import { ActivityIndicator, Text, View } from 'react-native';

import { ParklyTheme } from '@/constants/theme';

type ExploreLoadingIndicatorProps = {
  label?: string;
};

export function ExploreLoadingIndicator({
  label = 'Loading parking data...',
}: ExploreLoadingIndicatorProps) {
  return (
    <View className="absolute left-0 right-0 top-[120px] items-center">
      <View className="flex-row items-center rounded-full bg-[#031D0E]/95 px-4 py-2">
        <ActivityIndicator size="small" color={ParklyTheme.accent} />
        <Text className="ml-2 text-[12px] text-parkly-text-secondary">{label}</Text>
      </View>
    </View>
  );
}
