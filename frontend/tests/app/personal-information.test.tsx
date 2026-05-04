import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import PersonalInformationScreen from '@/app/personal-information';
import { authReducer } from '@/store/slices/auth-slice';
import { themeReducer } from '@/store/slices/theme-slice';

const mockBack = jest.fn();
const mockGetUserProfile = jest.fn();
const mockLaunchImageLibraryAsync = jest.fn();
const mockRequestMediaLibraryPermissionsAsync = jest.fn();
const mockUpdateUserProfileAvatar = jest.fn();
const mockUpdateUserProfileName = jest.fn();

jest.mock('expo-image', () => ({
  Image: 'Image',
}));

jest.mock(
  'expo-image-picker',
  () => ({
    launchImageLibraryAsync: (...args: unknown[]) => mockLaunchImageLibraryAsync(...args),
    requestMediaLibraryPermissionsAsync: (...args: unknown[]) =>
      mockRequestMediaLibraryPermissionsAsync(...args),
  }),
  { virtual: true },
);

jest.mock('expo-router', () => ({
  useRouter: () => ({ back: mockBack }),
}));

jest.mock('@/services/profile', () => ({
  getUserProfile: (...args: unknown[]) => mockGetUserProfile(...args),
  updateUserProfileAvatar: (...args: unknown[]) => mockUpdateUserProfileAvatar(...args),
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
          role: 'parking_owner' as const,
          avatarUrl: null,
        },
        accessToken: 'mock-access-token',
        refreshToken: 'mock-refresh-token',
        profileModePreferences: {},
        error: null,
        isHydrated: true,
      },
      theme: {
        appearancePreference: 'dark' as const,
        hasCustomAppearancePreference: false,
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

async function waitForPhotoButtonReady(): Promise<void> {
  await waitFor(() => {
    expect(
      screen.getByTestId('personal-information-change-photo-button').props.accessibilityState
        ?.disabled,
    ).toBe(false);
  });
}

describe('PersonalInformationScreen', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockRequestMediaLibraryPermissionsAsync.mockResolvedValue({ granted: true });
    mockLaunchImageLibraryAsync.mockResolvedValue({
      canceled: false,
      assets: [
        {
          uri: 'file:///local/avatar.png',
          fileName: 'avatar.png',
          mimeType: 'image/png',
        },
      ],
    });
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
      expect(mockUpdateUserProfileName).toHaveBeenCalledWith(
        'mock-user-1',
        { firstname: 'Jordan', lastname: 'Miles' },
        {
          id: 'mock-user-1',
          email: 'test@parkly.app',
          firstname: 'Alex',
          lastname: 'Rivera',
          role: 'parking_owner',
          avatarUrl: null,
          createdAt: '2023-04-21T08:30:00Z',
        },
      );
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
      expect(screen.getByTestId('personal-information-error-message')).toBeTruthy();
      expect(screen.getByText('First name must be at least 2 characters')).toBeTruthy();
    });

    expect(mockUpdateUserProfileName).not.toHaveBeenCalled();
    expect(mockBack).not.toHaveBeenCalled();
  });

  it('previews a selected profile photo without saving it immediately', async () => {
    const { store } = renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
    });
    await waitForPhotoButtonReady();

    fireEvent.press(screen.getByTestId('personal-information-change-photo-button'));

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-avatar-image').props.source).toEqual({
        uri: 'file:///local/avatar.png',
      });
    });

    expect(mockUpdateUserProfileAvatar).not.toHaveBeenCalled();
    expect(store.getState().auth.user?.avatarUrl).toBeNull();
  });

  it('does not save a selected profile photo when going back without pressing Save', async () => {
    renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
    });
    await waitForPhotoButtonReady();

    fireEvent.press(screen.getByTestId('personal-information-change-photo-button'));

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-avatar-image').props.source).toEqual({
        uri: 'file:///local/avatar.png',
      });
    });

    fireEvent.press(screen.getByTestId('personal-information-back-button'));

    expect(mockUpdateUserProfileAvatar).not.toHaveBeenCalled();
    expect(mockUpdateUserProfileName).not.toHaveBeenCalled();
    expect(mockBack).toHaveBeenCalledTimes(1);
  });

  it('uploads a selected profile photo when Save is pressed', async () => {
    mockUpdateUserProfileName.mockResolvedValue({
      id: 'mock-user-1',
      email: 'test@parkly.app',
      firstname: 'Alex',
      lastname: 'Rivera',
      role: 'parking_owner',
      avatarUrl: null,
      createdAt: '2023-04-21T08:30:00Z',
    });
    mockUpdateUserProfileAvatar.mockResolvedValue({
      id: 'mock-user-1',
      email: 'test@parkly.app',
      firstname: 'Alex',
      lastname: 'Rivera',
      role: 'parking_owner',
      avatarUrl: 'https://cdn.parkly.test/avatar.png',
      createdAt: '2023-04-21T08:30:00Z',
    });

    const { store } = renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
    });
    await waitForPhotoButtonReady();

    fireEvent.press(screen.getByTestId('personal-information-change-photo-button'));

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-avatar-image').props.source).toEqual({
        uri: 'file:///local/avatar.png',
      });
    });

    fireEvent.press(screen.getByTestId('personal-information-save-button'));

    await waitFor(() => {
      expect(mockUpdateUserProfileAvatar).toHaveBeenCalledWith('mock-user-1', {
        uri: 'file:///local/avatar.png',
        name: 'avatar.png',
        type: 'image/png',
      });
    });

    expect(store.getState().auth.user?.avatarUrl).toBe('https://cdn.parkly.test/avatar.png');
    expect(mockBack).toHaveBeenCalledTimes(1);
  });

  it('shows an error when photo permission is denied', async () => {
    mockRequestMediaLibraryPermissionsAsync.mockResolvedValueOnce({ granted: false });

    renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
    });
    await waitForPhotoButtonReady();

    fireEvent.press(screen.getByTestId('personal-information-change-photo-button'));

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-error-message')).toBeTruthy();
      expect(
        screen.getByText('Photo library access is required to change your profile image.'),
      ).toBeTruthy();
    });

    expect(mockLaunchImageLibraryAsync).not.toHaveBeenCalled();
    expect(mockUpdateUserProfileAvatar).not.toHaveBeenCalled();
  });
});
