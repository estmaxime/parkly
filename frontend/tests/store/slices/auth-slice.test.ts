import { configureStore } from '@reduxjs/toolkit';

import { sessionExpired, sessionRefreshed } from '@/store/actions/auth-session-actions';
import type { AuthState } from '@/store/slices/auth-slice';
import {
  authReducer,
  clearError,
  setHydrated,
  setProfileModePreference,
  signIn,
  signInWithGoogle,
  signOut,
  signUp,
  updateCurrentUser,
} from '@/store/slices/auth-slice';

const mockSignIn = jest.fn();
const mockSignUp = jest.fn();
const mockSignInWithGoogle = jest.fn();
const mockSignOut = jest.fn();
const mockReportError = jest.fn();

jest.mock('@/services/auth', () => ({
  getAuthRepository: () => ({
    signIn: mockSignIn,
    signUp: mockSignUp,
    signInWithGoogle: mockSignInWithGoogle,
    signOut: mockSignOut,
  }),
}));

jest.mock('@/services/firebase/utils', () => ({
  reportError: (...args: unknown[]) => mockReportError(...args),
}));

function makeStore() {
  return configureStore({ reducer: { auth: authReducer } });
}

const MOCK_SESSION = {
  user: {
    id: '1',
    email: 'test@parkly.app',
    firstname: 'Test',
    lastname: 'User',
    role: 'normal_user' as const,
  },
  accessToken: 'access-token',
  refreshToken: 'refresh-token',
};

