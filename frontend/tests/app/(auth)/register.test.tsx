import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import RegisterScreen from '@/app/(auth)/register';
import { authReducer } from '@/store/slices/auth-slice';

const mockPush = jest.fn();
const mockSignIn = jest.fn();
const mockSignUp = jest.fn();
const mockSignInWithGoogle = jest.fn();
const mockSignOut = jest.fn();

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

function makeStore() {
  return configureStore({ reducer: { auth: authReducer } });
}

function renderRegister() {
  const store = makeStore();
  const utils = render(
    <Provider store={store}>
      <RegisterScreen />
    </Provider>,
  );
  return { ...utils, store };
}

describe('RegisterScreen — form validation', () => {
  beforeEach(() => {
    jest.clearAllMocks();
  });

  it('renders the register screen', () => {
    renderRegister();
    expect(screen.getByTestId('auth-register-screen')).toBeTruthy();
    expect(screen.getByTestId('auth-register-submit-button')).toBeTruthy();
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
});
