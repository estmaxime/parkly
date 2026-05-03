import { Feather } from '@expo/vector-icons';
import { Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

export function BookingsEmptyState() {
  const { theme } = useParklyTheme();

  return (
    <View className="flex-1 items-center justify-center" style={{ paddingBottom: 96 }}>
      <View
        className="mb-6 items-center justify-center rounded-full"
        style={{
          backgroundColor: theme.surface,
          borderColor: theme.surfaceBorder,
          borderWidth: 1,
          height: 96,
          width: 96,
        }}
      >
        <Feather name="calendar" size={38} color={theme.textSecondary} />
      </View>
      <Text
        className="text-center font-bold"
        style={{ color: theme.textPrimary, fontSize: 20, lineHeight: 28 }}
      >
        No booking requests
      </Text>
      <Text
        className="mt-2 text-center"
        style={{
          color: theme.textSecondary,
          fontSize: 14,
          lineHeight: 22,
          maxWidth: 294,
        }}
      >
        New booking requests from drivers will appear here.
      </Text>
    </View>
  );
}
