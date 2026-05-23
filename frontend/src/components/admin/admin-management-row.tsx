import { Feather } from '@expo/vector-icons';
import type { ReactNode } from 'react';
import { Pressable, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

type AdminManagementRowProps = {
  icon: ReactNode;
  onPress?: () => void;
  subtitle: string;
  testID?: string;
  title: string;
};

export function AdminManagementRow({
  icon,
  onPress,
  subtitle,
  testID,
  title,
}: AdminManagementRowProps) {
  const { appearancePreference, theme } = useParklyTheme();
  const isHighContrast =
    appearancePreference === 'highContrastDark' || appearancePreference === 'highContrastLight';

  return (
    <Pressable
      testID={testID}
      accessibilityRole={onPress ? 'button' : undefined}
      className="w-full"
      disabled={!onPress}
      onPress={onPress}
      style={
        /* istanbul ignore next */
        ({ pressed }) => ({ opacity: pressed && onPress ? 0.82 : 1 })
      }
    >
      <View
        testID={testID ? `${testID}-surface` : undefined}
        className="w-full flex-row items-center justify-between rounded-[28px] border px-5 py-5"
        style={{
          backgroundColor: theme.surface,
          borderColor: theme.surfaceBorder,
          borderWidth: isHighContrast ? 2 : 1,
          shadowColor: isHighContrast ? 'transparent' : '#000000',
          shadowOffset: isHighContrast ? { width: 0, height: 0 } : { width: 0, height: 10 },
          shadowOpacity: isHighContrast ? 0 : 0.12,
          shadowRadius: isHighContrast ? 0 : 18,
          elevation: isHighContrast ? 0 : 5,
        }}
      >
        <View className="flex-1 flex-row items-center">
          <View
            className="size-12 items-center justify-center rounded-2xl"
            style={{ backgroundColor: theme.inputBackground }}
          >
            {icon}
          </View>

          <View className="ml-4 flex-1">
            <Text
              className="font-bold"
              style={{ color: theme.textPrimary, fontSize: 18, lineHeight: 24 }}
            >
              {title}
            </Text>
            <Text
              className="mt-1"
              style={{ color: theme.textSecondary, fontSize: 14, lineHeight: 20 }}
            >
              {subtitle}
            </Text>
          </View>
        </View>

        <View className="ml-4 size-8 items-center justify-center rounded-full">
          <Feather name="chevron-right" size={20} color={theme.textSecondary} />
        </View>
      </View>
    </Pressable>
  );
}
