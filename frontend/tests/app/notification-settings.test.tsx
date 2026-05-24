import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Linking } from 'react-native';
import { Provider } from 'react-redux';

import NotificationSettingsScreen from '@/app/notification-settings';
import { themeReducer } from '@/store/slices/theme-slice';

const mockBack = jest.fn();

jest.mock('expo-router', () => ({
  useRouter: () => ({ back: mockBack }),
}));

function renderNotificationSettingsScreen() {
  const store = configureStore({
    reducer: { theme: themeReducer },
    preloadedState: {
      theme: {
        appearancePreference: 'dark' as const,
        hasCustomAppearancePreference: false,
      },
    },
  });

  return render(
    <Provider store={store}>
      <NotificationSettingsScreen />
    </Provider>,
  );
}

describe('NotificationSettingsScreen', () => {
  beforeEach(() => {
    jest.useRealTimers();
    jest.clearAllMocks();
  });

  afterEach(() => {
    jest.restoreAllMocks();
    jest.useRealTimers();
  });

  it('renders the notification warning card', () => {
    renderNotificationSettingsScreen();

    expect(screen.getByTestId('notification-settings-screen')).toBeTruthy();
    expect(screen.getByTestId('notification-settings-warning-card')).toBeTruthy();
    expect(screen.getByText('System Notifications Disabled')).toBeTruthy();
    expect(screen.getByText('Open Settings')).toBeTruthy();
  });

  it('returns to the previous screen from the back button', () => {
    renderNotificationSettingsScreen();

    fireEvent.press(screen.getByTestId('notification-settings-back-button'));

    expect(mockBack).toHaveBeenCalledTimes(1);
  });

  it('opens the device settings from the CTA', async () => {
    const openSettingsSpy = jest.spyOn(Linking, 'openSettings').mockResolvedValueOnce(undefined);

    renderNotificationSettingsScreen();

    fireEvent.press(screen.getByTestId('notification-settings-open-settings-button'));

    await waitFor(() => {
      expect(openSettingsSpy).toHaveBeenCalledTimes(1);
    });
  });

  it('shows an error when opening device settings fails', async () => {
    jest.spyOn(Linking, 'openSettings').mockRejectedValueOnce(new Error('Blocked'));

    renderNotificationSettingsScreen();

    fireEvent.press(screen.getByTestId('notification-settings-open-settings-button'));

    await waitFor(() => {
      expect(screen.getByTestId('notification-settings-error-message')).toBeTruthy();
      expect(screen.getByText('Unable to open device settings right now.')).toBeTruthy();
    });
  });
});
