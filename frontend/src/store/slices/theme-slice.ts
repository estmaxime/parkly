import { createSlice, type PayloadAction } from '@reduxjs/toolkit';

import { type AppearancePreference, DEFAULT_APPEARANCE_PREFERENCE } from '@/constants/theme';

export interface ThemeState {
  appearancePreference: AppearancePreference;
  hasCustomAppearancePreference: boolean;
}

const initialState: ThemeState = {
  appearancePreference: DEFAULT_APPEARANCE_PREFERENCE,
  hasCustomAppearancePreference: false,
};

const resetToSystemAppearance = (state: ThemeState) => {
  state.appearancePreference = DEFAULT_APPEARANCE_PREFERENCE;
  state.hasCustomAppearancePreference = false;
};

const themeSlice = createSlice({
  name: 'theme',
  initialState,
  reducers: {
    setAppearancePreference(state, action: PayloadAction<AppearancePreference>) {
      state.appearancePreference = action.payload;
      state.hasCustomAppearancePreference = true;
    },
    resetAppearancePreference(state) {
      resetToSystemAppearance(state);
    },
  },
  extraReducers: (builder) => {
    builder
      .addCase('auth/signOut/fulfilled', resetToSystemAppearance)
      .addCase('auth/sessionExpired', resetToSystemAppearance);
  },
});

export const { resetAppearancePreference, setAppearancePreference } = themeSlice.actions;
export const themeReducer = themeSlice.reducer;
