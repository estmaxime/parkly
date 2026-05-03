import { View } from 'react-native';
import MapView, { Marker } from 'react-native-maps';

import { DETAIL_BACKGROUND } from '@/constants/parking-detail';
import { ParklyTheme } from '@/constants/theme';

type ParkingDetailMapProps = {
  latitude: number;
  longitude: number;
};

export function ParkingDetailMap({ latitude, longitude }: ParkingDetailMapProps) {
  return (
    <MapView
      testID="detail-map-view"
      style={{ flex: 1 }}
      initialRegion={{
        latitude,
        longitude,
        latitudeDelta: 0.01,
        longitudeDelta: 0.01,
      }}
      scrollEnabled={false}
      zoomEnabled={false}
      rotateEnabled={false}
      pitchEnabled={false}
      toolbarEnabled={false}
      pointerEvents="none"
    >
      <Marker coordinate={{ latitude, longitude }}>
        <View
          className="size-12 items-center justify-center rounded-full"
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
              elevation: 6,
            }}
          />
        </View>
      </Marker>
    </MapView>
  );
}
