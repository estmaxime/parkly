import { View } from 'react-native';

import { InlineErrorBanner } from '@/components/ui/inline-error-banner';

type ProfileErrorBannerProps = {
  isTablet?: boolean;
  message: string;
  onRetry?: () => void;
  title?: string;
};

export function ProfileErrorBanner({
  isTablet = false,
  message,
  onRetry,
  title = 'Profile refresh failed',
}: ProfileErrorBannerProps) {
  return (
    <View style={{ marginBottom: isTablet ? 28 : 24 }}>
      <InlineErrorBanner
        testID="profile-error-banner"
        title={title}
        message={message}
        actionLabel={onRetry ? 'Retry' : undefined}
        isTablet={isTablet}
        onAction={onRetry}
      />
    </View>
  );
}
