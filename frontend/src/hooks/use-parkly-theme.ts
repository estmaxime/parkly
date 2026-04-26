import { useMemo } from 'react';

import {
  applyParklyTheme,
  DEFAULT_APPEARANCE_PREFERENCE,
  getParklyNavigationTheme,
} from '@/constants/theme';
import { useAppSelector } from '@/store/hooks';

export function useParklyTheme() {
  const appearancePreference = useAppSelector(
    (state) => state.theme?.appearancePreference ?? DEFAULT_APPEARANCE_PREFERENCE,
  );

  const theme = useMemo(() => applyParklyTheme(appearancePreference), [appearancePreference]);
  const navigationTheme = useMemo(
    () => getParklyNavigationTheme(appearancePreference),
    [appearancePreference],
  );

  return {
    appearancePreference,
    navigationTheme,
    theme,
  };
}
