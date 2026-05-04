/**
 * Below are the colors that are used in the app. The colors are defined in the light and dark mode.
 * There are many other ways to style your app. For example, [Nativewind](https://www.nativewind.dev/), [Tamagui](https://tamagui.dev/), [unistyles](https://reactnativeunistyles.vercel.app), etc.
 */

import {
  DarkTheme as NavigationDarkTheme,
  DefaultTheme as NavigationDefaultTheme,
} from '@react-navigation/native';
import { Platform } from 'react-native';

const tintColorLight = '#0a7ea4';
const tintColorDark = '#fff';

export const Colors = {
  light: {
    text: '#11181C',
    background: '#fff',
    tint: tintColorLight,
    icon: '#687076',
    tabIconDefault: '#687076',
    tabIconSelected: tintColorLight,
  },
  dark: {
    text: '#ECEDEE',
    background: '#151718',
    tint: tintColorDark,
    icon: '#9BA1A6',
    tabIconDefault: '#9BA1A6',
    tabIconSelected: tintColorDark,
  },
};

export const Fonts = Platform.select({
  ios: {
    /** iOS `UIFontDescriptorSystemDesignDefault` */
    sans: 'system-ui',
    /** iOS `UIFontDescriptorSystemDesignSerif` */
    serif: 'ui-serif',
    /** iOS `UIFontDescriptorSystemDesignRounded` */
    rounded: 'ui-rounded',
    /** iOS `UIFontDescriptorSystemDesignMonospaced` */
    mono: 'ui-monospace',
  },
  default: {
    sans: 'normal',
    serif: 'serif',
    rounded: 'normal',
    mono: 'monospace',
  },
  web: {
    sans: "system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif",
    serif: "Georgia, 'Times New Roman', serif",
    rounded: "'SF Pro Rounded', 'Hiragino Maru Gothic ProN', Meiryo, 'MS PGothic', sans-serif",
    mono: "SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', 'Courier New', monospace",
  },
});

export type AppearancePreference = 'dark' | 'light' | 'highContrastDark' | 'highContrastLight';

export type ParklyThemePalette = {
  accent: string;
  accentSoft: string;
  accentText: string;
  background: string;
  borderRadius: number;
  dangerBackground: string;
  dangerBorder: string;
  dangerText: string;
  error: string;
  exploreBackground: string;
  exploreMapBackground: string;
  floatingSurface: string;
  floatingSurfaceBorder: string;
  floatingSurfaceStrong: string;
  inputBackground: string;
  inputBorder: string;
  loadingPillBackground: string;
  mapStyle: 'dark' | 'light';
  mapUserDot: string;
  mapUserDotInner: string;
  markerActiveBorder: string;
  markerInactiveBackground: string;
  markerInactiveBorder: string;
  markerInactiveText: string;
  menuSelectedBackground: string;
  navigationMode: 'dark' | 'light';
  overlayScrim: string;
  previewCardBackground: string;
  previewCardBorder: string;
  recenterButtonBackground: string;
  recenterButtonIcon: string;
  sheetHandle: string;
  statusBarStyle: 'light' | 'dark';
  surface: string;
  surfaceBorder: string;
  switchTrackOff: string;
  switchTrackOn: string;
  tabBarBackground: string;
  tabBarBorder: string;
  tabBarInactive: string;
  textMuted: string;
  textPrimary: string;
  textSecondary: string;
  warningBackground: string;
  warningBorder: string;
  warningIcon: string;
};

export const DEFAULT_APPEARANCE_PREFERENCE: AppearancePreference = 'dark';

export const PARKLY_APPEARANCE_OPTIONS: {
  description: string;
  label: string;
  value: AppearancePreference;
}[] = [
  {
    value: 'dark',
    label: 'Dark',
    description: 'Standard dark theme',
  },
  {
    value: 'light',
    label: 'Light',
    description: 'Classic light theme',
  },
  {
    value: 'highContrastDark',
    label: 'High Contrast Dark',
    description: 'Enhanced visibility',
  },
  {
    value: 'highContrastLight',
    label: 'High Contrast Light',
    description: 'Enhanced visibility',
  },
];

