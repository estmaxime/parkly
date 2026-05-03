import { ScreenErrorState } from '@/components/ui/screen-error-state';

export function ParkingDetailErrorState({
  message,
  onRetry,
}: {
  message: string;
  onRetry: () => void;
}) {
  return (
    <ScreenErrorState
      testID="parking-detail-error"
      title="Unable to load this spot"
      message={message}
      actionLabel="Try again"
      actionTestID="parking-detail-retry-button"
      backgroundColor="#112118"
      onAction={onRetry}
    />
  );
}
