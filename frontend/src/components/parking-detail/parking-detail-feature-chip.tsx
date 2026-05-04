import { Feather } from '@expo/vector-icons';
import type { ComponentProps } from 'react';
import { Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { ParkingFeature, ParkingFeatureKind } from '@/services/parking';

function getFeatureIconName(kind: ParkingFeatureKind): ComponentProps<typeof Feather>['name'] {
  switch (kind) {
    case 'camera':
      return 'camera';
    case 'sun':
      return 'sun';
    case 'shield':
      return 'shield';
    case 'key':
      return 'key';
    case 'phone':
      return 'phone-call';
    case 'moon':
      return 'moon';
    case 'home':
      return 'home';
    case 'car':
    default:
      return 'truck';
  }
}

export function ParkingDetailFeatureChip({ feature }: { feature: ParkingFeature }) {
  const { appearancePreference, theme } = useParklyTheme();
  const isHighContrastDark = appearancePreference === 'highContrastDark';

  return (
    <View
      testID={`parking-detail-feature-${feature.id}`}
      className="mb-3 flex-row items-center rounded-xl px-3 py-3"
      style={{
        backgroundColor: isHighContrastDark ? '#000000' : theme.surface,
        borderColor: isHighContrastDark ? '#FFFFFF' : theme.surfaceBorder,
        borderWidth: 1,
        width: '48.25%',
      }}
    >
      <View
        className="mr-3 size-8 items-center justify-center rounded-full"
        style={{ backgroundColor: isHighContrastDark ? '#052E16' : theme.accentSoft }}
      >
        <Feather name={getFeatureIconName(feature.kind)} size={15} color={theme.accent} />
      </View>
      <Text
        numberOfLines={2}
        className="flex-1 text-[14px] font-medium"
        style={{ color: theme.textPrimary }}
      >
        {feature.label}
      </Text>
    </View>
  );
}
