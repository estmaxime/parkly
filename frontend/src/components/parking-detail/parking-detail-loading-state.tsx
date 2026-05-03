import { ActivityIndicator, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

export function ParkingDetailLoadingState() {
  const { theme } = useParklyTheme();

  return (
    <View
      testID="parking-detail-loading"
      className="flex-1 items-center justify-center px-6"
      style={{ backgroundColor: theme.background }}
    >
      <ActivityIndicator size="large" color={theme.accent} />
      <Text className="mt-4 text-center text-[15px]" style={{ color: theme.textSecondary }}>
        Loading parking details...
      </Text>
    </View>
  );
}
