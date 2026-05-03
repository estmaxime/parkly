import type { ReactNode } from 'react';
import { Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

type AdminStatCardProps = {
  icon: ReactNode;
  label: string;
  testID?: string;
  value: string;
};

export function AdminStatCard({ icon, label, testID, value }: AdminStatCardProps) {
  const { theme } = useParklyTheme();

  return (
    <View
      testID={testID}
      className="flex-1 rounded-[28px] border px-5 py-[21px]"
      style={{
        backgroundColor: theme.surface,
        borderColor: theme.surfaceBorder,
        shadowColor: '#000000',
        shadowOffset: { width: 0, height: 10 },
        shadowOpacity: 0.16,
        shadowRadius: 18,
        elevation: 6,
      }}
    >
      <View className="flex-row items-center">
        {icon}
        <Text
          className="ml-3 font-medium"
          style={{ color: theme.textSecondary, fontSize: 14, lineHeight: 20 }}
        >
          {label}
        </Text>
      </View>

      <Text
        className="mt-6 font-extrabold"
        style={{
          color: theme.textPrimary,
          fontSize: 30,
          letterSpacing: -0.75,
          lineHeight: 38,
        }}
      >
        {value}
      </Text>
    </View>
  );
}
