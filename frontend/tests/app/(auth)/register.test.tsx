import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Platform } from 'react-native';
import { Provider } from 'react-redux';

import RegisterScreen from '@/app/(auth)/register';
import { useDevice } from '@/hooks/use-device';
import { authReducer, type AuthState } from '@/store/slices/auth-slice';

const mockPush = jest.fn();
const mockSignIn = jest.fn();
const mockSignUp = jest.fn();
const mockSignInWithGoogle = jest.fn();
const mockSignOut = jest.fn();
const mockTrackSignup = jest.fn();

jest.mock('expo-router', () => ({
  useRouter: () => ({ push: mockPush }),
}));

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

jest.mock('@/services/firebase/analytics', () => ({
  trackSignup: mockTrackSignup,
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

function renderRegister(preloadedAuth?: AuthState) {
  const store = makeStore(preloadedAuth);
  const utils = render(
    <Provider store={store}>
      <RegisterScreen />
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
  error: { message: 'Invalid credentials' },
  isHydrated: true,
};

describe('RegisterScreen — form validation', () => {
  beforeEach(() => {
    jest.useRealTimers();
    jest.clearAllMocks();
    mockDevice(false);
    setPlatformOS('ios');
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('renders the register screen', () => {
    renderRegister();
    expect(screen.getByTestId('auth-register-screen')).toBeTruthy();
    expect(screen.getByTestId('auth-register-submit-button')).toBeTruthy();
  });

  it('does not render a stale auth error from another auth screen', () => {
    renderRegister(AUTH_ERROR_STATE);
    expect(screen.queryByTestId('auth-register-error-message')).toBeNull();
  });

  it('shows validation errors on empty submission', async () => {
    renderRegister();
    fireEvent.press(screen.getByTestId('auth-register-submit-button'));

    await waitFor(() => {
      expect(screen.getByText('Full name must be at least 2 characters')).toBeTruthy();
      expect(screen.getByText('Enter a valid email address')).toBeTruthy();
    });
    expect(mockSignUp).not.toHaveBeenCalled();
  });

  it('shows mismatch error when passwords are different', async () => {
    renderRegister();

    fireEvent.changeText(screen.getByTestId('auth-register-full-name-input'), 'Test User');
    fireEvent.changeText(screen.getByTestId('auth-register-email-input'), 'user@test.com');
    fireEvent.changeText(screen.getByTestId('auth-register-password-input'), 'validpassword');
    fireEvent.changeText(
      screen.getByTestId('auth-register-confirm-password-input'),
      'otherpassword',
    );

    fireEvent.press(screen.getByTestId('auth-register-submit-button'));

    await waitFor(() => {
      expect(screen.getByText('Passwords do not match')).toBeTruthy();
    });
    expect(mockSignUp).not.toHaveBeenCalled();
  });

  it('dispatches signUp when form is valid', async () => {
    mockSignUp.mockResolvedValueOnce({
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
    const { store } = renderRegister();

    fireEvent.changeText(screen.getByTestId('auth-register-full-name-input'), 'Test User');
    fireEvent.changeText(screen.getByTestId('auth-register-email-input'), 'user@test.com');
    fireEvent.changeText(screen.getByTestId('auth-register-password-input'), 'validpassword');
    fireEvent.changeText(
      screen.getByTestId('auth-register-confirm-password-input'),
      'validpassword',
    );

    fireEvent.press(screen.getByTestId('auth-register-submit-button'));

    await waitFor(() => {
      expect(store.getState().auth.status).toBe('authenticated');
    });
    expect(mockSignUp).toHaveBeenCalledWith({
      firstname: 'Test',
      lastname: 'User',
      email: 'user@test.com',
      password: 'validpassword',
    });
  });

  it('splits a one-word full name without a last name', async () => {
    mockSignUp.mockResolvedValueOnce({
      user: {
        id: '1',
        email: 'madonna@test.com',
        firstname: 'Madonna',
        lastname: '',
        role: 'normal_user',
      },
      accessToken: 'token',
      refreshToken: 'refresh',
    });
    renderRegister();

    fireEvent.changeText(screen.getByTestId('auth-register-full-name-input'), 'Madonna');
    fireEvent.changeText(screen.getByTestId('auth-register-email-input'), 'madonna@test.com');
    fireEvent.changeText(screen.getByTestId('auth-register-password-input'), 'validpassword');
    fireEvent.changeText(
      screen.getByTestId('auth-register-confirm-password-input'),
      'validpassword',
    );

    fireEvent.press(screen.getByTestId('auth-register-submit-button'));

    await waitFor(() => {
      expect(mockSignUp).toHaveBeenCalledWith({
        firstname: 'Madonna',
        lastname: '',
        email: 'madonna@test.com',
        password: 'validpassword',
      });
    });
  });

  it('shows auth error message on failed registration', async () => {
    mockSignUp.mockRejectedValueOnce(new Error('Email already exists'));
    renderRegister();

    fireEvent.changeText(screen.getByTestId('auth-register-full-name-input'), 'Test User');
    fireEvent.changeText(screen.getByTestId('auth-register-email-input'), 'user@test.com');
    fireEvent.changeText(screen.getByTestId('auth-register-password-input'), 'validpassword');
    fireEvent.changeText(
      screen.getByTestId('auth-register-confirm-password-input'),
      'validpassword',
    );
    fireEvent.press(screen.getByTestId('auth-register-submit-button'));

    await waitFor(() => {
      expect(screen.getByTestId('auth-register-error-message')).toBeTruthy();
      expect(screen.getByText('Email already exists')).toBeTruthy();
    });
  });

  it('shows auth error when Google sign-up fails', async () => {
    mockSignInWithGoogle.mockRejectedValueOnce(new Error('Google OAuth is blocked'));
    renderRegister();

    fireEvent.press(screen.getByTestId('auth-register-google-button'));

    await waitFor(() => {
      expect(screen.getByTestId('auth-register-error-message')).toBeTruthy();
      expect(screen.getByText('Google OAuth is blocked')).toBeTruthy();
    });
  });

  it('dismisses a visible registration error from the banner', async () => {
    mockSignUp.mockRejectedValueOnce(new Error('Email already exists'));
    renderRegister();

    fireEvent.changeText(screen.getByTestId('auth-register-full-name-input'), 'Test User');
    fireEvent.changeText(screen.getByTestId('auth-register-email-input'), 'user@test.com');
    fireEvent.changeText(screen.getByTestId('auth-register-password-input'), 'validpassword');
    fireEvent.changeText(
      screen.getByTestId('auth-register-confirm-password-input'),
      'validpassword',
    );
    fireEvent.press(screen.getByTestId('auth-register-submit-button'));

    await waitFor(() => {
      expect(screen.getByText('Email already exists')).toBeTruthy();
    });

    fireEvent.press(screen.getByLabelText('Dismiss error'));

    await waitFor(() => {
      expect(screen.queryByTestId('auth-register-error-message')).toBeNull();
    });
  });

  it('toggles password and confirm password visibility', () => {
    renderRegister();

    expect(screen.getByTestId('auth-register-password-input').props.secureTextEntry).toBe(true);
    expect(screen.getByTestId('auth-register-confirm-password-input').props.secureTextEntry).toBe(
      true,
    );

    fireEvent.press(screen.getByTestId('auth-register-password-visibility-toggle'));
    fireEvent.press(screen.getByTestId('auth-register-confirm-password-visibility-toggle'));

    expect(screen.getByTestId('auth-register-password-input').props.secureTextEntry).toBe(false);
    expect(screen.getByTestId('auth-register-confirm-password-input').props.secureTextEntry).toBe(
      false,
    );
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
    const { store } = renderRegister();

    fireEvent.press(screen.getByTestId('auth-register-google-button'));

    await waitFor(() => {
      expect(store.getState().auth.status).toBe('authenticated');
    });
    expect(mockSignInWithGoogle).toHaveBeenCalledTimes(1);
  });

  it('clears the visible auth error before navigating to login', async () => {
    mockSignUp.mockRejectedValueOnce(new Error('Email already exists'));
    const { store } = renderRegister();

    fireEvent.changeText(screen.getByTestId('auth-register-full-name-input'), 'Test User');
    fireEvent.changeText(screen.getByTestId('auth-register-email-input'), 'user@test.com');
    fireEvent.changeText(screen.getByTestId('auth-register-password-input'), 'validpassword');
    fireEvent.changeText(
      screen.getByTestId('auth-register-confirm-password-input'),
      'validpassword',
    );
    fireEvent.press(screen.getByTestId('auth-register-submit-button'));

    await waitFor(() => {
      expect(screen.getByText('Email already exists')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('auth-go-login'));

    await waitFor(() => {
      expect(screen.queryByTestId('auth-register-error-message')).toBeNull();
    });
    expect(store.getState().auth.error).toBeNull();
    expect(mockPush).toHaveBeenCalledWith('/(auth)/login');
  });

  it('renders the tablet layout and Android keyboard behavior', () => {
    mockDevice(true);
    setPlatformOS('android');

    renderRegister();

    expect(screen.getByTestId('auth-register-screen')).toBeTruthy();
    expect(screen.getByText('Sign up with Google')).toBeTruthy();
  });
});
