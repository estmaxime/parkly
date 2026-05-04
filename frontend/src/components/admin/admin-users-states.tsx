import { MaterialCommunityIcons } from '@expo/vector-icons';
import { ActivityIndicator, Text, View } from 'react-native';

import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { useParklyTheme } from '@/hooks/use-parkly-theme';

export function EmptyUsersState() {
  const { theme } = useParklyTheme();

  return (
    <View
      testID="admin-users-empty"
      className="min-h-[520px] items-center justify-center px-8 pb-20"
    >
      <View
        className="mb-6 size-24 items-center justify-center rounded-full border"
        style={{
          backgroundColor: theme.inputBackground,
          borderColor: theme.surfaceBorder,
        }}
      >
        <MaterialCommunityIcons name="account-off-outline" size={42} color={theme.textSecondary} />
      </View>
      <Text
        className="text-center font-bold"
        style={{ color: theme.textPrimary, fontSize: 20, lineHeight: 28 }}
      >
        No users found
      </Text>
      <Text
        className="max-w-[310px] text-center"
        style={{ color: theme.textSecondary, fontSize: 16, lineHeight: 24 }}
      >
        When users register, they will appear here.
      </Text>
    </View>
  );
}

export function LoadingUsersState() {
  const { theme } = useParklyTheme();

  return (
    <View className="min-h-[420px] items-center justify-center">
      <ActivityIndicator testID="admin-users-loading" color={theme.accent} />
    </View>
  );
}

export function ErrorUsersState({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <View className="min-h-[420px] items-center justify-center px-8">
      <View className="w-full max-w-[360px]">
        <InlineErrorBanner
          testID="admin-users-error"
          title="Users unavailable"
          message={message}
          actionLabel="Retry"
          onAction={onRetry}
        />
      </View>
    </View>
  );
}
