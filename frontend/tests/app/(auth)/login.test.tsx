import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Platform } from 'react-native';
import { Provider } from 'react-redux';

import LoginScreen from '@/app/(auth)/login';
import { useDevice } from '@/hooks/use-device';
import { authReducer, type AuthState } from '@/store/slices/auth-slice';

const mockPush = jest.fn();
jest.mock('expo-router', () => ({
  useRouter: () => ({ replace: jest.fn(), push: mockPush }),
  useSegments: () => ['(auth)'],
}));

const mockSignIn = jest.fn();
const mockSignUp = jest.fn();
const mockSignInWithGoogle = jest.fn();
const mockTrackLogin = jest.fn();
jest.mock('@/services/auth', () => ({
  getAuthRepository: () => ({
    signIn: mockSignIn,
    signUp: mockSignUp,
    signInWithGoogle: mockSignInWithGoogle,
    signOut: jest.fn(),
  }),
}));

jest.mock('@/services/firebase/analytics', () => ({
  trackLogin: mockTrackLogin,
}));

jest.mock('@/services/firebase/utils', () => ({
  reportError: jest.fn(),
}));

jest.mock('@/hooks/use-device', () => ({
  useDevice: jest.fn(),
}));

const mockUseDevice = useDevice as jest.MockedFunction<typeof useDevice>;

function mockDevice(isTablet = false) {
  mockUseDevice.mockReturnValue({
    isLandscape: false,
    isLargeTablet: isTablet,
    isTablet,
    longestSide: isTablet ? 1180 : 844,
    screenHeight: isTablet ? 1180 : 844,
    screenWidth: isTablet ? 820 : 390,
    shortestSide: isTablet ? 820 : 390,
  });
}

function setPlatformOS(os: typeof Platform.OS): void {
  Object.defineProperty(Platform, 'OS', {
    configurable: true,
    value: os,
  });
}

function makeStore(preloadedAuth?: AuthState) {
  return configureStore({
    reducer: { auth: authReducer },
    preloadedState: preloadedAuth ? { auth: preloadedAuth } : undefined,
  });
}

function renderLogin(preloadedAuth?: AuthState) {
  const store = makeStore(preloadedAuth);
  const utils = render(
    <Provider store={store}>
      <LoginScreen />
    </Provider>,
  );
  return { ...utils, store };
}

const AUTH_ERROR_STATE: AuthState = {
  status: 'error',
  user: null,
  accessToken: null,
  refreshToken: null,
  profileModePreferences: {},
  error: { message: 'Email already exists' },
  isHydrated: true,
};

