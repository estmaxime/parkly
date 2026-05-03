import { View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

type ParkingDetailMapProps = {
  latitude: number;
  longitude: number;
};

export function ParkingDetailMap({ latitude, longitude }: ParkingDetailMapProps) {
  const { appearancePreference, theme } = useParklyTheme();
  const isHighContrastDark = appearancePreference === 'highContrastDark';

  return (
    <View
      testID="detail-map-view"
      accessibilityLabel={`Map preview centered at ${latitude.toFixed(4)}, ${longitude.toFixed(4)}`}
      className="flex-1 items-center justify-center"
      style={{ backgroundColor: theme.exploreMapBackground }}
    >
      <View
        className="size-14 items-center justify-center rounded-full"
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
          }}
        />
      </View>
    </View>
  );
}
