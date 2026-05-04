import { createAsyncThunk, createSlice, type PayloadAction } from '@reduxjs/toolkit';

import { getAuthRepository } from '@/services/auth';
import type { AuthUser, LoginInput, RegisterInput } from '@/services/auth/types';
import { reportError } from '@/services/firebase/utils';
import { sessionExpired, sessionRefreshed } from '@/store/actions/auth-session-actions';
import type { RootState } from '@/store/store';
import { type NormalizedError, normalizeError } from '@/utils/error';

export type ProfileModePreference = 'driver' | 'owner';

export interface AuthState {
  status: 'idle' | 'loading' | 'authenticated' | 'error';
  user: AuthUser | null;
  accessToken: string | null;
  refreshToken: string | null;
  profileModePreferences: Record<string, ProfileModePreference>;
  error: NormalizedError | null;
  isHydrated: boolean;
}

const initialState: AuthState = {
  status: 'idle',
  user: null,
  accessToken: null,
  refreshToken: null,
  profileModePreferences: {},
  error: null,
  isHydrated: false,
};

function clearSession(state: AuthState) {
  state.user = null;
  state.accessToken = null;
  state.refreshToken = null;
}

export const signIn = createAsyncThunk(
  'auth/signIn',
  async (input: LoginInput, { rejectWithValue }) => {
    try {
      return await getAuthRepository().signIn(input);
    } catch (error) {
      reportError('auth/signIn', error);
      return rejectWithValue(normalizeError(error, 'Authentication failed'));
    }
  },
);

export const signInWithGoogle = createAsyncThunk(
  'auth/signInWithGoogle',
  async (_, { rejectWithValue }) => {
    try {
      return await getAuthRepository().signInWithGoogle();
    } catch (error) {
      reportError('auth/signInWithGoogle', error);
      return rejectWithValue(normalizeError(error, 'Google sign in failed'));
    }
  },
);

export const signUp = createAsyncThunk(
  'auth/signUp',
  async (input: RegisterInput, { rejectWithValue }) => {
    try {
      return await getAuthRepository().signUp(input);
    } catch (error) {
      reportError('auth/signUp', error);
      return rejectWithValue(normalizeError(error, 'Registration failed'));
    }
  },
);

export const signOut = createAsyncThunk(
  'auth/signOut',
  async (_, { getState, rejectWithValue }) => {
    try {
      const state = getState() as RootState;
      await getAuthRepository().signOut({ refreshToken: state.auth?.refreshToken });
    } catch (error) {
      reportError('auth/signOut', error);
      return rejectWithValue(normalizeError(error, 'Sign out failed'));
    }
  },
);

function normalizeRejectedPayload(payload: unknown, fallback: string): NormalizedError {
  return normalizeError(payload, fallback);
}

const authSlice = createSlice({
  name: 'auth',
  initialState,
  reducers: {
    setHydrated(state) {
      state.isHydrated = true;
    },
    clearError(state) {
      state.error = null;
      if (state.status === 'error') {
        state.status = state.accessToken ? 'authenticated' : 'idle';
      }
    },
    updateCurrentUser(state, action: PayloadAction<Partial<AuthUser>>) {
      if (!state.user) {
        return;
      }

      state.user = {
        ...state.user,
        ...action.payload,
      };
    },
    setProfileModePreference(
      state,
      action: PayloadAction<{ mode: ProfileModePreference; userId: string }>,
    ) {
      state.profileModePreferences[action.payload.userId] = action.payload.mode;
    },
  },
  extraReducers: (builder) => {
    builder
      .addCase(signIn.pending, (state) => {
        state.status = 'loading';
        state.error = null;
      })
      .addCase(signIn.fulfilled, (state, action) => {
        state.status = 'authenticated';
        state.user = action.payload.user;
        state.accessToken = action.payload.accessToken;
        state.refreshToken = action.payload.refreshToken;
        state.error = null;
      })
      .addCase(signIn.rejected, (state, action) => {
        state.status = 'error';
        clearSession(state);
        state.error = normalizeRejectedPayload(action.payload, 'Authentication failed');
      })
      .addCase(signInWithGoogle.pending, (state) => {
        state.status = 'loading';
        state.error = null;
      })
      .addCase(signInWithGoogle.fulfilled, (state, action) => {
        state.status = 'authenticated';
        state.user = action.payload.user;
        state.accessToken = action.payload.accessToken;
        state.refreshToken = action.payload.refreshToken;
        state.error = null;
      })
      .addCase(signInWithGoogle.rejected, (state, action) => {
        state.status = 'error';
        clearSession(state);
        state.error = normalizeRejectedPayload(action.payload, 'Google sign in failed');
      })
      .addCase(signUp.pending, (state) => {
        state.status = 'loading';
        state.error = null;
      })
      .addCase(signUp.fulfilled, (state, action) => {
        state.status = 'authenticated';
        state.user = action.payload.user;
        state.accessToken = action.payload.accessToken;
        state.refreshToken = action.payload.refreshToken;
        state.error = null;
      })
      .addCase(signUp.rejected, (state, action) => {
        state.status = 'error';
        clearSession(state);
        state.error = normalizeRejectedPayload(action.payload, 'Registration failed');
      })
      .addCase(signOut.pending, (state) => {
        state.status = 'loading';
      })
      .addCase(signOut.fulfilled, (state) => ({
        ...initialState,
        profileModePreferences: state.profileModePreferences,
        isHydrated: true,
      }))
      .addCase(signOut.rejected, (state, action) => {
        state.status = state.accessToken ? 'authenticated' : 'error';
        state.error = normalizeRejectedPayload(action.payload, 'Sign out failed');
      })
      .addCase(sessionRefreshed, (state, action) => {
        state.status = 'authenticated';
        state.user = action.payload.user;
        state.accessToken = action.payload.accessToken;
        state.refreshToken = action.payload.refreshToken;
        state.error = null;
      })
      .addCase(sessionExpired, (state) => ({
        ...initialState,
        profileModePreferences: state.profileModePreferences,
        isHydrated: true,
      }));
  },
});

export const { setHydrated, clearError, updateCurrentUser, setProfileModePreference } =
  authSlice.actions;
export const authReducer = authSlice.reducer;
