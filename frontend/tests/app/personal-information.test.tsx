import { configureStore } from '@reduxjs/toolkit';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Platform } from 'react-native';
import { Provider } from 'react-redux';

import PersonalInformationScreen from '@/app/personal-information';
import { authReducer, type AuthState } from '@/store/slices/auth-slice';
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

const DEFAULT_AUTH_USER: NonNullable<AuthState['user']> = {
  id: 'mock-user-1',
  email: 'test@parkly.app',
  firstname: 'Alex',
  lastname: 'Rivera',
  role: 'parking_owner',
  avatarUrl: null,
};

const DEFAULT_PROFILE = {
  id: 'mock-user-1',
  email: 'test@parkly.app',
  firstname: 'Alex',
  lastname: 'Rivera',
  role: 'parking_owner' as const,
  avatarUrl: null,
  createdAt: '2023-04-21T08:30:00Z',
};

function makeStore(authUser: AuthState['user'] = DEFAULT_AUTH_USER) {
  return configureStore({
    reducer: { auth: authReducer, theme: themeReducer },
    preloadedState: {
      auth: {
        status: authUser ? ('authenticated' as const) : ('idle' as const),
        user: authUser,
        accessToken: authUser ? 'mock-access-token' : null,
        refreshToken: authUser ? 'mock-refresh-token' : null,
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

function renderPersonalInformationScreen(authUser: AuthState['user'] = DEFAULT_AUTH_USER) {
  const store = makeStore(authUser);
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

function createDeferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason?: unknown) => void;
  const promise = new Promise<T>((promiseResolve, promiseReject) => {
    resolve = promiseResolve;
    reject = promiseReject;
  });

  return { promise, reject, resolve };
}

function setPlatformOS(os: typeof Platform.OS): void {
  Object.defineProperty(Platform, 'OS', {
    configurable: true,
    value: os,
  });
}

describe('PersonalInformationScreen', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    setPlatformOS('ios');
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
    mockGetUserProfile.mockResolvedValue(DEFAULT_PROFILE);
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

  it('renders an unavailable state when no signed-in user is available', async () => {
    renderPersonalInformationScreen(null);

    await waitFor(() => {
      expect(screen.getByText('Personal information unavailable')).toBeTruthy();
      expect(screen.getByText('Sign in again to access your profile details.')).toBeTruthy();
    });
  });

  it('shows a load error while keeping the fallback auth profile editable', async () => {
    mockGetUserProfile.mockRejectedValueOnce(new Error('Profile offline'));

    renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-error-message')).toBeTruthy();
      expect(screen.getByText('Profile offline')).toBeTruthy();
    });
    expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
  });

  it('ignores a profile response that arrives after unmount', async () => {
    const deferred = createDeferred<typeof DEFAULT_PROFILE>();
    mockGetUserProfile.mockReturnValueOnce(deferred.promise);

    const { unmount } = renderPersonalInformationScreen();
    unmount();

    await act(async () => {
      deferred.resolve(DEFAULT_PROFILE);
      await deferred.promise;
    });

    expect(mockGetUserProfile).toHaveBeenCalledWith('mock-user-1');
  });

  it('ignores a profile load error that arrives after unmount', async () => {
    const deferred = createDeferred<typeof DEFAULT_PROFILE>();
    mockGetUserProfile.mockReturnValueOnce(deferred.promise);

    const { unmount } = renderPersonalInformationScreen();
    unmount();

    await act(async () => {
      deferred.reject(new Error('late profile failure'));
      await expect(deferred.promise).rejects.toThrow('late profile failure');
    });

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

  it('shows a validation error when the last name is too short', async () => {
    renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-lastname-input').props.value).toBe('Rivera');
    });

    fireEvent.changeText(screen.getByTestId('personal-information-lastname-input'), 'M');
    fireEvent.press(screen.getByTestId('personal-information-save-button'));

    await waitFor(() => {
      expect(screen.getByText('Last name must be at least 2 characters')).toBeTruthy();
    });
    expect(mockUpdateUserProfileName).not.toHaveBeenCalled();
  });

  it('shows an error when saving the updated profile fails', async () => {
    mockUpdateUserProfileName.mockRejectedValueOnce(new Error('Save failed'));

    renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
    });

    fireEvent.changeText(screen.getByTestId('personal-information-firstname-input'), 'Jordan');
    fireEvent.press(screen.getByTestId('personal-information-save-button'));

    await waitFor(() => {
      expect(screen.getByText('Save failed')).toBeTruthy();
    });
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

  it('opens the picker from the secondary change photo action', async () => {
    renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
    });
    await waitForPhotoButtonReady();

    fireEvent.press(screen.getByText('Change photo'));

    await waitFor(() => {
      expect(mockLaunchImageLibraryAsync).toHaveBeenCalledTimes(1);
    });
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

  it('leaves the current avatar unchanged when photo picking is cancelled', async () => {
    mockLaunchImageLibraryAsync.mockResolvedValueOnce({ canceled: true, assets: [] });

    renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
    });
    await waitForPhotoButtonReady();

    fireEvent.press(screen.getByTestId('personal-information-change-photo-button'));

    await waitFor(() => {
      expect(mockLaunchImageLibraryAsync).toHaveBeenCalledTimes(1);
    });
    expect(screen.queryByTestId('personal-information-avatar-image')).toBeNull();
  });

  it('shows an error when the selected photo has no readable uri', async () => {
    mockLaunchImageLibraryAsync.mockResolvedValueOnce({
      canceled: false,
      assets: [{ fileName: 'avatar.png', mimeType: 'image/png' }],
    });

    renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
    });
    await waitForPhotoButtonReady();

    fireEvent.press(screen.getByTestId('personal-information-change-photo-button'));

    await waitFor(() => {
      expect(screen.getByText('Selected photo could not be read.')).toBeTruthy();
    });
  });

  it('shows an error when the photo picker throws', async () => {
    mockLaunchImageLibraryAsync.mockRejectedValueOnce(new Error('Picker failed'));

    renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
    });
    await waitForPhotoButtonReady();

    fireEvent.press(screen.getByTestId('personal-information-change-photo-button'));

    await waitFor(() => {
      expect(screen.getByText('Picker failed')).toBeTruthy();
    });
  });

  it('ignores duplicate photo picker requests while one is in progress', async () => {
    const permission = createDeferred<{ granted: boolean }>();
    mockRequestMediaLibraryPermissionsAsync.mockReturnValueOnce(permission.promise);

    renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
    });
    await waitForPhotoButtonReady();

    fireEvent.press(screen.getByTestId('personal-information-change-photo-button'));

    await waitFor(() => {
      expect(screen.getByText('Choosing...')).toBeTruthy();
    });

    fireEvent.press(screen.getByText('Choosing...'));

    await act(async () => {
      permission.resolve({ granted: false });
      await permission.promise;
    });

    expect(mockRequestMediaLibraryPermissionsAsync).toHaveBeenCalledTimes(1);
  });

  it('renders the form with Android keyboard behavior', async () => {
    setPlatformOS('android');

    renderPersonalInformationScreen();

    await waitFor(() => {
      expect(screen.getByTestId('personal-information-firstname-input').props.value).toBe('Alex');
    });
  });
});
