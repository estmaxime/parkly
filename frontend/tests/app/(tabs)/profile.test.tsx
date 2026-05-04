import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { StyleSheet } from 'react-native';
import { Provider } from 'react-redux';

import ProfileScreen from '@/app/(tabs)/profile';
import { useDevice } from '@/hooks/use-device';
import type { AuthUserRole } from '@/services/auth/types';
import { authReducer } from '@/store/slices/auth-slice';
import { themeReducer } from '@/store/slices/theme-slice';

jest.mock('expo-image', () => ({
  Image: 'Image',
}));

const mockPush = jest.fn();
const mockGetUserProfile = jest.fn();
const mockUpdateUserProfileRole = jest.fn();

jest.mock('expo-router', () => ({
  useRouter: () => ({ push: mockPush }),
}));

jest.mock('@/services/profile', () => ({
  getUserProfile: (...args: unknown[]) => mockGetUserProfile(...args),
  updateUserProfileRole: (...args: unknown[]) => mockUpdateUserProfileRole(...args),
}));

const mockSignOut = jest.fn();

jest.mock('@/services/auth', () => ({
  getAuthRepository: () => ({
    signIn: jest.fn(),
    signUp: jest.fn(),
    signInWithGoogle: jest.fn(),
    refresh: jest.fn(),
    signOut: mockSignOut,
  }),
}));

jest.mock('@/services/firebase/utils', () => ({
  reportError: jest.fn(),
}));

jest.mock('@/hooks/use-device', () => ({
  useDevice: jest.fn(),
}));

const mockUseDevice = useDevice as jest.MockedFunction<typeof useDevice>;

