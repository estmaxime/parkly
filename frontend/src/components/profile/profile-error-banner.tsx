import { Pressable, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

type ProfileErrorBannerProps = {
  isTablet?: boolean;
  message: string;
  onRetry: () => void;
};

export function ProfileErrorBanner({
  isTablet = false,
  message,
  onRetry,
}: ProfileErrorBannerProps) {
  const { theme } = useParklyTheme();

  return (
    <View
      testID="profile-error-banner"
      className="rounded-2xl border"
      style={{
        backgroundColor: theme.surface,
        borderColor: theme.surfaceBorder,
        marginBottom: isTablet ? 28 : 24,
        paddingHorizontal: isTablet ? 18 : 16,
        paddingVertical: isTablet ? 16 : 12,
      }}
    >
      <Text
        className="font-semibold"
        style={{
          color: theme.textPrimary,
          fontSize: isTablet ? 14 : 13,
        }}
      >
        Profile refresh failed
      </Text>
      <Text
        className="mt-1"
        style={{
          color: theme.textSecondary,
          fontSize: isTablet ? 13 : 12,
          lineHeight: isTablet ? 18 : 16,
        }}
      >
        {message}
      </Text>
      <Pressable
        testID="profile-retry-button"
        onPress={onRetry}
        className="mt-3 self-start rounded-full"
        style={{ backgroundColor: theme.floatingSurface }}
      >
        <Text
          className="font-semibold"
          style={{
            color: theme.accent,
            fontSize: isTablet ? 13 : 12,
            paddingHorizontal: 16,
            paddingVertical: 8,
          }}
        >
          Retry
        </Text>
      </Pressable>
    </View>
  );
}
