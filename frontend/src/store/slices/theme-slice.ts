import { createSlice, type PayloadAction } from '@reduxjs/toolkit';

import { type AppearancePreference, DEFAULT_APPEARANCE_PREFERENCE } from '@/constants/theme';

export interface ThemeState {
  appearancePreference: AppearancePreference;
}

const initialState: ThemeState = {
  appearancePreference: DEFAULT_APPEARANCE_PREFERENCE,
};

const themeSlice = createSlice({
  name: 'theme',
  initialState,
  reducers: {
    setAppearancePreference(state, action: PayloadAction<AppearancePreference>) {
      state.appearancePreference = action.payload;
    },
  },
});

export const { setAppearancePreference } = themeSlice.actions;
export const themeReducer = themeSlice.reducer;
