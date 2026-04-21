import { Stack, useLocalSearchParams } from 'expo-router';
import { View } from 'react-native';

type ReviewRouteParams = {
  id?: string | string[];
  title?: string | string[];
};

function readStringParam(value: string | string[] | undefined): string | null {
  if (Array.isArray(value)) {
    return value[0] ?? null;
  }

  return typeof value === 'string' && value.trim().length > 0 ? value : null;
}

export default function ParkingReviewsPlaceholderRoute() {
  const params = useLocalSearchParams<ReviewRouteParams>();
  const title = readStringParam(params.title);

  return (
    <View testID="parking-reviews-screen" className="flex-1 bg-parkly-bg">
      <Stack.Screen options={{ title: title ? `${title} Reviews` : 'Reviews' }} />
    </View>
  );
}
