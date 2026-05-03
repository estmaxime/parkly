import { Feather } from '@expo/vector-icons';
import { Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

type AuthFieldErrorProps = {
  message?: string;
};

export function AuthFieldError({ message }: AuthFieldErrorProps) {
  const { theme } = useParklyTheme();

  if (!message) {
    return null;
  }

  return (
    <View className="mt-2 flex-row items-start gap-1.5">
      <Feather name="alert-circle" size={13} color={theme.dangerText} />
      <Text className="flex-1 text-xs font-medium" style={{ color: theme.dangerText }}>
        {message}
      </Text>
    </View>
  );
}
