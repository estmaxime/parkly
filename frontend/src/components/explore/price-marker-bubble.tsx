import { Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { formatPrice } from '@/utils/explore';

type PriceMarkerBubbleProps = {
  price: number;
  active?: boolean;
};

export function PriceMarkerBubble({ price, active = false }: PriceMarkerBubbleProps) {
  const { theme } = useParklyTheme();

  const bubbleBackground = active ? theme.accent : theme.markerInactiveBackground;
  const bubbleBorder = active ? theme.accent : theme.markerInactiveBorder;
  const bubbleText = active ? theme.accentText : theme.markerInactiveText;

  return (
    <View
      pointerEvents="none"
      style={{
        alignItems: 'center',
        opacity: active ? 1 : 0.92,
      }}
    >
      <View
        style={{
          alignItems: 'center',
          backgroundColor: bubbleBackground,
          borderColor: bubbleBorder,
          borderRadius: 8,
          borderWidth: 1,
          justifyContent: 'center',

          // Important: same size for active and inactive.
          minHeight: 30,
          minWidth: 64,
          paddingHorizontal: 10,
          paddingVertical: 5,

          shadowColor: '#000000',
          shadowOffset: { width: 0, height: 6 },
          shadowOpacity: active ? 0.22 : 0.16,
          shadowRadius: active ? 10 : 8,
          elevation: active ? 6 : 4,
        }}
      >
        <Text
          numberOfLines={1}
          style={{
            color: bubbleText,
            fontSize: 12,
            fontWeight: '800',
            lineHeight: 16,
          }}
        >
          {formatPrice(price)}
        </Text>
      </View>

      <View
        style={{
          borderLeftColor: 'transparent',
          borderLeftWidth: 5,
          borderRightColor: 'transparent',
          borderRightWidth: 5,
          borderTopColor: bubbleBackground,
          borderTopWidth: 6,
          height: 0,
          marginTop: -1,
          width: 0,
        }}
      />
    </View>
  );
}
