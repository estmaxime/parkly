import { MaterialCommunityIcons } from '@expo/vector-icons';
import { ActivityIndicator, Pressable, Text, View } from 'react-native';

import { ParklyTheme } from '@/constants/theme';

export function EmptyUsersState() {
  return (
    <View
      testID="admin-users-empty"
      className="min-h-[520px] items-center justify-center px-8 pb-20"
    >
      <View className="mb-6 size-24 items-center justify-center rounded-full bg-parkly-input-bg">
        <MaterialCommunityIcons name="account-off-outline" size={42} color="#9AA79F" />
      </View>
      <Text className="text-center text-[20px] font-bold leading-7 text-parkly-text-primary">
        No users found
      </Text>
      <Text className="max-w-[310px] text-center text-[16px] leading-6 text-parkly-text-secondary">
        When users register, they will appear here.
      </Text>
    </View>
  );
}

export function LoadingUsersState() {
  return (
    <View className="min-h-[420px] items-center justify-center">
      <ActivityIndicator testID="admin-users-loading" color={ParklyTheme.accent} />
    </View>
  );
}

export function ErrorUsersState({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <View className="min-h-[420px] items-center justify-center px-8">
      <Text
        testID="admin-users-error"
        className="text-center text-[14px] text-parkly-text-secondary"
      >
        {message}
      </Text>
      <Pressable
        accessibilityRole="button"
        className="mt-4 rounded-full bg-parkly-accent px-5 py-2"
        onPress={onRetry}
      >
        <Text className="text-[14px] font-bold text-parkly-accent-text">Retry</Text>
      </Pressable>
    </View>
  );
}
