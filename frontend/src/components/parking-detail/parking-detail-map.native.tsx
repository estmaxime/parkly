import { View } from 'react-native';
import MapView, { Marker } from 'react-native-maps';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

type ParkingDetailMapProps = {
  latitude: number;
  longitude: number;
};

export function ParkingDetailMap({ latitude, longitude }: ParkingDetailMapProps) {
  const { appearancePreference, theme } = useParklyTheme();
  const isHighContrastDark = appearancePreference === 'highContrastDark';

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
          style={{
            backgroundColor: isHighContrastDark ? '#000000' : `${theme.background}E6`,
            borderColor: isHighContrastDark ? '#FFFFFF' : 'transparent',
            borderWidth: isHighContrastDark ? 1 : 0,
          }}
        >
          <View
            className="size-4 rounded-full"
            style={{
              backgroundColor: theme.accent,
              shadowColor: theme.accent,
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
