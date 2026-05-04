import { useMemo } from 'react';
import { useColorScheme } from 'react-native';

import {
  type AppearancePreference,
  applyParklyTheme,
  DEFAULT_APPEARANCE_PREFERENCE,
  getParklyNavigationTheme,
} from '@/constants/theme';
import { useAppSelector } from '@/store/hooks';

function resolveSystemAppearance(systemColorScheme: 'dark' | 'light' | null | undefined) {
  return systemColorScheme === 'light' ? 'light' : DEFAULT_APPEARANCE_PREFERENCE;
}

export function useParklyTheme() {
  const systemColorScheme = useColorScheme();
  const appearancePreferenceFromStore = useAppSelector(
    (state) => state.theme?.appearancePreference ?? DEFAULT_APPEARANCE_PREFERENCE,
  );
  const hasCustomAppearancePreference = useAppSelector(
    (state) => state.theme?.hasCustomAppearancePreference ?? false,
  );

  const appearancePreference: AppearancePreference = hasCustomAppearancePreference
    ? appearancePreferenceFromStore
    : resolveSystemAppearance(systemColorScheme);

  const theme = useMemo(() => applyParklyTheme(appearancePreference), [appearancePreference]);
  const navigationTheme = useMemo(
    () => getParklyNavigationTheme(appearancePreference),
    [appearancePreference],
  );

  return {
    appearancePreference,
    hasCustomAppearancePreference,
    navigationTheme,
    theme,
  };
}
