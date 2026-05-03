import { configureStore } from '@reduxjs/toolkit';

import { reportError } from '@/services/firebase/utils';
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
} from '@/store/slices/auth-slice';

const mockSignIn = jest.fn();
const mockSignUp = jest.fn();
const mockSignInWithGoogle = jest.fn();
const mockSignOut = jest.fn();
const mockReportError = jest.mocked(reportError);

jest.mock('@/services/auth', () => ({
  getAuthRepository: () => ({
    signIn: mockSignIn,
    signUp: mockSignUp,
    signInWithGoogle: mockSignInWithGoogle,
    signOut: mockSignOut,
  }),
}));

jest.mock('@/services/firebase/utils', () => ({
  reportError: jest.fn(),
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
      error: 'Something failed',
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
      error: 'Sign out failed',
      isHydrated: true,
    };
    const next = authReducer(stateWithError, clearError());
    expect(next.error).toBeNull();
    expect(next.status).toBe('authenticated');
  });

  it('signIn.pending → status loading, error cleared', () => {
    const state = authReducer(
      {
        status: 'error',
        user: null,
        accessToken: null,
        refreshToken: null,
        profileModePreferences: {},
        error: 'old',
        isHydrated: true,
      },
      signIn.pending('', { email: '', password: '' }),
    );
    expect(state.status).toBe('loading');
    expect(state.error).toBeNull();
  });

  it('signIn.fulfilled → status authenticated, session written', () => {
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

  it('signIn.rejected → status error, message stored', () => {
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
      signIn.rejected(null, '', { email: '', password: '' }, 'Invalid credentials'),
    );
    expect(state.status).toBe('error');
    expect(state.error).toBe('Invalid credentials');
    expect(state.user).toBeNull();
    expect(state.accessToken).toBeNull();
    expect(state.refreshToken).toBeNull();
  });

  it('signInWithGoogle.pending → status loading, error cleared', () => {
    const state = authReducer(
      {
        status: 'error',
        user: null,
        accessToken: null,
        refreshToken: null,
        profileModePreferences: {},
        error: 'old',
        isHydrated: true,
      },
      signInWithGoogle.pending('', undefined),
    );
    expect(state.status).toBe('loading');
    expect(state.error).toBeNull();
  });

  it('signInWithGoogle.fulfilled → status authenticated, session written', () => {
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
      signInWithGoogle.fulfilled(MOCK_SESSION, '', undefined),
    );
    expect(state.status).toBe('authenticated');
    expect(state.user).toEqual(MOCK_SESSION.user);
    expect(state.accessToken).toBe('access-token');
    expect(state.refreshToken).toBe('refresh-token');
  });

  it('signInWithGoogle.rejected → status error, message stored', () => {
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
      signInWithGoogle.rejected(null, '', undefined, 'Google OAuth is blocked'),
    );
    expect(state.status).toBe('error');
    expect(state.error).toBe('Google OAuth is blocked');
    expect(state.user).toBeNull();
    expect(state.accessToken).toBeNull();
    expect(state.refreshToken).toBeNull();
  });

  it('signUp.pending → status loading, error cleared', () => {
    const state = authReducer(
      {
        status: 'error',
        user: null,
        accessToken: null,
        refreshToken: null,
        profileModePreferences: {},
        error: 'old',
        isHydrated: true,
      },
      signUp.pending('', { firstname: 'Test', lastname: 'User', email: '', password: '' }),
    );
    expect(state.status).toBe('loading');
    expect(state.error).toBeNull();
  });

  it('signUp.fulfilled → status authenticated, session written', () => {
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
      signUp.fulfilled(MOCK_SESSION, '', {
        firstname: 'Test',
        lastname: 'User',
        email: 'test@parkly.app',
        password: 'secret123',
      }),
    );
    expect(state.status).toBe('authenticated');
    expect(state.user).toEqual(MOCK_SESSION.user);
    expect(state.accessToken).toBe('access-token');
    expect(state.refreshToken).toBe('refresh-token');
  });

  it('signUp.rejected → status error, message stored', () => {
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
        'Email already exists',
      ),
    );
    expect(state.status).toBe('error');
    expect(state.error).toBe('Email already exists');
    expect(state.user).toBeNull();
    expect(state.accessToken).toBeNull();
    expect(state.refreshToken).toBeNull();
  });

  it('signOut.fulfilled → resets to initial state (isHydrated stays true)', () => {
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
        error: 'invalid or expired token',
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

  it('successful mock login → authenticated state', async () => {
    mockSignIn.mockResolvedValueOnce(MOCK_SESSION);
    const store = makeStore();
    await store.dispatch(signIn({ email: 'test@parkly.app', password: 'secret123' }));
    const { auth } = store.getState();
    expect(auth.status).toBe('authenticated');
    expect(auth.accessToken).toBe('access-token');
  });

  it('failed login → error state with message', async () => {
    mockSignIn.mockRejectedValueOnce(new Error('Invalid credentials'));
    const store = makeStore();
    await store.dispatch(signIn({ email: 'bad@test.com', password: '123' }));
    const { auth } = store.getState();
    expect(auth.status).toBe('error');
    expect(auth.error).toBe('Invalid credentials');
    expect(mockReportError).not.toHaveBeenCalled();
  });

  it('successful Google sign-in → authenticated state', async () => {
    mockSignInWithGoogle.mockResolvedValueOnce(MOCK_SESSION);
    const store = makeStore();
    await store.dispatch(signInWithGoogle());
    const { auth } = store.getState();
    expect(auth.status).toBe('authenticated');
    expect(auth.accessToken).toBe('access-token');
  });

  it('failed Google sign-in → error state with message', async () => {
    mockSignInWithGoogle.mockRejectedValueOnce(new Error('Google OAuth is blocked'));
    const store = makeStore();
    await store.dispatch(signInWithGoogle());
    const { auth } = store.getState();
    expect(auth.status).toBe('error');
    expect(auth.error).toBe('Google OAuth is blocked');
    expect(mockReportError).not.toHaveBeenCalled();
  });

  it('successful mock registration → authenticated state', async () => {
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

  it('failed registration → error state with message', async () => {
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
    expect(auth.error).toBe('Email already exists');
    expect(mockReportError).not.toHaveBeenCalled();
  });

  it('failed sign out → reports app error', async () => {
    const error = new Error('Network failure');
    mockSignOut.mockRejectedValueOnce(error);
    const store = makeStore();
    await store.dispatch(signOut());
    expect(mockReportError).toHaveBeenCalledWith(error, 'signOut');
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
});
