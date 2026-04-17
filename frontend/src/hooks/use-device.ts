import { useWindowDimensions } from 'react-native';

const TABLET_MIN_WIDTH = 768;

export function useDevice() {
  const { width, height } = useWindowDimensions();
  const isTablet = width >= TABLET_MIN_WIDTH;
  return { isTablet, screenWidth: width, screenHeight: height };
}
