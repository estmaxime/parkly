import { Feather } from '@expo/vector-icons';
import { Pressable, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

type InlineErrorBannerProps = {
  actionLabel?: string;
  actionTestID?: string;
  details?: string[];
  isTablet?: boolean;
  message: string;
  onAction?: () => void;
  onDismiss?: () => void;
  testID?: string;
  title?: string;
};

export function InlineErrorBanner({
  actionLabel,
  actionTestID,
  details = [],
  isTablet = false,
  message,
  onAction,
  onDismiss,
  testID,
  title = 'Something went wrong',
}: InlineErrorBannerProps) {
  const { theme } = useParklyTheme();
  const hasAction = Boolean(actionLabel && onAction);

  return (
    <View
      testID={testID}
      accessibilityRole="alert"
      className="rounded-[12px] border"
      style={{
        backgroundColor: theme.dangerBackground,
        borderColor: theme.dangerBorder,
        paddingHorizontal: isTablet ? 16 : 14,
        paddingVertical: isTablet ? 14 : 12,
      }}
    >
      <View className="flex-row items-start">
        <View
          className="mr-3 items-center justify-center rounded-full"
          style={{
            backgroundColor: theme.background,
            height: isTablet ? 28 : 24,
            width: isTablet ? 28 : 24,
          }}
        >
          <Feather name="alert-triangle" size={isTablet ? 16 : 14} color={theme.dangerText} />
        </View>

        <View className="min-w-0 flex-1">
          <Text
            className="font-semibold"
            style={{
              color: theme.textPrimary,
              fontSize: isTablet ? 15 : 13,
              lineHeight: isTablet ? 21 : 18,
            }}
          >
            {title}
          </Text>
          <Text
            className="mt-1"
            style={{
              color: theme.textSecondary,
              fontSize: isTablet ? 14 : 12,
              lineHeight: isTablet ? 21 : 17,
            }}
          >
            {message}
          </Text>

          {details.length > 0 ? (
            <View className="mt-2">
              {details.map((detail) => (
                <Text
                  key={detail}
                  style={{
                    color: theme.textSecondary,
                    fontSize: isTablet ? 13 : 11,
                    lineHeight: isTablet ? 19 : 16,
                  }}
                >
                  {detail}
                </Text>
              ))}
            </View>
          ) : null}

          {hasAction ? (
            <Pressable
              testID={actionTestID}
              accessibilityRole="button"
              className="mt-3 self-start"
              onPress={onAction}
              style={({ pressed }) => ({
                opacity: pressed ? 0.72 : 1,
              })}
            >
              <View
                className="rounded-full border"
                style={{
                  alignItems: 'center',
                  borderColor: theme.dangerBorder,
                  justifyContent: 'center',
                  paddingHorizontal: isTablet ? 16 : 14,
                  paddingVertical: isTablet ? 8 : 7,
                }}
              >
                <Text
                  className="font-semibold"
                  style={{ color: theme.dangerText, fontSize: isTablet ? 13 : 12 }}
                >
                  {actionLabel}
                </Text>
              </View>
            </Pressable>
          ) : null}
        </View>

        {onDismiss ? (
          <Pressable
            accessibilityLabel="Dismiss error"
            accessibilityRole="button"
            className="ml-2 rounded-full p-1"
            hitSlop={8}
            onPress={onDismiss}
          >
            <Feather name="x" size={isTablet ? 18 : 16} color={theme.textSecondary} />
          </Pressable>
        ) : null}
      </View>
    </View>
  );
}
