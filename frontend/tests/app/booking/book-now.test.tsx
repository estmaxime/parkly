import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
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
const mockCancelBooking = jest.fn();
const mockDeleteBooking = jest.fn();
const mockStartCheckout = jest.fn();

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

jest.mock('@/hooks/use-stripe-checkout', () => ({
  useStripeCheckout: () => ({
    isProcessing: false,
    errorMessage: null,
    startCheckout: mockStartCheckout,
    reset: jest.fn(),
  }),
}));

jest.mock('@/components/bookings/select-time-modal', () => ({
  SelectTimeModal: () => null,
}));

jest.mock('@/store/api/booking-api', () => ({
  bookingApi: {
    useCancelBookingMutation: () => [mockCancelBooking, { isLoading: false }],
    useCreateBookingMutation: () => [mockCreateBooking, { isLoading: false }],
    useDeleteBookingMutation: () => [mockDeleteBooking, { isLoading: false }],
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
    mockCreateBooking.mockReturnValue({
      unwrap: jest.fn().mockResolvedValue({
        id: 'booking-1',
        parking_id: 'parking-1',
        review_id: null,
        has_user_review: false,
        user_id: 'user-1',
        status: 'pending',
        start_time: '2026-05-14T10:00:00.000Z',
        end_time: '2026-05-14T12:00:00.000Z',
        total_price: 30,
        created_at: '2026-05-14T07:00:00.000Z',
        updated_at: '2026-05-14T07:00:00.000Z',
      }),
    });
    mockCancelBooking.mockReturnValue({
      unwrap: jest.fn().mockResolvedValue(undefined),
    });
    mockDeleteBooking.mockReturnValue({
      unwrap: jest.fn().mockResolvedValue(undefined),
    });
    mockStartCheckout.mockResolvedValue({ paymentId: 'payment-1', status: 'paid' });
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

  afterEach(() => {
    jest.useRealTimers();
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

  it('rolls back the created booking when checkout is not completed', async () => {
    jest.useFakeTimers();
    jest.setSystemTime(new Date('2026-05-14T05:00:00.000Z'));
    mockStartCheckout.mockResolvedValueOnce(null);

    renderScreen('light');

    fireEvent.press(screen.getByTestId('book-now-confirm-button'));

    await waitFor(() => {
      expect(mockCancelBooking).toHaveBeenCalledWith('booking-1');
    });

    expect(mockDeleteBooking).not.toHaveBeenCalled();
    expect(mockReplace).not.toHaveBeenCalled();
    expect(screen.getByText('Payment was not completed. Please try again.')).toBeTruthy();
  });

  it('deletes the created booking when cancellation rollback is blocked', async () => {
    jest.useFakeTimers();
    jest.setSystemTime(new Date('2026-05-14T05:00:00.000Z'));
    mockStartCheckout.mockResolvedValueOnce(null);
    mockCancelBooking.mockReturnValueOnce({
      unwrap: jest.fn().mockRejectedValue(new Error('booking cannot be cancelled')),
    });

    renderScreen('light');

    fireEvent.press(screen.getByTestId('book-now-confirm-button'));

    await waitFor(() => {
      expect(mockDeleteBooking).toHaveBeenCalledWith('booking-1');
    });

    expect(mockReplace).not.toHaveBeenCalled();
    expect(screen.getByText('Payment was not completed. Please try again.')).toBeTruthy();
  });
});
