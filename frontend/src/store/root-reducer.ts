import { combineReducers } from '@reduxjs/toolkit';
import { persistReducer } from 'redux-persist';

import { baseApi } from './api/base-api';
import { authTransform, secureStorage } from './persist';
import { authReducer } from './slices/auth-slice';
import { themeReducer } from './slices/theme-slice';

const authPersistConfig = {
  key: 'auth',
  storage: secureStorage,
  whitelist: ['user', 'accessToken', 'refreshToken', 'profileModePreferences'],
  transforms: [authTransform],
};

const themePersistConfig = {
  key: 'theme',
  storage: secureStorage,
  whitelist: ['appearancePreference'],
};

export const rootReducer = combineReducers({
  auth: persistReducer(authPersistConfig, authReducer),
  theme: persistReducer(themePersistConfig, themeReducer),
  [baseApi.reducerPath]: baseApi.reducer,
});