function makeStore(
  profileModePreferences: Record<string, 'driver' | 'owner'> = {},
  role: AuthUserRole = 'parking_owner',
) {
  return configureStore({
    reducer: { auth: authReducer, theme: themeReducer },
    preloadedState: {
      auth: {
        status: 'authenticated' as const,
        user: {
          id: 'mock-user-1',
          email: 'test@parkly.app',
          firstname: 'Test',
          lastname: 'User',
          role,
        },
        accessToken: 'mock-access-token',
        refreshToken: 'mock-refresh-token',
        profileModePreferences,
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

function renderProfileScreen(
  profileModePreferences?: Record<string, 'driver' | 'owner'>,
  role?: AuthUserRole,
) {
  const store = makeStore(profileModePreferences, role);
  const utils = render(
    <Provider store={store}>
      <ProfileScreen />
    </Provider>,
  );

  return { ...utils, store };
}

describe('ProfileScreen', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockUseDevice.mockReturnValue({
      isLandscape: false,
      isLargeTablet: false,
      isTablet: false,
      longestSide: 844,
      screenHeight: 844,
      screenWidth: 390,
      shortestSide: 390,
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
    mockUpdateUserProfileRole.mockImplementation(
      (_userId: unknown, input: { role: AuthUserRole }, currentProfile: Record<string, unknown>) =>
        Promise.resolve({
          ...currentProfile,
          role: input.role,
        }),
    );
  });

  it('loads and renders the fetched profile', async () => {
    renderProfileScreen();

    await waitFor(() => {
      expect(screen.getByTestId('profile-name').props.children).toBe('Alex Rivera');
    });

    expect(mockGetUserProfile).toHaveBeenCalledWith('mock-user-1');
    expect(screen.getByTestId('profile-owner-mode-switch').props.value).toBe(false);
    expect(
      StyleSheet.flatten(screen.getByTestId('profile-owner-mode-content').props.style),
    ).toEqual(
      expect.objectContaining({
        flex: 1,
        minWidth: 0,
      }),
    );
  });

  it('confirms before enabling owner mode and switches back directly to driver mode', async () => {
    renderProfileScreen();

    await waitFor(() => {
      expect(screen.getByTestId('profile-name').props.children).toBe('Alex Rivera');
      expect(screen.getByTestId('profile-owner-mode-switch').props.value).toBe(false);
    });

    fireEvent(screen.getByTestId('profile-owner-mode-switch'), 'valueChange', true);
    expect(screen.getByTestId('profile-owner-mode-modal')).toBeTruthy();
    expect(screen.getByTestId('profile-owner-mode-switch').props.value).toBe(false);

    fireEvent.press(screen.getByTestId('profile-owner-mode-modal-confirm-button'));

    await waitFor(() => {
      expect(screen.getByText('Owner')).toBeTruthy();
      expect(screen.getByTestId('profile-owner-mode-switch').props.value).toBe(true);
    });

    fireEvent(screen.getByTestId('profile-owner-mode-switch'), 'valueChange', false);

    await waitFor(() => {
      expect(screen.getByText('Driver')).toBeTruthy();
      expect(screen.queryByTestId('profile-owner-mode-modal')).toBeNull();
      expect(screen.getByTestId('profile-owner-mode-switch').props.value).toBe(false);
    });

    expect(mockUpdateUserProfileRole).toHaveBeenNthCalledWith(
      1,
      'mock-user-1',
      { role: 'parking_owner' },
      expect.objectContaining({ id: 'mock-user-1' }),
    );
    expect(mockUpdateUserProfileRole).toHaveBeenNthCalledWith(
      2,
      'mock-user-1',
      { role: 'normal_user' },
      expect.objectContaining({ id: 'mock-user-1' }),
    );
  });

  it('persists owner mode for driver accounts and updates the authenticated role', async () => {
    mockGetUserProfile.mockResolvedValue({
      id: 'mock-user-1',
      email: 'test@parkly.app',
      firstname: 'Alex',
      lastname: 'Rivera',
      role: 'normal_user',
      avatarUrl: null,
      createdAt: '2023-04-21T08:30:00Z',
    });
    const { store } = renderProfileScreen(undefined, 'normal_user');

    await waitFor(() => {
      expect(screen.getByTestId('profile-owner-mode-switch').props.value).toBe(false);
    });

    fireEvent(screen.getByTestId('profile-owner-mode-switch'), 'valueChange', true);
    fireEvent.press(screen.getByTestId('profile-owner-mode-modal-confirm-button'));

    await waitFor(() => {
      expect(store.getState().auth.user?.role).toBe('parking_owner');
      expect(store.getState().auth.profileModePreferences['mock-user-1']).toBe('owner');
      expect(screen.getByTestId('profile-owner-mode-switch').props.value).toBe(true);
    });

    expect(mockUpdateUserProfileRole).toHaveBeenCalledWith(
      'mock-user-1',
      { role: 'parking_owner' },
      expect.objectContaining({ role: 'normal_user' }),
    );
  });

  it('navigates to notification settings and opens the appearance modal', async () => {
    renderProfileScreen();

    await waitFor(() => {
      expect(screen.getByTestId('profile-name').props.children).toBe('Alex Rivera');
    });

    fireEvent.press(screen.getByTestId('profile-notifications-button'));
    expect(mockPush).toHaveBeenCalledWith('/notification-settings');

    fireEvent.press(screen.getByTestId('profile-appearance-button'));
    expect(screen.getByTestId('profile-appearance-modal')).toBeTruthy();
  });

  it('applies the selected appearance preference from the modal', async () => {
    const { store } = renderProfileScreen();

    await waitFor(() => {
      expect(screen.getByTestId('profile-name').props.children).toBe('Alex Rivera');
    });

    fireEvent.press(screen.getByTestId('profile-appearance-button'));
    fireEvent.press(screen.getByTestId('profile-appearance-option-light'));
    fireEvent.press(screen.getByTestId('profile-appearance-apply-button'));

    await waitFor(() => {
      expect(screen.queryByTestId('profile-appearance-modal')).toBeNull();
    });

    expect(store.getState().theme.appearancePreference).toBe('light');
  });

  it('navigates to the personal information route', async () => {
    renderProfileScreen();

    await waitFor(() => {
      expect(screen.getByTestId('profile-name').props.children).toBe('Alex Rivera');
    });

    fireEvent.press(screen.getByTestId('profile-personal-info-button'));
    expect(mockPush).toHaveBeenCalledWith('/personal-information');
  });

  it('signs the user out from the logout button', async () => {
    mockSignOut.mockResolvedValue(undefined);

    renderProfileScreen();

    await waitFor(() => {
      expect(screen.getByTestId('profile-name').props.children).toBe('Alex Rivera');
    });

    fireEvent.press(screen.getByTestId('profile-logout-button'));

    await waitFor(() => {
      expect(mockSignOut).toHaveBeenCalledTimes(1);
    });
  });

  it('restores owner mode when the stored preference is owner', async () => {
    renderProfileScreen({ 'mock-user-1': 'owner' });

    await waitFor(() => {
      expect(screen.getByTestId('profile-owner-mode-switch').props.value).toBe(true);
    });
  });

  it('renders the Figma admin profile layout for admin users', async () => {
    mockGetUserProfile.mockResolvedValueOnce({
      id: 'mock-user-1',
      email: 'test@parkly.app',
      firstname: 'Alex',
      lastname: 'Rivera',
      role: 'admin',
      avatarUrl: null,
      createdAt: '2023-04-21T08:30:00Z',
    });

    renderProfileScreen(undefined, 'admin');

    await waitFor(() => {
      expect(screen.getByTestId('profile-name').props.children).toBe('Alex Rivera');
    });

    expect(screen.getByTestId('profile-admin-hero')).toBeTruthy();
    expect(screen.getByText('Admin')).toBeTruthy();
    expect(screen.getByText('Member since 2023')).toBeTruthy();
    expect(screen.queryByTestId('profile-owner-mode-switch')).toBeNull();
    expect(screen.getByTestId('profile-personal-info-button')).toBeTruthy();
    expect(screen.getByTestId('profile-notifications-button')).toBeTruthy();
    expect(screen.getByTestId('profile-appearance-button')).toBeTruthy();
    expect(screen.getByTestId('profile-logout-button')).toBeTruthy();
  });

  it('uses a two-column content layout on wider tablets', async () => {
    mockUseDevice.mockReturnValue({
      isLandscape: true,
      isLargeTablet: true,
      isTablet: true,
      longestSide: 1194,
      screenHeight: 834,
      screenWidth: 1194,
      shortestSide: 834,
    });

    renderProfileScreen();

    await waitFor(() => {
      expect(screen.getByTestId('profile-name').props.children).toBe('Alex Rivera');
    });

    expect(screen.getByTestId('profile-tablet-columns').props.style).toEqual(
      expect.objectContaining({
        flexDirection: 'row',
      }),
    );
  });
});
