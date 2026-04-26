import { Text, View } from 'react-native';

import { ParklyTheme } from '@/constants/theme';
import { formatPrice } from '@/utils/explore';

type PriceMarkerBubbleProps = {
  price: number;
  active?: boolean;
};

export function PriceMarkerBubble({ price, active = false }: PriceMarkerBubbleProps) {
  return (
    <View className={`items-center ${active ? '' : 'opacity-90'}`}>
      <View
        className="rounded-lg px-[11px] py-[5px]"
        style={{
          backgroundColor: active ? ParklyTheme.accent : ParklyTheme.markerInactiveBackground,
          borderColor: active ? ParklyTheme.markerActiveBorder : ParklyTheme.markerInactiveBorder,
          borderWidth: active ? 2 : 1,
          paddingHorizontal: active ? 14 : 11,
          paddingVertical: active ? 8 : 5,
          shadowColor: '#000000',
          shadowOffset: { width: 0, height: active ? 14 : 8 },
          shadowOpacity: active ? 0.28 : 0.2,
          shadowRadius: active ? 18 : 10,
          elevation: active ? 9 : 5,
        }}
      >
        <Text
          className={active ? 'font-bold text-[14px]' : 'font-bold text-[12px]'}
          style={{
            color: active ? ParklyTheme.accentText : ParklyTheme.markerInactiveText,
            lineHeight: active ? 20 : 16,
          }}
        >
          {formatPrice(price)}
        </Text>
      </View>
      <View
        style={{
          width: 0,
          height: 0,
          borderLeftWidth: active ? 6 : 4,
          borderRightWidth: active ? 6 : 4,
          borderTopWidth: active ? 7 : 5,
          borderLeftColor: 'transparent',
          borderRightColor: 'transparent',
          borderTopColor: active ? ParklyTheme.accent : ParklyTheme.markerInactiveBackground,
          marginTop: active ? 6 : 5,
        }}
      />
    </View>
  );
}
