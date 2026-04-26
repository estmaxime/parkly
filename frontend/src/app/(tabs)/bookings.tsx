import { StatusBar } from 'expo-status-bar';
import { Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

export default function BookingsScreen() {
  const { theme } = useParklyTheme();

  return (
    <SafeAreaView
      testID="bookings-screen"
      className="flex-1"
      style={{ backgroundColor: theme.background }}
      edges={['top']}
    >
      <StatusBar style={theme.statusBarStyle} />
      <View className="flex-1 items-center justify-center px-6">
        <Text className="text-[32px] font-semibold" style={{ color: theme.textPrimary }}>
          Bookings
        </Text>
        <Text
          testID="bookings-placeholder"
          className="mt-3 text-center"
          style={{ color: theme.textSecondary }}
        >
          Your upcoming and past bookings will appear here.
        </Text>
      </View>
    </SafeAreaView>
  );
}
