import { Switch, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

type ProfilePreferenceToggleRowProps = {
  description: string;
  onChange: (value: boolean) => void;
  testID: string;
  title: string;
  value: boolean;
};

export function ProfilePreferenceToggleRow({
  description,
  onChange,
  testID,
  title,
  value,
}: ProfilePreferenceToggleRowProps) {
  const { theme } = useParklyTheme();

  return (
    <View
      className="flex-row items-center justify-between rounded-2xl border px-4 py-3"
      style={{
        borderColor: theme.surfaceBorder,
        backgroundColor: theme.inputBackground,
      }}
    >
      <View className="mr-4 flex-1">
        <Text className="text-[15px] font-semibold" style={{ color: theme.textPrimary }}>
          {title}
        </Text>
        <Text className="mt-1 text-[12px]" style={{ color: theme.textSecondary }}>
          {description}
        </Text>
      </View>
      <Switch
        testID={testID}
        value={value}
        onValueChange={onChange}
        trackColor={{
          false: theme.switchTrackOff,
          true: theme.switchTrackOn,
        }}
        thumbColor={theme.textPrimary}
      />
    </View>
  );
}
