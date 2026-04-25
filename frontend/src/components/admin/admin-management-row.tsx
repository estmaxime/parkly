import { Feather } from '@expo/vector-icons';
import type { ReactNode } from 'react';
import { Pressable, Text, View } from 'react-native';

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
  return (
    <Pressable
      testID={testID}
      accessibilityRole={onPress ? 'button' : undefined}
      className="w-full flex-row items-center justify-between rounded-[28px] border border-white/5 bg-parkly-surface px-5 py-5"
      disabled={!onPress}
      onPress={onPress}
      style={{
        shadowColor: '#000000',
        shadowOffset: { width: 0, height: 10 },
        shadowOpacity: 0.12,
        shadowRadius: 18,
        elevation: 5,
      }}
    >
      <View className="flex-1 flex-row items-center">
        <View className="size-12 items-center justify-center rounded-2xl bg-[#163220]">{icon}</View>

        <View className="ml-4 flex-1">
          <Text className="text-[18px] font-bold text-parkly-text-primary">{title}</Text>
          <Text className="mt-1 text-[14px] text-parkly-text-secondary">{subtitle}</Text>
        </View>
      </View>

      <View className="ml-4 size-8 items-center justify-center rounded-full">
        <Feather name="chevron-right" size={20} color="#93A39A" />
      </View>
    </Pressable>
  );
}