const PARKLY_THEMES: Record<AppearancePreference, ParklyThemePalette> = {
  dark: {
    accent: '#38FF14',
    accentSoft: 'rgba(56,255,20,0.14)',
    accentText: '#0a0f0a',
    background: '#0d1f0d',
    borderRadius: 12,
    dangerBackground: '#2B1012',
    dangerBorder: '#401519',
    dangerText: '#FF3030',
    error: '#e05252',
    exploreBackground: '#021708',
    exploreMapBackground: '#03220D',
    floatingSurface: '#143524',
    floatingSurfaceBorder: '#1E3A20',
    floatingSurfaceStrong: '#031D0E',
    inputBackground: '#162816',
    inputBorder: '#1e3a20',
    loadingPillBackground: 'rgba(3, 29, 14, 0.95)',
    mapStyle: 'dark',
    mapUserDot: 'rgba(59, 130, 246, 0.95)',
    mapUserDotInner: 'rgba(255,255,255,0.85)',
    markerActiveBorder: '#FFFFFF',
    markerInactiveBackground: '#2B4234',
    markerInactiveBorder: 'rgba(255,255,255,0.08)',
    markerInactiveText: '#FFFFFF',
    menuSelectedBackground: '#082614',
    navigationMode: 'dark',
    overlayScrim: 'rgba(0,0,0,0.72)',
    previewCardBackground: 'rgba(32, 54, 43, 0.95)',
    previewCardBorder: 'rgba(255,255,255,0.1)',
    recenterButtonBackground: 'rgba(24, 54, 39, 0.9)',
    recenterButtonIcon: '#E5E7EB',
    sheetHandle: '#27402B',
    statusBarStyle: 'light',
    surface: '#162816',
    surfaceBorder: '#1e3a20',
    switchTrackOff: '#081C0B',
    switchTrackOn: '#1E5A1E',
    tabBarBackground: '#183426',
    tabBarBorder: 'rgba(255,255,255,0.08)',
    tabBarInactive: '#8A9A90',
    textMuted: '#5a6a5c',
    textPrimary: '#ffffff',
    textSecondary: '#8fa890',
    warningBackground: '#2A1313',
    warningBorder: '#7A5A12',
    warningIcon: '#EAB308',
  },
  light: {
    accent: '#32D74B',
    accentSoft: 'rgba(50,215,75,0.16)',
    accentText: '#FFFFFF',
    background: '#F6F8F7',
    borderRadius: 12,
    dangerBackground: '#FDECEC',
    dangerBorder: '#F6C9C9',
    dangerText: '#D92D20',
    error: '#D92D20',
    exploreBackground: '#F6F8F7',
    exploreMapBackground: '#F3F4F6',
    floatingSurface: '#FFFFFF',
    floatingSurfaceBorder: '#E5E7EB',
    floatingSurfaceStrong: '#F0F0F0',
    inputBackground: '#FFFFFF',
    inputBorder: '#E5E7EB',
    loadingPillBackground: 'rgba(255,255,255,0.96)',
    mapStyle: 'light',
    mapUserDot: 'rgba(59, 130, 246, 0.95)',
    mapUserDotInner: '#FFFFFF',
    markerActiveBorder: '#FFFFFF',
    markerInactiveBackground: '#FFFFFF',
    markerInactiveBorder: '#D1D5DB',
    markerInactiveText: '#1A1A1A',
    menuSelectedBackground: '#DCFCE7',
    navigationMode: 'light',
    overlayScrim: 'rgba(15, 23, 42, 0.35)',
    previewCardBackground: '#FFFFFF',
    previewCardBorder: '#E5E7EB',
    recenterButtonBackground: '#FFFFFF',
    recenterButtonIcon: '#1A1A1A',
    sheetHandle: '#D1D5DB',
    statusBarStyle: 'dark',
    surface: '#FFFFFF',
    surfaceBorder: '#E5E7EB',
    switchTrackOff: '#D1D5DB',
    switchTrackOn: '#32D74B',
    tabBarBackground: '#FFFFFF',
    tabBarBorder: '#E5E7EB',
    tabBarInactive: '#9CA3AF',
    textMuted: '#9CA3AF',
    textPrimary: '#1A1A1A',
    textSecondary: '#6B7280',
    warningBackground: '#FFF7E6',
    warningBorder: '#F59E0B',
    warningIcon: '#D97706',
  },
  highContrastDark: {
    accent: '#32D74B',
    accentSoft: 'rgba(50,215,75,0.24)',
    accentText: '#000000',
    background: '#112210',
    borderRadius: 12,
    dangerBackground: '#000000',
    dangerBorder: '#FF4D4D',
    dangerText: '#FF4D4D',
    error: '#FF4D4D',
    exploreBackground: '#112210',
    exploreMapBackground: '#000000',
    floatingSurface: '#000000',
    floatingSurfaceBorder: '#FFFFFF',
    floatingSurfaceStrong: '#000000',
    inputBackground: '#000000',
    inputBorder: '#FFFFFF',
    loadingPillBackground: 'rgba(0,0,0,0.96)',
    mapStyle: 'dark',
    mapUserDot: '#2563EB',
    mapUserDotInner: '#FFFFFF',
    markerActiveBorder: '#FFFFFF',
    markerInactiveBackground: '#000000',
    markerInactiveBorder: '#FFFFFF',
    markerInactiveText: '#FFFFFF',
    menuSelectedBackground: '#052E16',
    navigationMode: 'dark',
    overlayScrim: 'rgba(0,0,0,0.9)',
    previewCardBackground: '#000000',
    previewCardBorder: '#FFFFFF',
    recenterButtonBackground: '#000000',
    recenterButtonIcon: '#FFFFFF',
    sheetHandle: '#FFFFFF',
    statusBarStyle: 'light',
    surface: '#000000',
    surfaceBorder: '#FFFFFF',
    switchTrackOff: '#4B5563',
    switchTrackOn: '#32D74B',
    tabBarBackground: '#000000',
    tabBarBorder: '#FFFFFF',
    tabBarInactive: '#D1D5DB',
    textMuted: '#D1D5DB',
    textPrimary: '#FFFFFF',
    textSecondary: '#FFFFFF',
    warningBackground: '#000000',
    warningBorder: '#FFFFFF',
    warningIcon: '#FFD60A',
  },
  highContrastLight: {
    accent: '#32D74B',
    accentSoft: 'rgba(50,215,75,0.22)',
    accentText: '#000000',
    background: '#FFFFFF',
    borderRadius: 12,
    dangerBackground: '#FFFFFF',
    dangerBorder: '#D92D20',
    dangerText: '#D92D20',
    error: '#D92D20',
    exploreBackground: '#FFFFFF',
    exploreMapBackground: '#F3F4F6',
    floatingSurface: '#FFFFFF',
    floatingSurfaceBorder: '#111827',
    floatingSurfaceStrong: '#FFFFFF',
    inputBackground: '#FFFFFF',
    inputBorder: '#111827',
    loadingPillBackground: 'rgba(255,255,255,0.98)',
    mapStyle: 'light',
    mapUserDot: '#2563EB',
    mapUserDotInner: '#FFFFFF',
    markerActiveBorder: '#111827',
    markerInactiveBackground: '#FFFFFF',
    markerInactiveBorder: '#111827',
    markerInactiveText: '#111827',
    menuSelectedBackground: '#DCFCE7',
    navigationMode: 'light',
    overlayScrim: 'rgba(0,0,0,0.82)',
    previewCardBackground: '#FFFFFF',
    previewCardBorder: '#111827',
    recenterButtonBackground: '#FFFFFF',
    recenterButtonIcon: '#111827',
    sheetHandle: '#111827',
    statusBarStyle: 'dark',
    surface: '#FFFFFF',
    surfaceBorder: '#111827',
    switchTrackOff: '#6B7280',
    switchTrackOn: '#32D74B',
    tabBarBackground: '#FFFFFF',
    tabBarBorder: '#111827',
    tabBarInactive: '#4B5563',
    textMuted: '#4B5563',
    textPrimary: '#111827',
    textSecondary: '#111827',
    warningBackground: '#FFFFFF',
    warningBorder: '#111827',
    warningIcon: '#B45309',
  },
};

export function getParklyTheme(preference: AppearancePreference): ParklyThemePalette {
  return PARKLY_THEMES[preference];
}

export function getParklyNavigationTheme(preference: AppearancePreference) {
  const theme = getParklyTheme(preference);
  const baseTheme = theme.navigationMode === 'dark' ? NavigationDarkTheme : NavigationDefaultTheme;

  return {
    ...baseTheme,
    dark: theme.navigationMode === 'dark',
    colors: {
      ...baseTheme.colors,
      background: theme.background,
      border: theme.tabBarBorder,
      card: theme.surface,
      notification: theme.accent,
      primary: theme.accent,
      text: theme.textPrimary,
    },
  };
}

export const ParklyTheme: ParklyThemePalette = { ...PARKLY_THEMES.dark };

export function applyParklyTheme(preference: AppearancePreference): ParklyThemePalette {
  Object.assign(ParklyTheme, getParklyTheme(preference));
  return ParklyTheme;
}
