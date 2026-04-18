import { Feather } from '@expo/vector-icons';
import type { ReactNode } from 'react';
import { Pressable, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

type ProfileSettingRowProps = {
  icon: ReactNode;
  isTablet?: boolean;
  onPress: () => void;
  showTopBorder?: boolean;
  testID: string;
  title: string;
};

export function ProfileSettingRow({
  icon,
  isTablet = false,
  onPress,
  showTopBorder = false,
  testID,
  title,
}: ProfileSettingRowProps) {
  const { theme } = useParklyTheme();

  return (
    <Pressable
      testID={testID}
      accessibilityRole="button"
      onPress={onPress}
      className="px-4"
      style={{
        borderTopWidth: showTopBorder ? 1 : 0,
        borderTopColor: theme.surfaceBorder,
        minHeight: isTablet ? 64 : 56,
        justifyContent: 'center',
      }}
    >
      <View className="flex-row items-center justify-between">
        <View className="flex-row items-center">
          <View className="mr-4">{icon}</View>
          <Text
            className="font-medium"
            style={{
              color: theme.textPrimary,
              fontSize: isTablet ? 17 : 16,
              lineHeight: isTablet ? 22 : 20,
            }}
          >
            {title}
          </Text>
        </View>
        <Feather name="chevron-right" size={isTablet ? 20 : 18} color={theme.textSecondary} />
      </View>
    </Pressable>
  );
}
