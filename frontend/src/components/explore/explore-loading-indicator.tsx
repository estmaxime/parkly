import { ActivityIndicator, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

type ExploreLoadingIndicatorProps = {
  label?: string;
  topOffset?: number;
};

export function ExploreLoadingIndicator({
  label = 'Loading parking data...',
  topOffset = 120,
}: ExploreLoadingIndicatorProps) {
  const { theme } = useParklyTheme();

  return (
    <View className="absolute left-0 right-0 items-center" style={{ top: topOffset }}>
      <View
        className="flex-row items-center rounded-full px-4 py-2"
        style={{ backgroundColor: theme.loadingPillBackground }}
      >
        <ActivityIndicator size="small" color={theme.accent} />
        <Text className="ml-2 text-[12px]" style={{ color: theme.textSecondary }}>
          {label}
        </Text>
      </View>
    </View>
  );
}
