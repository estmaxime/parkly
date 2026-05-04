import { configureStore } from '@reduxjs/toolkit';
import { render, screen } from '@testing-library/react-native';
import React from 'react';
import { StyleSheet } from 'react-native';
import { Provider } from 'react-redux';

import FinishBookingScreen from '@/app/booking/finish';
import { type AppearancePreference, getParklyTheme } from '@/constants/theme';
import { themeReducer } from '@/store/slices/theme-slice';

const mockPush = jest.fn();
const mockReplace = jest.fn();

jest.mock('expo-router', () => ({
  Stack: {
    Screen: () => null,
  },
  useLocalSearchParams: () => ({
    addressShort: '123 Main St, New York',
    bookingId: 'booking-1',
    dateLabel: 'Friday, April 18',
    latitude: '40.7128',
    longitude: '-74.006',
    timeRange: '8:00 AM - 10:00 AM',
    title: 'Downtown Secure Spot',
  }),
  useRouter: () => ({
    push: mockPush,
    replace: mockReplace,
  }),
}));

jest.mock('@/utils/bookings', () => ({
  openParkingDirections: jest.fn(),
}));

function renderScreen(appearancePreference: AppearancePreference) {
  const store = configureStore({
    reducer: {
      theme: themeReducer,
    },
    preloadedState: {
      theme: {
        appearancePreference,
        hasCustomAppearancePreference: true,
      },
    },
  });

  return render(
    <Provider store={store}>
      <FinishBookingScreen />
    </Provider>,
  );
}

describe('FinishBookingScreen theming', () => {
  beforeEach(() => {
    jest.clearAllMocks();
  });

  it.each<AppearancePreference>(['light', 'highContrastDark', 'highContrastLight'])(
    'uses theme tokens for %s appearance',
    (appearancePreference) => {
      const theme = getParklyTheme(appearancePreference);

      renderScreen(appearancePreference);

      const screenStyle = StyleSheet.flatten(
        screen.getByTestId('finish-booking-screen').props.style,
      );
      const titleStyle = StyleSheet.flatten(
        screen.getByText('Booking waiting for approval').props.style,
      );
      const summaryCardStyle = StyleSheet.flatten(
        screen.getByTestId('finish-booking-summary-card').props.style,
      );
      const detailsButtonStyle = StyleSheet.flatten(
        screen.getByTestId('finish-booking-details-button').props.style,
      );
      const detailsTextStyle = StyleSheet.flatten(
        screen.getByText('View booking details').props.style,
      );
      const doneTextStyle = StyleSheet.flatten(screen.getByText('Done').props.style);

      expect(screenStyle?.backgroundColor).toBe(theme.background);
      expect(titleStyle?.color).toBe(theme.textPrimary);
      expect(summaryCardStyle?.backgroundColor).toBe(theme.surface);
      expect(summaryCardStyle?.borderColor).toBe(theme.surfaceBorder);
      expect(detailsButtonStyle?.backgroundColor).toBe(theme.inputBackground);
      expect(detailsButtonStyle?.borderColor).toBe(theme.surfaceBorder);
      expect(detailsTextStyle?.color).toBe(theme.textPrimary);
      expect(doneTextStyle?.color).toBe(theme.accent);
    },
  );
});
