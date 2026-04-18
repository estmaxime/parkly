import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import PersonalInformationScreen from '@/app/personal-information';
import { authReducer } from '@/store/slices/auth-slice';
import { themeReducer } from '@/store/slices/theme-slice';

const mockBack = jest.fn();
const mockGetUserProfile = jest.fn();
const mockUpdateUserProfileName = jest.fn();

jest.mock('expo-router', () => ({
  useRouter: () => ({ back: mockBack }),
}));

jest.mock('@/services/profile', () => ({
  getUserProfile: (...args: unknown[]) => mockGetUserProfile(...args),
  updateUserProfileName: (...args: unknown[]) => mockUpdateUserProfileName(...args),
}));

function makeStore() {
  return configureStore({
    reducer: { auth: authReducer, theme: themeReducer },
    preloadedState: {
      auth: {
        status: 'authenticated' as const,
        user: {
          id: 'mock-user-1',
          email: 'test@parkly.app',
          firstname: 'Alex',
          lastname: 'Rivera',
        },
        accessToken: 'mock-access-token',
        refreshToken: 'mock-refresh-token',
        profileModePreferences: {},
        error: null,
        isHydrated: true,
      },
      theme: {
        appearancePreference: 'dark' as const,
      },
    },
  });
}

function renderPersonalInformationScreen() {
  const store = makeStore();
  const utils = render(
    <Provider store={store}>
      <PersonalInformationScreen />
    </Provider>,
  );

  return { ...utils, store };
}

describe('PersonalInformationScreen', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockGetUserProfile.mockResolvedValue({
      id: 'mock-user-1',
      email: 'test@parkly.app',
      firstname: 'Alex',
      lastname: 'Rivera',
      role: 'parking_owner',
      avatarUrl: null,
      createdAt: '2023-04-21T08:30:00Z',
    });
  });

  it('loads and renders the profile form', async () => {
    renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
    });

    expect(screen.getByTestId('personal-information-lastname-input').props.value).toBe('Rivera');
    expect(screen.getByText('test@parkly.app')).toBeTruthy();
    expect(mockGetUserProfile).toHaveBeenCalledWith('mock-user-1');
  });

  it('saves the updated profile and returns to the previous screen', async () => {
    mockUpdateUserProfileName.mockResolvedValue({
      id: 'mock-user-1',
      email: 'test@parkly.app',
      firstname: 'Jordan',
      lastname: 'Miles',
      role: 'parking_owner',
      avatarUrl: null,
      createdAt: '2023-04-21T08:30:00Z',
    });

    const { store } = renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
    });

    fireEvent.changeText(screen.getByTestId('personal-information-firstname-input'), 'Jordan');
    fireEvent.changeText(screen.getByTestId('personal-information-lastname-input'), 'Miles');
    fireEvent.press(screen.getByTestId('personal-information-save-button'));

    await waitFor(() => {
      expect(mockUpdateUserProfileName).toHaveBeenCalledWith('mock-user-1', {
        firstname: 'Jordan',
        lastname: 'Miles',
      });
    });

    expect(store.getState().auth.user).toMatchObject({
      firstname: 'Jordan',
      lastname: 'Miles',
    });
    expect(mockBack).toHaveBeenCalledTimes(1);
  });

  it('shows a validation error when the first name is too short', async () => {
    renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
    });

    fireEvent.changeText(screen.getByTestId('personal-information-firstname-input'), 'J');
    fireEvent.press(screen.getByTestId('personal-information-save-button'));

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-error-message').props.children).toBe(
        'First name must be at least 2 characters',
      );
    });

    expect(mockUpdateUserProfileName).not.toHaveBeenCalled();
    expect(mockBack).not.toHaveBeenCalled();
  });

  it('shows a temporary message when change photo is pressed', async () => {
    renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
    });

    fireEvent.press(screen.getByTestId('personal-information-change-photo-button'));

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-error-message').props.children).toBe(
        'Photo uploads are not available yet.',
      );
    });
  });
});