describe('authSlice — reducer transitions', () => {
  it('starts in the idle state', () => {
    const store = makeStore();
    const state = store.getState().auth;
    expect(state.status).toBe('idle');
    expect(state.user).toBeNull();
    expect(state.isHydrated).toBe(false);
  });

  it('setHydrated sets isHydrated to true', () => {
    const store = makeStore();
    store.dispatch(setHydrated());
    expect(store.getState().auth.isHydrated).toBe(true);
  });

  it('clearError nulls the error field and returns unauthenticated errors to idle', () => {
    const stateWithError: AuthState = {
      status: 'error',
      user: null,
      accessToken: null,
      refreshToken: null,
      profileModePreferences: {},
      error: { message: 'Something failed' },
      isHydrated: true,
    };
    const next = authReducer(stateWithError, clearError());
    expect(next.error).toBeNull();
    expect(next.status).toBe('idle');
  });

  it('clearError keeps authenticated sessions authenticated', () => {
    const stateWithError: AuthState = {
      status: 'error',
      user: MOCK_SESSION.user,
      accessToken: 'access-token',
      refreshToken: 'refresh-token',
      profileModePreferences: {},
      error: { message: 'Sign out failed' },
      isHydrated: true,
    };
    const next = authReducer(stateWithError, clearError());
    expect(next.error).toBeNull();
    expect(next.status).toBe('authenticated');
  });

  it('clearError leaves non-error status unchanged', () => {
    const state: AuthState = {
      status: 'authenticated',
      user: MOCK_SESSION.user,
      accessToken: 'access-token',
      refreshToken: 'refresh-token',
      profileModePreferences: {},
      error: { message: 'Dismissed' },
      isHydrated: true,
    };

    const next = authReducer(state, clearError());

    expect(next.error).toBeNull();
    expect(next.status).toBe('authenticated');
  });

  it('signIn.pending clears the previous error', () => {
    const state = authReducer(
      {
        status: 'error',
        user: null,
        accessToken: null,
        refreshToken: null,
        profileModePreferences: {},
        error: { message: 'old' },
        isHydrated: true,
      },
      signIn.pending('', { email: '', password: '' }),
    );
    expect(state.status).toBe('loading');
    expect(state.error).toBeNull();
  });

  it('signIn.fulfilled stores the session', () => {
    const state = authReducer(
      {
        status: 'loading',
        user: null,
        accessToken: null,
        refreshToken: null,
        profileModePreferences: {},
        error: null,
        isHydrated: true,
      },
      signIn.fulfilled(MOCK_SESSION, '', { email: 'test@parkly.app', password: 'secret' }),
    );
    expect(state.status).toBe('authenticated');
    expect(state.user).toEqual(MOCK_SESSION.user);
    expect(state.accessToken).toBe('access-token');
    expect(state.refreshToken).toBe('refresh-token');
  });

  it('signIn.rejected clears the stale session and stores a normalized error', () => {
    const state = authReducer(
      {
        status: 'loading',
        user: MOCK_SESSION.user,
        accessToken: 'stale-access-token',
        refreshToken: 'stale-refresh-token',
        profileModePreferences: {},
        error: null,
        isHydrated: true,
      },
      signIn.rejected(null, '', { email: '', password: '' }, { message: 'Invalid credentials' }),
    );
    expect(state.status).toBe('error');
    expect(state.error?.message).toBe('Invalid credentials');
    expect(state.user).toBeNull();
    expect(state.accessToken).toBeNull();
    expect(state.refreshToken).toBeNull();
  });

  it('signInWithGoogle.rejected clears the stale session and stores a normalized error', () => {
    const state = authReducer(
      {
        status: 'loading',
        user: MOCK_SESSION.user,
        accessToken: 'stale-access-token',
        refreshToken: 'stale-refresh-token',
        profileModePreferences: {},
        error: null,
        isHydrated: true,
      },
      signInWithGoogle.rejected(null, '', undefined, { message: 'Google OAuth is blocked' }),
    );
    expect(state.status).toBe('error');
    expect(state.error?.message).toBe('Google OAuth is blocked');
    expect(state.user).toBeNull();
    expect(state.accessToken).toBeNull();
    expect(state.refreshToken).toBeNull();
  });

  it('signUp.rejected clears the stale session and stores a normalized error', () => {
    const state = authReducer(
      {
        status: 'loading',
        user: MOCK_SESSION.user,
        accessToken: 'stale-access-token',
        refreshToken: 'stale-refresh-token',
        profileModePreferences: {},
        error: null,
        isHydrated: true,
      },
      signUp.rejected(
        null,
        '',
        { firstname: 'Test', lastname: 'User', email: 'test@parkly.app', password: 'secret123' },
        { message: 'Email already exists' },
      ),
    );
    expect(state.status).toBe('error');
    expect(state.error?.message).toBe('Email already exists');
    expect(state.user).toBeNull();
    expect(state.accessToken).toBeNull();
    expect(state.refreshToken).toBeNull();
  });

  it('signOut.fulfilled resets to the initial state but preserves hydration and preferences', () => {
    const authenticatedState: AuthState = {
      status: 'authenticated',
      user: MOCK_SESSION.user,
      accessToken: 'access-token',
      refreshToken: 'refresh-token',
      profileModePreferences: {
        '1': 'owner',
      },
      error: null,
      isHydrated: true,
    };
    const state = authReducer(authenticatedState, signOut.fulfilled(undefined, ''));
    expect(state.status).toBe('idle');
    expect(state.user).toBeNull();
    expect(state.accessToken).toBeNull();
    expect(state.refreshToken).toBeNull();
    expect(state.isHydrated).toBe(true);
    expect(state.profileModePreferences).toEqual({ '1': 'owner' });
  });

  it('setProfileModePreference stores the selected mode per user', () => {
    const state = authReducer(
      {
        status: 'authenticated',
        user: MOCK_SESSION.user,
        accessToken: 'access-token',
        refreshToken: 'refresh-token',
        profileModePreferences: {},
        error: null,
        isHydrated: true,
      },
      setProfileModePreference({ userId: '1', mode: 'owner' }),
    );

    expect(state.profileModePreferences).toEqual({ '1': 'owner' });
  });

  it('ignores profile updates when there is no current user', () => {
    const state = authReducer(
      {
        status: 'idle',
        user: null,
        accessToken: null,
        refreshToken: null,
        profileModePreferences: {},
        error: null,
        isHydrated: true,
      },
      updateCurrentUser({ firstname: 'Ignored' }),
    );

    expect(state.user).toBeNull();
  });

  it('updates the current user when present', () => {
    const state = authReducer(
      {
        status: 'authenticated',
        user: MOCK_SESSION.user,
        accessToken: 'access-token',
        refreshToken: 'refresh-token',
        profileModePreferences: {},
        error: null,
        isHydrated: true,
      },
      updateCurrentUser({ firstname: 'Updated' }),
    );

    expect(state.user?.firstname).toBe('Updated');
  });

  it('sessionRefreshed updates tokens and keeps the user authenticated', () => {
    const refreshedSession = {
      ...MOCK_SESSION,
      accessToken: 'new-access-token',
      refreshToken: 'new-refresh-token',
    };

    const state = authReducer(
      {
        status: 'authenticated',
        user: MOCK_SESSION.user,
        accessToken: 'old-access-token',
        refreshToken: 'old-refresh-token',
        profileModePreferences: {},
        error: { message: 'invalid or expired token' },
        isHydrated: true,
      },
      sessionRefreshed(refreshedSession),
    );

    expect(state.status).toBe('authenticated');
    expect(state.accessToken).toBe('new-access-token');
    expect(state.refreshToken).toBe('new-refresh-token');
    expect(state.user).toEqual(MOCK_SESSION.user);
    expect(state.error).toBeNull();
  });

  it('sessionExpired clears the session while preserving profile mode preferences', () => {
    const state = authReducer(
      {
        status: 'authenticated',
        user: MOCK_SESSION.user,
        accessToken: 'old-access-token',
        refreshToken: 'old-refresh-token',
        profileModePreferences: {
          '1': 'owner',
        },
        error: null,
        isHydrated: true,
      },
      sessionExpired(),
    );

    expect(state.status).toBe('idle');
    expect(state.user).toBeNull();
    expect(state.accessToken).toBeNull();
    expect(state.refreshToken).toBeNull();
    expect(state.profileModePreferences).toEqual({ '1': 'owner' });
    expect(state.isHydrated).toBe(true);
  });
});

