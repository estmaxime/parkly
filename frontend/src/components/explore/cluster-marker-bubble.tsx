import { Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

type ClusterMarkerBubbleProps = {
  count: number;
};

export function ClusterMarkerBubble({ count }: ClusterMarkerBubbleProps) {
  const { theme } = useParklyTheme();

  return (
    <View
      pointerEvents="none"
      style={{
        alignItems: 'center',
        backgroundColor: theme.floatingSurfaceStrong,
        borderColor: theme.accent,
        borderRadius: 24,
        borderWidth: 2,
        height: 48,
        justifyContent: 'center',
        shadowColor: '#000000',
        shadowOffset: { width: 0, height: 8 },
        shadowOpacity: 0.2,
        shadowRadius: 10,
        width: 48,
        elevation: 6,
      }}
    >
      <Text
        numberOfLines={1}
        style={{
          color: theme.textPrimary,
          fontSize: 15,
          fontWeight: '800',
          lineHeight: 20,
        }}
      >
        {count}
      </Text>
    </View>
  );
}
