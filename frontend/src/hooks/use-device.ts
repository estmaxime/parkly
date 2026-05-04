import { useWindowDimensions } from 'react-native';

const TABLET_MIN_SHORT_SIDE = 768;
const LARGE_TABLET_MIN_LONG_SIDE = 1024;

export function useDevice() {
  const { width, height } = useWindowDimensions();
  const shortestSide = Math.min(width, height);
  const longestSide = Math.max(width, height);
  const isLandscape = width > height;
  const isTablet = shortestSide >= TABLET_MIN_SHORT_SIDE;
  const isLargeTablet = isTablet && longestSide >= LARGE_TABLET_MIN_LONG_SIDE;

  return {
    isLandscape,
    isLargeTablet,
    isTablet,
    longestSide,
    screenHeight: height,
    screenWidth: width,
    shortestSide,
  };
}
