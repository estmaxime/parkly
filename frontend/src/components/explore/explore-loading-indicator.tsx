import { ActivityIndicator, Text, View } from 'react-native';

import { ParklyTheme } from '@/constants/theme';

type ExploreLoadingIndicatorProps = {
  label?: string;
  topOffset?: number;
};

export function ExploreLoadingIndicator({
  label = 'Loading parking data...',
  topOffset = 120,
}: ExploreLoadingIndicatorProps) {
  return (
    <View className="absolute left-0 right-0 items-center" style={{ top: topOffset }}>
      <View
        className="flex-row items-center rounded-full px-4 py-2"
        style={{ backgroundColor: ParklyTheme.loadingPillBackground }}
      >
        <ActivityIndicator size="small" color={ParklyTheme.accent} />
        <Text className="ml-2 text-[12px]" style={{ color: ParklyTheme.textSecondary }}>
          {label}
        </Text>
      </View>
    </View>
  );
}
