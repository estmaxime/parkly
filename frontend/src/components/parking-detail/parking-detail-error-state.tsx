import { Pressable, Text, View } from 'react-native';

import { ParklyTheme } from '@/constants/theme';

export function ParkingDetailErrorState({
  message,
  onRetry,
}: {
  message: string;
  onRetry: () => void;
}) {
  return (
    <View
      testID="parking-detail-error"
      className="flex-1 items-center justify-center px-6"
      style={{ backgroundColor: '#112118' }}
    >
      <Text className="text-center text-[24px] font-bold text-white">Unable to load this spot</Text>
      <Text className="mt-3 text-center text-[15px] leading-6 text-parkly-text-secondary">
        {message}
      </Text>
      <Pressable
        testID="parking-detail-retry-button"
        className="mt-6 rounded-xl px-5 py-3"
        style={{ backgroundColor: ParklyTheme.accent }}
        onPress={onRetry}
      >
        <Text className="text-[15px] font-bold text-parkly-accent-text">Try again</Text>
      </Pressable>
    </View>
  );
}
