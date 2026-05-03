import { Pressable, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

import { InlineErrorBanner } from './inline-error-banner';

type ScreenErrorStateProps = {
  actionLabel?: string;
  actionTestID?: string;
  backgroundColor?: string;
  isTablet?: boolean;
  message: string;
  onAction?: () => void;
  onSecondaryAction?: () => void;
  secondaryActionLabel?: string;
  secondaryActionTestID?: string;
  testID?: string;
  title?: string;
};

export function ScreenErrorState({
  actionLabel,
  actionTestID,
  backgroundColor,
  isTablet = false,
  message,
  onAction,
  onSecondaryAction,
  secondaryActionLabel,
  secondaryActionTestID,
  testID,
  title = 'Something went wrong',
}: ScreenErrorStateProps) {
  const { theme } = useParklyTheme();
  const hasSecondaryAction = Boolean(secondaryActionLabel && onSecondaryAction);

  return (
    <View
      testID={testID}
      className="flex-1 items-center justify-center px-6"
      style={{ backgroundColor: backgroundColor ?? theme.background }}
    >
      <View className="w-full max-w-[380px]">
        <InlineErrorBanner
          actionLabel={actionLabel}
          actionTestID={actionTestID}
          isTablet={isTablet}
          message={message}
          onAction={onAction}
          title={title}
        />

        {hasSecondaryAction ? (
          <Pressable
            testID={secondaryActionTestID}
            accessibilityRole="button"
            className="mt-4 self-center rounded-full border"
            onPress={onSecondaryAction}
            style={({ pressed }) => ({
              borderColor: theme.surfaceBorder,
              opacity: pressed ? 0.72 : 1,
              paddingHorizontal: isTablet ? 18 : 16,
              paddingVertical: isTablet ? 9 : 8,
            })}
          >
            <Text
              className="font-semibold"
              style={{
                color: theme.textSecondary,
                fontSize: isTablet ? 13 : 12,
              }}
            >
              {secondaryActionLabel}
            </Text>
          </Pressable>
        ) : null}
      </View>
    </View>
  );
}
