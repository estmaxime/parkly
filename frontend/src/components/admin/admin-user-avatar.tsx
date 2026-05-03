import { Feather } from '@expo/vector-icons';
import { Image, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { AdminUser } from '@/services/admin';

export function AdminUserAvatar({ size = 48, user }: { size?: number; user: AdminUser }) {
  const { theme } = useParklyTheme();

  if (user.avatarUrl) {
    return (
      <Image
        accessibilityIgnoresInvertColors
        className="rounded-full border"
        source={{ uri: user.avatarUrl }}
        style={{
          backgroundColor: theme.inputBackground,
          borderColor: theme.surfaceBorder,
          height: size,
          width: size,
        }}
      />
    );
  }

  return (
    <View
      className="items-center justify-center rounded-full border"
      style={{
        backgroundColor: theme.inputBackground,
        borderColor: theme.surfaceBorder,
        height: size,
        width: size,
      }}
    >
      <Feather name="user" size={Math.round(size * 0.38)} color={theme.textSecondary} />
    </View>
  );
}
