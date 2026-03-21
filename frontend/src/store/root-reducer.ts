import { combineReducers } from '@reduxjs/toolkit';
import { persistReducer } from 'redux-persist';

import { baseApi } from './api/base-api';
import { authTransform, secureStorage } from './persist';
import { authReducer } from './slices/auth-slice';

const authPersistConfig = {
  key: 'auth',
  storage: secureStorage,
  whitelist: ['user', 'accessToken', 'refreshToken'],
  transforms: [authTransform],
};

export const rootReducer = combineReducers({
  auth: persistReducer(authPersistConfig, authReducer),
  [baseApi.reducerPath]: baseApi.reducer,
});
