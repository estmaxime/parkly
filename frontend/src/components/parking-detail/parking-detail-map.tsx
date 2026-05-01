import { View } from 'react-native';

import { DETAIL_BACKGROUND, DETAIL_MAP_BACKGROUND } from '@/constants/parking-detail';
import { ParklyTheme } from '@/constants/theme';

type ParkingDetailMapProps = {
  latitude: number;
  longitude: number;
};

export function ParkingDetailMap({ latitude, longitude }: ParkingDetailMapProps) {
  return (
    <View
      testID="detail-map-view"
      accessibilityLabel={`Map preview centered at ${latitude.toFixed(4)}, ${longitude.toFixed(4)}`}
      className="flex-1 items-center justify-center"
      style={{ backgroundColor: DETAIL_MAP_BACKGROUND }}
    >
      <View
        className="size-14 items-center justify-center rounded-full"
        style={{ backgroundColor: `${DETAIL_BACKGROUND}E6` }}
      >
        <View
          className="size-4 rounded-full"
          style={{
            backgroundColor: ParklyTheme.accent,
            shadowColor: ParklyTheme.accent,
            shadowOffset: { width: 0, height: 0 },
            shadowOpacity: 0.55,
            shadowRadius: 12,
          }}
        />
      </View>
    </View>
  );
}
