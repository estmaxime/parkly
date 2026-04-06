import { StatusBar } from 'expo-status-bar';
import { Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

export default function InboxScreen() {
  return (
    <SafeAreaView testID="inbox-screen" className="flex-1 bg-parkly-bg" edges={['top']}>
      <StatusBar style="light" />
      <View className="flex-1 items-center justify-center px-6">
        <Text className="text-[32px] font-semibold text-parkly-text-primary">Inbox</Text>
        <Text testID="inbox-placeholder" className="mt-3 text-center text-parkly-text-secondary">
          Trip updates and host messages will appear here.
        </Text>
      </View>
    </SafeAreaView>
  );
}
