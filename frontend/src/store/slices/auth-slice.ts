import { createAsyncThunk, createSlice } from '@reduxjs/toolkit';

import { getAuthRepository } from '@/services/auth';
import type { AuthUser, LoginInput, RegisterInput } from '@/services/auth/types';
import { reportError } from '@/services/firebase/utils';
import { normalizeError } from '@/utils/error';

export interface AuthState {
  status: 'idle' | 'loading' | 'authenticated' | 'error';
  user: AuthUser | null;
  accessToken: string | null;
  refreshToken: string | null;
  error: string | null;
  isHydrated: boolean;
}

const initialState: AuthState = {
  status: 'idle',
  user: null,
  accessToken: null,
  refreshToken: null,
  error: null,
  isHydrated: false,
};

export const signIn = createAsyncThunk(
  'auth/signIn',
  async (input: LoginInput, { rejectWithValue }) => {
    try {
      return await getAuthRepository().signIn(input);
    } catch (error) {
      reportError(error, 'signIn');
      return rejectWithValue(normalizeError(error).message);
    }
  },
);

export const signInWithGoogle = createAsyncThunk(
  'auth/signInWithGoogle',
  async (_, { rejectWithValue }) => {
    try {
      return await getAuthRepository().signInWithGoogle();
    } catch (error) {
      reportError(error, 'signInWithGoogle');
      return rejectWithValue(normalizeError(error).message);
    }
  },
);

export const signUp = createAsyncThunk(
  'auth/signUp',
  async (input: RegisterInput, { rejectWithValue }) => {
    try {
      return await getAuthRepository().signUp(input);
    } catch (error) {
      reportError(error, 'signUp');
      return rejectWithValue(normalizeError(error).message);
    }
  },
);

export const signOut = createAsyncThunk('auth/signOut', async () => {
  await getAuthRepository().signOut();
});

const authSlice = createSlice({
  name: 'auth',
  initialState,
  reducers: {
    setHydrated(state) {
      state.isHydrated = true;
    },
    clearError(state) {
      state.error = null;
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
        state.error = (action.payload as string) ?? 'Authentication failed';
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
        state.error = (action.payload as string) ?? 'Google sign in failed';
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
        state.error = (action.payload as string) ?? 'Registration failed';
      })
      .addCase(signOut.pending, (state) => {
        state.status = 'loading';
      })
      .addCase(signOut.fulfilled, () => ({
        ...initialState,
        isHydrated: true,
      }));
  },
});

export const { setHydrated, clearError } = authSlice.actions;
export const authReducer = authSlice.reducer;
