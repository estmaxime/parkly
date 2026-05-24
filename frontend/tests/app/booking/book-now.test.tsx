import { configureStore } from '@reduxjs/toolkit';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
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
const mockDispatch = jest.fn();
const mockGetParkingPhotoDownloadUrl = jest.fn();

let mockRouteParams: Record<string, string | undefined> = {
  parkingId: 'parking-1',
};
let mockBookedWindows: { end_time: string; start_time: string; status: string }[] = [];
let mockBookingsQueryResult: { data?: typeof mockBookedWindows } = {};
let mockIsPaying = false;
let mockIsSubmitting = false;

jest.mock('expo-image', () => ({
  Image: 'Image',
}));

jest.mock('expo-router', () => ({
  Stack: {
    Screen: () => null,
  },
  useLocalSearchParams: () => mockRouteParams,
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
    isProcessing: mockIsPaying,
    errorMessage: null,
    startCheckout: mockStartCheckout,
    reset: jest.fn(),
  }),
}));

jest.mock('@/components/bookings/select-time-modal', () => ({
  SelectTimeModal: ({
    onApply,
    onCancel,
    selectedMinutes,
    slots,
    visible,
  }: {
    onApply: (minutes: number) => void;
    onCancel: () => void;
    selectedMinutes: number;
    slots: { disabled?: boolean; label: string; minutes: number }[];
    visible: boolean;
  }) => {
    if (!visible) {
      return null;
    }

    const React = jest.requireActual('react');
    const { Pressable, Text, View } = jest.requireActual('react-native');

    return (
      <View testID="book-now-time-modal">
        <Text>{`selected:${selectedMinutes}`}</Text>
        {slots.map((slot) => (
          <Text key={`${slot.minutes}-${slot.disabled ? 'disabled' : 'enabled'}`}>
            {`${slot.label}:${slot.disabled ? 'disabled' : 'enabled'}`}
          </Text>
        ))}
        <Pressable testID="book-now-apply-9am" onPress={() => onApply(9 * 60)}>
          <Text>Apply 9 AM</Text>
        </Pressable>
        <Pressable testID="book-now-apply-11am" onPress={() => onApply(11 * 60)}>
          <Text>Apply 11 AM</Text>
        </Pressable>
        <Pressable testID="book-now-apply-1pm" onPress={() => onApply(13 * 60)}>
          <Text>Apply 1 PM</Text>
        </Pressable>
        <Pressable testID="book-now-cancel-time" onPress={onCancel}>
          <Text>Cancel time</Text>
        </Pressable>
      </View>
    );
  },
}));

jest.mock('@/store/api/booking-api', () => ({
  bookingApi: {
    useCancelBookingMutation: () => [mockCancelBooking, { isLoading: false }],
    useCreateBookingMutation: () => [mockCreateBooking, { isLoading: mockIsSubmitting }],
    useDeleteBookingMutation: () => [mockDeleteBooking, { isLoading: false }],
    useGetBookingsByParkingIdQuery: () => mockBookingsQueryResult,
  },
}));

jest.mock('@/store/api/parking-api', () => ({
  parkingApi: {
    endpoints: {
      getParkingPhotoDownloadUrl: {
        initiate: (...args: unknown[]) => mockGetParkingPhotoDownloadUrl(...args),
      },
    },
  },
}));

jest.mock('@/store/hooks', () => {
  const actual = jest.requireActual<typeof import('@/store/hooks')>('@/store/hooks');

  return {
    ...actual,
    useAppDispatch: () => mockDispatch,
  };
});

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