describe('LoginScreen — form validation', () => {
  beforeEach(() => {
    jest.useRealTimers();
    jest.clearAllMocks();
    mockDevice(false);
    setPlatformOS('ios');
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('renders the login screen', () => {
    renderLogin();
    expect(screen.getByTestId('auth-login-screen')).toBeTruthy();
    expect(screen.getByTestId('auth-submit-button')).toBeTruthy();
  });

  it('does not render a stale auth error from another auth screen', () => {
    renderLogin(AUTH_ERROR_STATE);
    expect(screen.queryByTestId('auth-error-message')).toBeNull();
  });

  it('shows email validation error when email is empty', async () => {
    renderLogin();
    fireEvent.press(screen.getByTestId('auth-submit-button'));
    await waitFor(() => {
      expect(screen.getByText('Enter a valid email address')).toBeTruthy();
    });
    expect(mockSignIn).not.toHaveBeenCalled();
  });

  it('shows password validation error when password is too short', async () => {
    renderLogin();
    fireEvent.changeText(screen.getByTestId('auth-email-input'), 'user@test.com');
    fireEvent.changeText(screen.getByTestId('auth-password-input'), '12');
    fireEvent.press(screen.getByTestId('auth-submit-button'));
    await waitFor(() => {
      expect(screen.getByText('Password must be at least 6 characters')).toBeTruthy();
    });
    expect(mockSignIn).not.toHaveBeenCalled();
  });

  it('does not submit with invalid email format', async () => {
    renderLogin();
    fireEvent.changeText(screen.getByTestId('auth-email-input'), 'not-an-email');
    fireEvent.changeText(screen.getByTestId('auth-password-input'), 'validpassword');
    fireEvent.press(screen.getByTestId('auth-submit-button'));
    await waitFor(() => {
      expect(screen.getByText('Enter a valid email address')).toBeTruthy();
    });
    expect(mockSignIn).not.toHaveBeenCalled();
  });

  it('dispatches signIn with valid credentials', async () => {
    mockSignIn.mockResolvedValueOnce({
      user: {
        id: '1',
        email: 'user@test.com',
        firstname: 'Test',
        lastname: 'User',
        role: 'normal_user',
      },
      accessToken: 'token',
      refreshToken: 'refresh',
    });
    const { store } = renderLogin();
    fireEvent.changeText(screen.getByTestId('auth-email-input'), 'user@test.com');
    fireEvent.changeText(screen.getByTestId('auth-password-input'), 'validpassword');
    fireEvent.press(screen.getByTestId('auth-submit-button'));
    await waitFor(() => {
      expect(store.getState().auth.status).toBe('authenticated');
    });
  });

  it('shows auth error message on failed login', async () => {
    mockSignIn.mockRejectedValueOnce(new Error('Invalid credentials'));
    renderLogin();
    fireEvent.changeText(screen.getByTestId('auth-email-input'), 'user@test.com');
    fireEvent.changeText(screen.getByTestId('auth-password-input'), 'wrongpassword');
    fireEvent.press(screen.getByTestId('auth-submit-button'));
    await waitFor(() => {
      expect(screen.getByTestId('auth-error-message')).toBeTruthy();
      expect(screen.getByText('Invalid credentials')).toBeTruthy();
    });
  });

  it('dismisses the visible auth error from the banner', async () => {
    mockSignIn.mockRejectedValueOnce(new Error('Invalid credentials'));
    renderLogin();
    fireEvent.changeText(screen.getByTestId('auth-email-input'), 'user@test.com');
    fireEvent.changeText(screen.getByTestId('auth-password-input'), 'wrongpassword');
    fireEvent.press(screen.getByTestId('auth-submit-button'));

    await waitFor(() => {
      expect(screen.getByText('Invalid credentials')).toBeTruthy();
    });

    fireEvent.press(screen.getByLabelText('Dismiss error'));

    await waitFor(() => {
      expect(screen.queryByTestId('auth-error-message')).toBeNull();
    });
  });

  it('toggles password visibility', () => {
    renderLogin();

    expect(screen.getByTestId('auth-password-input').props.secureTextEntry).toBe(true);

    fireEvent.press(screen.getByTestId('auth-password-visibility-toggle'));

    expect(screen.getByTestId('auth-password-input').props.secureTextEntry).toBe(false);
  });

  it('dispatches signInWithGoogle from Google button', async () => {
    mockSignInWithGoogle.mockResolvedValueOnce({
      user: {
        id: '1',
        email: 'user@test.com',
        firstname: 'Test',
        lastname: 'User',
        role: 'normal_user',
      },
      accessToken: 'token',
      refreshToken: 'refresh',
    });
    const { store } = renderLogin();

    fireEvent.press(screen.getByTestId('auth-google-button'));

    await waitFor(() => {
      expect(store.getState().auth.status).toBe('authenticated');
    });
    expect(mockSignInWithGoogle).toHaveBeenCalledTimes(1);
  });

  it('shows auth error when Google sign-in fails', async () => {
    mockSignInWithGoogle.mockRejectedValueOnce(new Error('Google OAuth is blocked'));
    renderLogin();

    fireEvent.press(screen.getByTestId('auth-google-button'));

    await waitFor(() => {
      expect(screen.getByTestId('auth-error-message')).toBeTruthy();
      expect(screen.getByText('Google OAuth is blocked')).toBeTruthy();
    });
  });

  it('clears the visible auth error before navigating to registration', async () => {
    mockSignIn.mockRejectedValueOnce(new Error('Invalid credentials'));
    const { store } = renderLogin();
    fireEvent.changeText(screen.getByTestId('auth-email-input'), 'user@test.com');
    fireEvent.changeText(screen.getByTestId('auth-password-input'), 'wrongpassword');
    fireEvent.press(screen.getByTestId('auth-submit-button'));

    await waitFor(() => {
      expect(screen.getByText('Invalid credentials')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('auth-sign-up'));

    await waitFor(() => {
      expect(screen.queryByTestId('auth-error-message')).toBeNull();
    });
    expect(store.getState().auth.error).toBeNull();
    expect(mockPush).toHaveBeenCalledWith('/(auth)/register');
  });

  it('renders the tablet layout and Android keyboard behavior', () => {
    mockDevice(true);
    setPlatformOS('android');

    renderLogin();

    expect(screen.getByTestId('auth-login-screen')).toBeTruthy();
    expect(screen.getByText('Continue with Google')).toBeTruthy();
  });
});
