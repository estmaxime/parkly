import { Pressable, Text } from 'react-native';

import { ParklyTheme } from '@/constants/theme';

type FilterChipProps = {
  isActive: boolean;
  label: string;
  onPress: () => void;
  testID: string;
};

export function FilterChip({ isActive, label, onPress, testID }: FilterChipProps) {
  return (
    <Pressable
      testID={testID}
      accessibilityRole="button"
      accessibilityState={{ selected: isActive }}
      className={`h-9 items-center justify-center rounded-full px-5 ${
        isActive ? 'bg-parkly-accent' : 'border border-parkly-surface-border bg-parkly-input-bg'
      }`}
      onPress={onPress}
      style={
        isActive
          ? {
              shadowColor: ParklyTheme.accent,
              shadowOffset: { width: 0, height: 0 },
              shadowOpacity: 0.3,
              shadowRadius: 10,
              elevation: 4,
            }
          : undefined
      }
    >
      <Text
        className={`text-[14px] ${isActive ? 'font-bold text-parkly-accent-text' : 'font-medium text-parkly-text-secondary'}`}
      >
        {label}
      </Text>
    </Pressable>
  );
}