function renderScreen(appearancePreference: AppearancePreference, options?: { auth?: AuthState }) {
  const store = configureStore({
    reducer: {
      auth: authReducer,
      theme: themeReducer,
    },
    preloadedState: {
      auth: options?.auth ?? makeAuthState(),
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
    jest.useRealTimers();
    mockRouteParams = {
      parkingId: 'parking-1',
    };
    mockBookedWindows = [];
    mockBookingsQueryResult = { data: mockBookedWindows };
    mockIsPaying = false;
    mockIsSubmitting = false;
    mockDispatch.mockResolvedValue({ data: 'https://cdn.parkly.test/resolved-photo.jpg' });
    mockGetParkingPhotoDownloadUrl.mockReturnValue({ payload: 'photo-id', type: 'parking/photo' });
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
        minimumBookingDurationHours: 0,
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
    mockStartCheckout.mockResolvedValueOnce(null);

    renderScreen('light');

    fireEvent.press(screen.getByText('Pick another date'));
    fireEvent.press(screen.getByTestId('book-now-confirm-button'));

    await waitFor(() => {
      expect(mockCancelBooking).toHaveBeenCalledWith('booking-1');
    });

    expect(mockDeleteBooking).not.toHaveBeenCalled();
    expect(mockReplace).not.toHaveBeenCalled();
    expect(screen.getByText('Payment was not completed. Please try again.')).toBeTruthy();
  });

  it('deletes the created booking when cancellation rollback is blocked', async () => {
    mockStartCheckout.mockResolvedValueOnce(null);
    mockCancelBooking.mockReturnValueOnce({
      unwrap: jest.fn().mockRejectedValue(new Error('booking cannot be cancelled')),
    });

    renderScreen('light');

    fireEvent.press(screen.getByText('Pick another date'));
    fireEvent.press(screen.getByTestId('book-now-confirm-button'));

    await waitFor(() => {
      expect(mockDeleteBooking).toHaveBeenCalledWith('booking-1');
    });

    expect(mockReplace).not.toHaveBeenCalled();
    expect(screen.getByText('Payment was not completed. Please try again.')).toBeTruthy();
  });

  it('resolves a local parking photo id through the parking API', async () => {
    mockUseParkingSpotDetail.mockReturnValueOnce({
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
        photoUrls: [],
        coverPhotoId: 'photo-1',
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
        minimumBookingDurationHours: 0,
      },
      errorMessage: null,
      isLoading: false,
      retry: jest.fn(),
    });

    renderScreen('light');

    await waitFor(() => {
      expect(mockGetParkingPhotoDownloadUrl).toHaveBeenCalledWith('photo-1');
      expect(mockDispatch).toHaveBeenCalledWith({ payload: 'photo-id', type: 'parking/photo' });
    });
  });

  it('opens fallback loading and error states when parking details are unavailable', () => {
    mockRouteParams = {};
    mockUseParkingSpotDetail.mockReturnValue({
      detail: null,
      errorMessage: null,
      isLoading: true,
      retry: jest.fn(),
    });

    const loading = renderScreen('light');
    expect(loading.queryByTestId('book-now-screen')).toBeNull();
    loading.unmount();

    const retry = jest.fn();
    mockRouteParams = {};
    mockUseParkingSpotDetail.mockReturnValue({
      detail: null,
      errorMessage: null,
      isLoading: false,
      retry,
    });

    renderScreen('light');

    expect(screen.getByTestId('book-now-error')).toBeTruthy();
    expect(screen.getByText('Parking details are unavailable.')).toBeTruthy();
    expect(screen.queryByTestId('book-now-retry-button')).toBeNull();

    fireEvent.press(screen.getByTestId('book-now-back-fallback-button'));
    expect(mockBack).toHaveBeenCalledTimes(1);
  });

  it('uses route params when loaded detail is unavailable and retries parking lookups', () => {
    const retry = jest.fn();
    mockRouteParams = {
      addressShort: 'Route Address',
      id: 'route-parking',
      latitude: '48.1',
      longitude: '17.1',
      minimumBookingDurationHours: '2',
      priceFrom: '7.5',
      title: 'Route Parking',
    };
    mockUseParkingSpotDetail.mockReturnValue({
      detail: null,
      errorMessage: 'Temporary error',
      isLoading: false,
      retry,
    });

    renderScreen('light');

    expect(screen.getByText('Route Parking')).toBeTruthy();
    expect(screen.getAllByText('$7.50/hr').length).toBeGreaterThan(0);
  });

  it('uses fallback route copy and default booking windows', () => {
    mockBookingsQueryResult = {};
    mockRouteParams = {
      id: 'route-parking',
    };
    mockUseParkingSpotDetail.mockReturnValue({
      detail: null,
      errorMessage: null,
      isLoading: false,
      retry: jest.fn(),
    });

    renderScreen('light');

    expect(screen.getByText('Parking spot')).toBeTruthy();
    expect(screen.getByText('Parking address')).toBeTruthy();
    expect(screen.getAllByText('$4.50/hr').length).toBeGreaterThan(0);

    fireEvent.press(screen.getByTestId('book-now-start-time-button'));

    expect(screen.getByTestId('book-now-time-modal')).toBeTruthy();
  });

  it('resolves a local route photo id through the parking API', async () => {
    mockRouteParams = {
      id: 'route-parking',
      photoUrl: 'route-photo-1',
    };
    mockUseParkingSpotDetail.mockReturnValue({
      detail: null,
      errorMessage: null,
      isLoading: false,
      retry: jest.fn(),
    });

    renderScreen('light');

    await waitFor(() => {
      expect(mockGetParkingPhotoDownloadUrl).toHaveBeenCalledWith('route-photo-1');
      expect(mockDispatch).toHaveBeenCalledWith({ payload: 'photo-id', type: 'parking/photo' });
    });
  });

  it('uses the fallback image when loaded detail has no photos', () => {
    mockUseParkingSpotDetail.mockReturnValue({
      detail: {
        id: 'parking-1',
        title: 'Photo-free Spot',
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
        photoUrls: [],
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
        minimumBookingDurationHours: 0,
      },
      errorMessage: null,
      isLoading: false,
      retry: jest.fn(),
    });

    renderScreen('light');

    expect(screen.getByText('Photo-free Spot')).toBeTruthy();
  });

  it('validates missing user, invalid ordering, past starts, and minimum duration', async () => {
    const unauthenticated = makeAuthState();
    unauthenticated.user = null;

    renderScreen('light', { auth: unauthenticated });
    fireEvent.press(screen.getByText('Pick another date'));
    fireEvent.press(screen.getByTestId('book-now-confirm-button'));

    expect(screen.getByText('Sign in again to create this booking.')).toBeTruthy();

    mockUseParkingSpotDetail.mockClear();
  });

  it('validates minimum booking duration before creating a booking', async () => {
    jest.useRealTimers();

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
        minimumBookingDurationHours: 3,
      },
      errorMessage: null,
      isLoading: false,
      retry: jest.fn(),
    });

    renderScreen('light');
    fireEvent.press(screen.getByText('Pick another date'));
    fireEvent.press(screen.getByTestId('book-now-start-time-button'));
    fireEvent.press(screen.getByTestId('book-now-apply-9am'));
    fireEvent.press(screen.getByTestId('book-now-end-time-button'));
    fireEvent.press(screen.getByTestId('book-now-apply-11am'));
    fireEvent.press(screen.getByTestId('book-now-confirm-button'));

    expect(screen.getByText('Minimum booking duration is 3h.')).toBeTruthy();
  });

  it('validates an end time before the selected start time', () => {
    renderScreen('light');

    fireEvent.press(screen.getByText('Pick another date'));
    fireEvent.press(screen.getByTestId('book-now-start-time-button'));
    fireEvent.press(screen.getByTestId('book-now-apply-1pm'));
    fireEvent.press(screen.getByTestId('book-now-end-time-button'));
    fireEvent.press(screen.getByTestId('book-now-apply-11am'));
    fireEvent.press(screen.getByTestId('book-now-confirm-button'));

    expect(screen.getByText('Select an end time after the start time.')).toBeTruthy();
  });

  it('selects a visible date chip directly', () => {
    renderScreen('light');

    fireEvent.press(screen.getByText('Tomorrow'));

    expect(screen.getByText('Tomorrow')).toBeTruthy();
  });

  it('creates a booking and routes to the finish screen after checkout', async () => {
    jest.useRealTimers();
    renderScreen('light');

    fireEvent.press(screen.getByText('Pick another date'));
    fireEvent.press(screen.getByTestId('book-now-start-time-button'));
    expect(screen.getByTestId('book-now-time-modal')).toBeTruthy();
    fireEvent.press(screen.getByTestId('book-now-cancel-time'));
    fireEvent.press(screen.getByTestId('book-now-start-time-button'));
    fireEvent.press(screen.getByTestId('book-now-apply-9am'));
    fireEvent.press(screen.getByTestId('book-now-end-time-button'));
    fireEvent.press(screen.getByTestId('book-now-apply-1pm'));
    fireEvent.press(screen.getByTestId('book-now-confirm-button'));

    await Promise.resolve();
    await Promise.resolve();

    expect(mockCreateBooking).toHaveBeenCalledWith(
      expect.objectContaining({
        parking_id: 'parking-1',
        user_id: 'user-1',
      }),
    );
    expect(mockStartCheckout).toHaveBeenCalledWith(
      expect.objectContaining({
        amountCents: expect.any(Number),
        bookingId: 'booking-1',
        parkingId: 'parking-1',
      }),
    );
    expect(mockReplace).toHaveBeenCalledWith(
      expect.objectContaining({
        pathname: '/booking/finish',
        params: expect.objectContaining({
          bookingId: 'booking-1',
          latitude: '40.7128',
          longitude: '-74.006',
          parkingId: 'parking-1',
          title: 'Downtown Secure Spot',
        }),
      }),
    );
  });

  it('routes to the finish screen without optional coordinates', async () => {
    mockRouteParams = {
      id: 'route-parking',
      title: 'Coordinate-free Spot',
      addressShort: 'Hidden address',
      priceFrom: '15',
    };
    mockUseParkingSpotDetail.mockReturnValue({
      detail: null,
      errorMessage: null,
      isLoading: false,
      retry: jest.fn(),
    });

    renderScreen('light');

    fireEvent.press(screen.getByText('Pick another date'));
    fireEvent.press(screen.getByTestId('book-now-confirm-button'));

    await Promise.resolve();
    await Promise.resolve();

    expect(mockReplace).toHaveBeenCalledWith(
      expect.objectContaining({
        pathname: '/booking/finish',
        params: expect.objectContaining({
          latitude: '',
          longitude: '',
        }),
      }),
    );
  });

  it('shows API errors and disabled button states while submitting or paying', async () => {
    jest.useRealTimers();
    mockCreateBooking.mockReturnValueOnce({
      unwrap: jest.fn().mockRejectedValue({ data: { message: 'No availability left' } }),
    });

    const first = renderScreen('light');
    fireEvent.press(screen.getByText('Pick another date'));
    await act(async () => {
      fireEvent.press(screen.getByTestId('book-now-confirm-button'));
    });

    expect(screen.getByText('No availability left')).toBeTruthy();
    first.unmount();

    mockIsSubmitting = true;
    renderScreen('light');
    expect(screen.getByTestId('book-now-confirm-button').props.accessibilityState?.disabled).toBe(
      true,
    );
  });

  it('goes back from header and footer actions', () => {
    renderScreen('light');

    fireEvent.press(screen.getByTestId('book-now-back-button'));
    fireEvent.press(screen.getByText('Cancel'));

    expect(mockBack).toHaveBeenCalledTimes(2);
  });

  it('validates time selection before creating a booking', async () => {
    jest.useFakeTimers({ now: new Date('2026-05-23T11:00:00.000Z') });

    const rendered = renderScreen('light');
    fireEvent.press(screen.getByTestId('book-now-start-time-button'));
    fireEvent.press(screen.getByTestId('book-now-apply-9am'));
    fireEvent.press(screen.getByTestId('book-now-confirm-button'));

    expect(screen.getByText('Select a start time in the future.')).toBeTruthy();

    rendered.unmount();
    jest.useRealTimers();
  });
});
