import { Feather } from '@expo/vector-icons';
import { Image, View } from 'react-native';

import type { AdminUser } from '@/services/admin';

export function AdminUserAvatar({ size = 48, user }: { size?: number; user: AdminUser }) {
  if (user.avatarUrl) {
    return (
      <Image
        accessibilityIgnoresInvertColors
        className="rounded-full border border-parkly-surface-border bg-white"
        source={{ uri: user.avatarUrl }}
        style={{ height: size, width: size }}
      />
    );
  }

  return (
    <View
      className="items-center justify-center rounded-full border border-parkly-surface-border bg-parkly-input-bg"
      style={{ height: size, width: size }}
    >
      <Feather name="user" size={Math.round(size * 0.38)} color="#9AA79F" />
    </View>
  );
}
