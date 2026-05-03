import type { NativeScrollEvent } from 'react-native';

const DEFAULT_SCROLL_END_THRESHOLD = 160;

export function isNearScrollEnd(
  event: NativeScrollEvent,
  threshold = DEFAULT_SCROLL_END_THRESHOLD,
): boolean {
  return (
    event.layoutMeasurement.height + event.contentOffset.y >= event.contentSize.height - threshold
  );
}
