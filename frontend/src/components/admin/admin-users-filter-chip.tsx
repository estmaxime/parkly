import { Pressable, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

type FilterChipProps = {
  isActive: boolean;
  label: string;
  onPress: () => void;
  testID: string;
};

export function FilterChip({ isActive, label, onPress, testID }: FilterChipProps) {
  const { theme } = useParklyTheme();

  return (
    <Pressable
      testID={testID}
      accessibilityRole="button"
      accessibilityState={{ selected: isActive }}
      onPress={onPress}
      style={
        /* istanbul ignore next */
        ({ pressed }) => ({ opacity: pressed ? 0.72 : 1 })
      }
    >
      <View
        className="h-9 items-center justify-center rounded-full px-5"
        style={{
          backgroundColor: isActive ? theme.accent : theme.inputBackground,
          borderColor: isActive ? theme.accent : theme.inputBorder,
          borderWidth: 1.5,
          shadowColor: theme.accent,
          shadowOffset: { width: 0, height: 0 },
          shadowOpacity: isActive ? 0.3 : 0,
          shadowRadius: isActive ? 10 : 0,
          elevation: isActive ? 4 : 0,
        }}
      >
        <Text
          style={{
            color: isActive ? theme.accentText : theme.textPrimary,
            fontSize: 14,
            fontWeight: isActive ? '700' : '600',
            lineHeight: 20,
          }}
        >
          {label}
        </Text>
      </View>
    </Pressable>
  );
}
