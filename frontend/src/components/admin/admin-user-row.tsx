import { Feather } from '@expo/vector-icons';
import { Pressable, Text, View } from 'react-native';

import { DANGER_BG, DANGER_RED } from '@/constants/admin-users';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { AdminUser } from '@/services/admin';
import { getDisplayName } from '@/utils/admin-users';

import { AdminUserAvatar } from './admin-user-avatar';

type AdminUserRowProps = {
  onDeletePress: (user: AdminUser) => void;
  user: AdminUser;
};

export function AdminUserRow({ onDeletePress, user }: AdminUserRowProps) {
  const { theme } = useParklyTheme();

  return (
    <View
      testID={`admin-user-row-${user.id}`}
      className="mb-2 w-full flex-row items-center justify-between rounded-[12px] border p-3"
      style={{
        backgroundColor: theme.surface,
        borderColor: theme.surfaceBorder,
      }}
    >
      <View className="min-w-0 flex-1 flex-row items-center">
        <AdminUserAvatar user={user} />

        <View className="ml-4 min-w-0 flex-1">
          <Text
            className="font-semibold"
            numberOfLines={1}
            style={{ color: theme.textPrimary, fontSize: 16, lineHeight: 24 }}
          >
            {getDisplayName(user)}
          </Text>
          <Text
            className="font-medium"
            numberOfLines={1}
            style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 16 }}
          >
            {user.email}
          </Text>
        </View>
      </View>

      <Pressable
        testID={`admin-delete-user-${user.id}`}
        accessibilityLabel={`Delete ${getDisplayName(user)}`}
        accessibilityRole="button"
        className="ml-3 flex-row items-center rounded-[8px] px-[13px] py-[7px]"
        onPress={() => onDeletePress(user)}
        style={
          /* istanbul ignore next */
          ({ pressed }) => ({
            backgroundColor: DANGER_BG,
            opacity: pressed ? 0.72 : 1,
          })
        }
      >
        <Feather name="trash-2" size={12} color={DANGER_RED} />
        <Text className="ml-1 text-[12px] font-semibold leading-4" style={{ color: DANGER_RED }}>
          Delete
        </Text>
      </Pressable>
    </View>
  );
}
