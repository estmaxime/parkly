import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { getAuthErrorTitle } from '@/utils/auth-error';
import type { NormalizedError } from '@/utils/error';

type AuthErrorBannerProps = {
  actionLabel?: string;
  details?: string[];
  error: NormalizedError;
  fallbackTitle: string;
  isTablet?: boolean;
  onAction?: () => void;
  onDismiss: () => void;
  testID: string;
};

export function AuthErrorBanner({
  actionLabel,
  details = [],
  error,
  fallbackTitle,
  isTablet = false,
  onAction,
  onDismiss,
  testID,
}: AuthErrorBannerProps) {
  return (
    <InlineErrorBanner
      testID={testID}
      title={getAuthErrorTitle(error, fallbackTitle)}
      message={error.message}
      details={details}
      actionLabel={actionLabel}
      onAction={onAction}
      isTablet={isTablet}
      onDismiss={onDismiss}
    />
  );
}
