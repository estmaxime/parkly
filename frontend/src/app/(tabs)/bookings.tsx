import { StatusBar } from 'expo-status-bar';
import { Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

export default function BookingsScreen() {
  return (
    <SafeAreaView testID="bookings-screen" className="flex-1 bg-parkly-bg" edges={['top']}>
      <StatusBar style="light" />
      <View className="flex-1 items-center justify-center px-6">
        <Text className="text-[32px] font-semibold text-parkly-text-primary">Bookings</Text>
        <Text testID="bookings-placeholder" className="mt-3 text-center text-parkly-text-secondary">
          Your upcoming and past bookings will appear here.
        </Text>
      </View>
    </SafeAreaView>
  );
}
