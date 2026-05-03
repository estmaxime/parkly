import { ScreenErrorState } from '@/components/ui/screen-error-state';
import { useParklyTheme } from '@/hooks/use-parkly-theme';

export function ParkingDetailErrorState({
  message,
  onRetry,
}: {
  message: string;
  onRetry: () => void;
}) {
  const { theme } = useParklyTheme();

  return (
    <ScreenErrorState
      testID="parking-detail-error"
      title="Unable to load this spot"
      message={message}
      actionLabel="Try again"
      actionTestID="parking-detail-retry-button"
      backgroundColor={theme.background}
      onAction={onRetry}
    />
  );
}
