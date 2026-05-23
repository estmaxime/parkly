import type { ComponentType } from 'react';
import { useMemo } from 'react';
import { Platform, type StyleProp, View, type ViewStyle } from 'react-native';

type RTCViewComponent = ComponentType<{
  mirror?: boolean;
  objectFit?: 'contain' | 'cover';
  streamURL: string;
  style?: StyleProp<ViewStyle>;
  testID?: string;
  zOrder?: number;
}>;

type RtcVideoViewProps = {
  mirror?: boolean;
  objectFit?: 'contain' | 'cover';
  streamUrl?: string;
  style?: StyleProp<ViewStyle>;
  testID?: string;
  zOrder?: number;
};

function loadRTCView(): RTCViewComponent | null {
  if (Platform.OS === 'web') {
    return null;
  }

  try {
    // Lazy require keeps tests and unsupported runtimes from loading the native
    // WebRTC view before a video stream is actually rendered.
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    const module = require('react-native-webrtc') as { RTCView?: RTCViewComponent };
    return module.RTCView ?? null;
  } catch {
    return null;
  }
}

export function RtcVideoView({
  mirror,
  objectFit = 'cover',
  streamUrl,
  style,
  testID,
  zOrder,
}: RtcVideoViewProps) {
  const RTCView = useMemo(() => loadRTCView(), []);

  if (!streamUrl) {
    return null;
  }

  if (!RTCView) {
    return <View testID={testID} style={style} />;
  }

  return (
    <RTCView
      mirror={mirror}
      objectFit={objectFit}
      streamURL={streamUrl}
      style={style}
      testID={testID}
      zOrder={zOrder}
    />
  );
}
