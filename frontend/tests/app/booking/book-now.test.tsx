import { configureStore } from '@reduxjs/toolkit';
import { render, screen } from '@testing-library/react-native';
import React from 'react';
import { StyleSheet } from 'react-native';
import { Provider } from 'react-redux';

import BookNowScreen from '@/app/booking/book-now';
import { type AppearancePreference, getParklyTheme } from '@/constants/theme';
import { authReducer, type AuthState } from '@/store/slices/auth-slice';
import { themeReducer } from '@/store/slices/theme-slice';

const mockBack = jest.fn();
const mockReplace = jest.fn();
const mockUseParkingSpotDetail = jest.fn();
const mockCreateBooking = jest.fn();

jest.mock('expo-image', () => ({
  Image: 'Image',
}));

jest.mock('expo-router', () => ({
  Stack: {
    Screen: () => null,
  },
  useLocalSearchParams: () => ({
    parkingId: 'parking-1',
  }),
  useRouter: () => ({
    back: mockBack,
    replace: mockReplace,
  }),
}));

jest.mock('@/hooks/use-parking-spot-detail', () => ({
  useParkingSpotDetail: (...args: unknown[]) => mockUseParkingSpotDetail(...args),
}));

jest.mock('@/components/bookings/select-time-modal', () => ({
  SelectTimeModal: () => null,
}));

jest.mock('@/store/api/booking-api', () => ({
  bookingApi: {
    useCreateBookingMutation: () => [mockCreateBooking, { isLoading: false }],
    useGetBookingsByParkingIdQuery: () => ({ data: [] }),
  },
}));

jest.mock('@/store/api/parking-api', () => ({
  parkingApi: {
    endpoints: {
      getParkingPhotoDownloadUrl: {
        initiate: jest.fn(),
      },
    },
  },
}));

function makeAuthState(): AuthState {
  return {
    status: 'authenticated',
    user: {
      id: 'user-1',
      email: 'user@parkly.app',
      firstname: 'Test',
      lastname: 'User',
      role: 'normal_user',
    },
    accessToken: 'access-token',
    refreshToken: 'refresh-token',
    profileModePreferences: {},
    error: null,
    isHydrated: true,
  };
}

function renderScreen(appearancePreference: AppearancePreference) {
  const store = configureStore({
    reducer: {
      auth: authReducer,
      theme: themeReducer,
    },
    preloadedState: {
      auth: makeAuthState(),
      theme: {
        appearancePreference,
        hasCustomAppearancePreference: true,
      },
    },
  });

  return render(
    <Provider store={store}>
      <BookNowScreen />
    </Provider>,
  );
}

describe('BookNowScreen theming', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockUseParkingSpotDetail.mockReturnValue({
      detail: {
        id: 'parking-1',
        title: 'Downtown Secure Spot',
        addressShort: '123 Main St, New York',
        addressFull: '123 Main St, New York, NY',
        description: 'Secure parking near downtown.',
        latitude: 40.7128,
        longitude: -74.006,
        priceFrom: 15,
        pricingMode: 'per_hour',
        ratingAvg: 4.8,
        ratingCount: 12,
        distanceMeters: 0,
        photoUrls: ['https://cdn.parkly.test/parking.jpg'],
        owner: {
          id: 'owner-1',
          name: 'Owner',
          avatarUrl: null,
          photoId: null,
          isOnline: false,
          statusLabel: 'Parking host',
        },
        features: [],
        availabilityLabel: 'Available now',
      },
      errorMessage: null,
      isLoading: false,
      retry: jest.fn(),
    });
  });

  it.each<AppearancePreference>(['light', 'highContrastDark', 'highContrastLight'])(
    'uses theme tokens for %s appearance',
    (appearancePreference) => {
      const theme = getParklyTheme(appearancePreference);

      renderScreen(appearancePreference);

      const screenStyle = StyleSheet.flatten(screen.getByTestId('book-now-screen').props.style);
      const titleStyle = StyleSheet.flatten(screen.getByText('Book Now').props.style);
      const confirmStyle = StyleSheet.flatten(
        screen.getByTestId('book-now-confirm-button').props.style,
      );
      const timeButtonStyle = StyleSheet.flatten(
        screen.getByTestId('book-now-start-time-button').props.style,
      );
      const cancelTextStyle = StyleSheet.flatten(screen.getByText('Cancel').props.style);

      expect(screenStyle?.backgroundColor).toBe(theme.background);
      expect(titleStyle?.color).toBe(theme.textPrimary);
      expect(confirmStyle?.backgroundColor).toBe(theme.accent);
      expect(timeButtonStyle?.backgroundColor).toBe(theme.inputBackground);
      expect(timeButtonStyle?.borderColor).toBe(theme.inputBorder);
      expect(cancelTextStyle?.color).toBe(theme.textSecondary);
    },
  );
});
