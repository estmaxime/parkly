import { combineReducers } from '@reduxjs/toolkit';
import { persistReducer } from 'redux-persist';

import { baseApi } from './api/base-api';
import { authTransform, persistedStorage } from './persist';
import { authReducer } from './slices/auth-slice';
import { bookingReviewReducer } from './slices/booking-review-slice';
import { themeReducer } from './slices/theme-slice';

const authPersistConfig = {
  key: 'auth',
  storage: persistedStorage,
  whitelist: ['user', 'accessToken', 'refreshToken', 'profileModePreferences'],
  transforms: [authTransform],
};

const themePersistConfig = {
  key: 'theme',
  storage: persistedStorage,
  whitelist: ['appearancePreference', 'hasCustomAppearancePreference'],
};

const bookingReviewsPersistConfig = {
  key: 'bookingReviews',
  storage: persistedStorage,
  whitelist: ['reviewedBookingIdsByUser'],
};

export const rootReducer = combineReducers({
  auth: persistReducer(authPersistConfig, authReducer),
  bookingReviews: persistReducer(bookingReviewsPersistConfig, bookingReviewReducer),
  theme: persistReducer(themePersistConfig, themeReducer),
  [baseApi.reducerPath]: baseApi.reducer,
});