describe('authSlice — thunk integration', () => {
  beforeEach(() => {
    jest.clearAllMocks();
  });

  it('successful mock login authenticates the store', async () => {
    mockSignIn.mockResolvedValueOnce(MOCK_SESSION);
    const store = makeStore();
    await store.dispatch(signIn({ email: 'test@parkly.app', password: 'secret123' }));
    const { auth } = store.getState();
    expect(auth.status).toBe('authenticated');
    expect(auth.accessToken).toBe('access-token');
  });

  it('failed login reports and stores a normalized error', async () => {
    mockSignIn.mockRejectedValueOnce(new Error('Invalid credentials'));
    const store = makeStore();
    await store.dispatch(signIn({ email: 'bad@test.com', password: '123' }));
    const { auth } = store.getState();
    expect(auth.status).toBe('error');
    expect(auth.error?.message).toBe('Invalid credentials');
    expect(mockReportError).toHaveBeenCalledWith('auth/signIn', expect.any(Error));
  });

  it('successful Google sign-in authenticates the store', async () => {
    mockSignInWithGoogle.mockResolvedValueOnce(MOCK_SESSION);
    const store = makeStore();
    await store.dispatch(signInWithGoogle());
    const { auth } = store.getState();
    expect(auth.status).toBe('authenticated');
    expect(auth.accessToken).toBe('access-token');
  });

  it('failed Google sign-in reports and stores a normalized error', async () => {
    mockSignInWithGoogle.mockRejectedValueOnce(new Error('Google OAuth is blocked'));
    const store = makeStore();
    await store.dispatch(signInWithGoogle());
    const { auth } = store.getState();
    expect(auth.status).toBe('error');
    expect(auth.error?.message).toBe('Google OAuth is blocked');
    expect(mockReportError).toHaveBeenCalledWith('auth/signInWithGoogle', expect.any(Error));
  });

  it('successful mock registration authenticates the store', async () => {
    mockSignUp.mockResolvedValueOnce(MOCK_SESSION);
    const store = makeStore();
    await store.dispatch(
      signUp({
        firstname: 'Test',
        lastname: 'User',
        email: 'test@parkly.app',
        password: 'secret123',
      }),
    );
    const { auth } = store.getState();
    expect(auth.status).toBe('authenticated');
    expect(auth.accessToken).toBe('access-token');
  });

  it('failed registration reports and stores a normalized error', async () => {
    mockSignUp.mockRejectedValueOnce(new Error('Email already exists'));
    const store = makeStore();
    await store.dispatch(
      signUp({
        firstname: 'Test',
        lastname: 'User',
        email: 'test@parkly.app',
        password: 'secret123',
      }),
    );
    const { auth } = store.getState();
    expect(auth.status).toBe('error');
    expect(auth.error?.message).toBe('Email already exists');
    expect(mockReportError).toHaveBeenCalledWith('auth/signUp', expect.any(Error));
  });

  it('failed sign out reports and keeps an existing session authenticated', async () => {
    const error = new Error('Network failure');
    mockSignIn.mockResolvedValueOnce(MOCK_SESSION);
    mockSignOut.mockRejectedValueOnce(error);
    const store = makeStore();

    await store.dispatch(signIn({ email: 'test@parkly.app', password: 'secret123' }));
    await store.dispatch(signOut());

    const { auth } = store.getState();
    expect(auth.status).toBe('authenticated');
    expect(auth.error?.message).toBe('Network failure');
    expect(mockSignOut).toHaveBeenCalledWith({ refreshToken: 'refresh-token' });
    expect(mockReportError).toHaveBeenCalledWith('auth/signOut', error);
  });

  it('successful sign out passes the refresh token and clears auth state', async () => {
    mockSignIn.mockResolvedValueOnce(MOCK_SESSION);
    mockSignOut.mockResolvedValueOnce(undefined);
    const store = makeStore();

    await store.dispatch(signIn({ email: 'test@parkly.app', password: 'secret123' }));
    await store.dispatch(signOut());

    expect(mockSignOut).toHaveBeenCalledWith({ refreshToken: 'refresh-token' });
    expect(store.getState().auth.status).toBe('idle');
    expect(store.getState().auth.refreshToken).toBeNull();
  });

  it('failed sign out without a stored token leaves the store in error state', async () => {
    mockSignOut.mockRejectedValueOnce(new Error('Missing token'));
    const store = makeStore();

    await store.dispatch(signOut());

    const { auth } = store.getState();
    expect(auth.status).toBe('error');
    expect(auth.error?.message).toBe('Missing token');
    expect(mockSignOut).toHaveBeenCalledWith({ refreshToken: null });
  });
});
