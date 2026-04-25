import { Feather } from '@expo/vector-icons';
import type { ComponentProps } from 'react';
import { Text, View } from 'react-native';

import { ParklyTheme } from '@/constants/theme';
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
  return (
    <View
      testID={`parking-detail-feature-${feature.id}`}
      className="mb-3 flex-row items-center rounded-xl px-3 py-3"
      style={{
        backgroundColor: '#1B3022',
        width: '48.25%',
      }}
    >
      <View
        className="mr-3 size-8 items-center justify-center rounded-full"
        style={{ backgroundColor: '#0C2216' }}
      >
        <Feather name={getFeatureIconName(feature.kind)} size={15} color={ParklyTheme.accent} />
      </View>
      <Text className="flex-1 text-[14px] font-medium text-white">{feature.label}</Text>
    </View>
  );
}
