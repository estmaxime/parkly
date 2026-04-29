import { View } from 'react-native';

import { InlineErrorBanner } from '@/components/ui/inline-error-banner';

export function ParkingDetailErrorState({
  message,
  onRetry,
}: {
  message: string;
  onRetry: () => void;
}) {
  return (
    <View
      className="flex-1 items-center justify-center px-6"
      style={{ backgroundColor: '#112118' }}
    >
      <View className="w-full max-w-[360px]">
        <InlineErrorBanner
          testID="parking-detail-error"
          title="Unable to load this spot"
          message={message}
          actionLabel="Try again"
          actionTestID="parking-detail-retry-button"
          onAction={onRetry}
        />
      </View>
    </View>
  );
}
