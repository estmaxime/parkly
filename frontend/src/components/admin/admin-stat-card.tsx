import type { ReactNode } from 'react';
import { Text, View } from 'react-native';

type AdminStatCardProps = {
  icon: ReactNode;
  label: string;
  testID?: string;
  value: string;
};

export function AdminStatCard({ icon, label, testID, value }: AdminStatCardProps) {
  return (
    <View
      testID={testID}
      className="flex-1 rounded-[28px] border border-white/5 bg-parkly-surface px-5 py-[21px]"
      style={{
        shadowColor: '#000000',
        shadowOffset: { width: 0, height: 10 },
        shadowOpacity: 0.16,
        shadowRadius: 18,
        elevation: 6,
      }}
    >
      <View className="flex-row items-center">
        {icon}
        <Text className="ml-3 text-[14px] font-medium text-parkly-text-secondary">{label}</Text>
      </View>

      <Text className="mt-6 text-[30px] font-extrabold tracking-[-0.75px] text-parkly-text-primary">
        {value}
      </Text>
    </View>
  );
}
