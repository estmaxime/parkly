import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Alert } from 'react-native';
import { Provider } from 'react-redux';

import BookingDetailsScreen from '@/app/booking/[id]';
import { useLocation } from '@/hooks/use-location';
import type { BookingDetails } from '@/services/bookings';
import { getChatRepository } from '@/services/chat';
import { authReducer } from '@/store/slices/auth-slice';
import { bookingReviewReducer } from '@/store/slices/booking-review-slice';
import { themeReducer } from '@/store/slices/theme-slice';
import { openParkingDirections } from '@/utils/bookings';

const mockBack = jest.fn();
const mockPush = jest.fn();
const mockUseBookingDetails = jest.fn();
const mockCancelBooking = jest.fn();
const mockChangeBookingStatus = jest.fn();
const mockGetOrCreateConversation = jest.fn();
const mockGetParkingPhotoDownloadUrl = jest.fn((_photoId?: string) => ({
  data: 'https://cdn.parkly.test/parking.jpg',
  type: 'mock/parkingPhoto',
}));
const mockGetAvatarDownloadUrl = jest.fn((_userId?: string, _options?: unknown) => ({
  data: '',
  type: 'mock/profileAvatar',
}));
let mockCancelState = { isLoading: false };
let mockChangeStatusState = { isLoading: false };
let mockRouteParams: Record<string, string | undefined> = {
  id: 'booking-1',
};

jest.mock('expo-image', () => ({
  Image: 'Image',
}));

jest.mock('expo-router', () => {
  const React = jest.requireActual('react') as typeof import('react');

  return {
    Stack: {
      Screen: () => null,
    },
    useFocusEffect: (callback: () => void | (() => void)) => {
      React.useEffect(() => callback(), [callback]);
    },
    useLocalSearchParams: () => mockRouteParams,
    useRouter: () => ({
      back: mockBack,
      push: mockPush,
    }),
  };
});

jest.mock('react-native-safe-area-context', () => ({
  useSafeAreaInsets: () => ({
    top: 0,
    right: 0,
    bottom: 0,
    left: 0,
  }),
}));

jest.mock('@/hooks/use-booking-details', () => ({
  useBookingDetails: (...args: unknown[]) => mockUseBookingDetails(...args),
}));

jest.mock('@/hooks/use-location', () => ({
  useLocation: jest.fn(),
}));

jest.mock('@/services/chat', () => ({
  getChatRepository: () => ({
    getOrCreateConversation: mockGetOrCreateConversation,
  }),
}));

jest.mock('@/utils/bookings', () => {
  const actual = jest.requireActual<typeof import('@/utils/bookings')>('@/utils/bookings');

  return {
    ...actual,
    openParkingDirections: jest.fn(),
  };
});

jest.mock('@/store/api/booking-api', () => ({
  bookingApi: {
    useCancelBookingMutation: () => [mockCancelBooking, mockCancelState],
    useChangeBookingStatusMutation: () => [mockChangeBookingStatus, mockChangeStatusState],
  },
}));

jest.mock('@/store/api/parking-api', () => ({
  parkingApi: {
    endpoints: {
      getParkingPhotoDownloadUrl: {
        initiate: (...args: Parameters<typeof mockGetParkingPhotoDownloadUrl>) =>
          mockGetParkingPhotoDownloadUrl(...args),
      },
    },
  },
}));

jest.mock('@/store/api/profile-api', () => ({
  profileApi: {
    endpoints: {
      getAvatarDownloadUrl: {
        initiate: (...args: Parameters<typeof mockGetAvatarDownloadUrl>) =>
          mockGetAvatarDownloadUrl(...args),
      },
    },
  },
}));

const mockUseLocation = useLocation as jest.MockedFunction<typeof useLocation>;
const mockOpenParkingDirections = openParkingDirections as jest.MockedFunction<
  typeof openParkingDirections
>;
const mockGetChatRepository = getChatRepository as jest.MockedFunction<typeof getChatRepository>;

function makeCompletedDetail(hasUserReview: boolean): BookingDetails {
  return {
    id: 'booking-1',
    parkingId: 'parking-1',
    parkingTitle: 'Downtown Secure Spot',
    addressShort: '123 Main St',
    addressFull: '123 Main St, New York, NY',
    accessInstructions: 'This booking has ended.',
    entryCode: '',
    status: 'completed',
    startTime: '2026-04-18T08:00:00.000Z',
    endTime: '2026-04-18T10:00:00.000Z',
    totalPrice: 30,
    latitude: 40.7128,
    longitude: -74.006,
    thumbnailUrl: null,
    hostId: 'host-1',
    hostName: 'Sarah M.',
    hostAvatarUrl: null,
    hostIsOnline: false,
    hostStatusLabel: 'Offline',
    distanceMeters: 250,
    hasUserReview,
  };
}

function renderScreen(options?: { locallyReviewedBookingIds?: string[] }) {
  const store = configureStore({
    reducer: {
      auth: authReducer,
      bookingReviews: bookingReviewReducer,
      theme: themeReducer,
    },
    preloadedState: {
      auth: {
        accessToken: 'access-token',
        error: null,
        isHydrated: true,
        profileModePreferences: {},
        refreshToken: 'refresh-token',
        status: 'authenticated' as const,
        user: {
          email: 'user@parkly.app',
          firstname: 'Test',
          id: 'user-1',
          lastname: 'User',
          role: 'normal_user' as const,
        },
      },
      bookingReviews: {
        reviewedBookingIdsByUser: {
          'user-1': options?.locallyReviewedBookingIds ?? [],
        },
      },
      theme: {
        appearancePreference: 'dark' as const,
        hasCustomAppearancePreference: false,
      },
    },
  });

  return render(
    <Provider store={store}>
      <BookingDetailsScreen />
    </Provider>,
  );
}

describe('BookingDetailsScreen review CTA', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockCancelState = { isLoading: false };
    mockChangeStatusState = { isLoading: false };
    mockRouteParams = {
      id: 'booking-1',
    };
    mockGetParkingPhotoDownloadUrl.mockReturnValue({
      data: 'https://cdn.parkly.test/parking.jpg',
      type: 'mock/parkingPhoto',
    });
    mockGetAvatarDownloadUrl.mockReturnValue({
      data: '',
      type: 'mock/profileAvatar',
    });
    mockUseLocation.mockReturnValue({
      error: null,
      hasCheckedPermission: true,
      isLoading: false,
      location: null,
      permissionStatus: 'denied',
      requestPermission: jest.fn(),
    });
    mockCancelBooking.mockReturnValue({
      unwrap: jest.fn().mockResolvedValue(undefined),
    });
    mockChangeBookingStatus.mockReturnValue({
      unwrap: jest.fn().mockResolvedValue(undefined),
    });
    mockGetOrCreateConversation.mockResolvedValue({ id: 'conversation-1' });
    mockOpenParkingDirections.mockResolvedValue(undefined);
  });

  it('shows Leave a Review for completed bookings without a submitted review', () => {
    mockUseBookingDetails.mockReturnValue({
      detail: makeCompletedDetail(false),
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();

    expect(screen.getByTestId('booking-details-primary-action')).toBeTruthy();
    expect(screen.getByText('Leave a Review')).toBeTruthy();

    fireEvent.press(screen.getByTestId('booking-details-primary-action'));

    expect(mockPush).toHaveBeenCalledWith({
      pathname: '/parking/reviews/leave/[id]',
      params: {
        id: 'parking-1',
        bookingId: 'booking-1',
        photoUrl: '',
        title: 'Downtown Secure Spot',
      },
    });
  });

  it('hides the completed booking CTA after a review already exists', () => {
    mockUseBookingDetails.mockReturnValue({
      detail: makeCompletedDetail(true),
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();

    expect(screen.queryByTestId('booking-details-primary-action')).toBeNull();
    expect(screen.queryByText('Leave a Review')).toBeNull();
  });

  it('hides the review CTA when the booking was already reviewed locally', () => {
    mockUseBookingDetails.mockReturnValue({
      detail: makeCompletedDetail(false),
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen({ locallyReviewedBookingIds: ['booking-1'] });

    expect(screen.queryByTestId('booking-details-primary-action')).toBeNull();
    expect(screen.queryByText('Leave a Review')).toBeNull();
  });

  it('renders loading and error states with retry and back actions', () => {
    const retry = jest.fn();
    mockUseBookingDetails.mockReturnValueOnce({
      detail: null,
      isLoading: true,
      errorMessage: null,
      retry,
    });

    const loading = renderScreen();
    expect(screen.getByText('Loading booking...')).toBeTruthy();
    loading.unmount();

    mockUseBookingDetails.mockReturnValueOnce({
      detail: null,
      isLoading: false,
      errorMessage: 'Booking vanished',
      retry,
    });

    renderScreen();

    expect(screen.getByTestId('booking-details-error')).toBeTruthy();
    fireEvent.press(screen.getByTestId('booking-details-retry-button'));
    fireEvent.press(screen.getByTestId('booking-details-back-button'));

    expect(retry).toHaveBeenCalledTimes(1);
    expect(mockBack).toHaveBeenCalledTimes(1);
  });

  it('reads bookingId route params and handles missing route ids', () => {
    mockRouteParams = {
      bookingId: 'booking-1',
    };
    mockUseBookingDetails.mockReturnValueOnce({
      detail: makeCompletedDetail(false),
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    const byBookingId = renderScreen();
    expect(mockUseBookingDetails).toHaveBeenCalledWith('booking-1');
    byBookingId.unmount();

    mockRouteParams = {};
    mockUseBookingDetails.mockReturnValueOnce({
      detail: null,
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();

    expect(mockUseBookingDetails).toHaveBeenLastCalledWith(null);
    expect(screen.getByText('Booking details are unavailable.')).toBeTruthy();
  });

  it('opens directions and chat for the booking host', async () => {
    const detail = makeCompletedDetail(false);
    mockUseLocation.mockReturnValueOnce({
      error: null,
      hasCheckedPermission: true,
      isLoading: false,
      location: { latitude: 40.7, longitude: -74, accuracy: 10 },
      permissionStatus: 'granted',
      requestPermission: jest.fn(),
    });
    mockUseBookingDetails.mockReturnValue({
      detail,
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();

    fireEvent.press(screen.getByLabelText('Navigate to parking'));
    await waitFor(() => {
      expect(mockOpenParkingDirections).toHaveBeenCalledWith(40.7128, -74.006);
    });

    fireEvent.press(screen.getByLabelText('Chat with host'));

    await waitFor(() => {
      expect(mockGetOrCreateConversation).toHaveBeenCalledWith('host-1');
      expect(mockPush).toHaveBeenCalledWith('/chat/conversation-1');
    });
    fireEvent.press(screen.getByLabelText('Go back'));
    expect(mockBack).toHaveBeenCalledTimes(1);
    expect(mockGetChatRepository).toBeTruthy();
  });

  it('renders remote media, online host state, and fallback address copy', async () => {
    mockUseBookingDetails.mockReturnValue({
      detail: {
        ...makeCompletedDetail(false),
        addressFull: '',
        addressShort: '',
        hostAvatarUrl: 'https://cdn.parkly.test/avatar.jpg',
        hostIsOnline: true,
        hostStatusLabel: 'Offline',
        thumbnailUrl: 'https://cdn.parkly.test/thumb.jpg',
      },
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();

    await waitFor(() => {
      expect(screen.getByText('Parking address')).toBeTruthy();
      expect(screen.getByText('Online Now')).toBeTruthy();
    });
  });

  it('resolves local booking thumbnail and host avatar ids', async () => {
    mockGetAvatarDownloadUrl.mockReturnValueOnce({
      data: 'https://cdn.parkly.test/resolved-avatar.jpg',
      type: 'mock/profileAvatar',
    });
    mockUseBookingDetails.mockReturnValue({
      detail: {
        ...makeCompletedDetail(false),
        hostAvatarUrl: null,
        thumbnailUrl: 'parking-photo-1',
      },
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();

    await waitFor(() => {
      expect(mockGetParkingPhotoDownloadUrl).toHaveBeenCalledWith('parking-photo-1');
      expect(mockGetAvatarDownloadUrl).toHaveBeenCalledWith('host-1', {
        forceRefetch: true,
      });
    });
  });

  it('shows an alert when chat creation fails', async () => {
    const alertSpy = jest.spyOn(Alert, 'alert').mockImplementation(() => undefined);
    mockGetOrCreateConversation.mockRejectedValueOnce(new Error('offline'));
    mockUseBookingDetails.mockReturnValue({
      detail: makeCompletedDetail(false),
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();

    fireEvent.press(screen.getByLabelText('Chat with host'));

    await waitFor(() => {
      expect(alertSpy).toHaveBeenCalledWith('Unable to open chat', 'Please try again in a moment.');
    });
  });

  it('confirms and runs cancel and complete booking actions', async () => {
    const alertSpy = jest.spyOn(Alert, 'alert').mockImplementation((_title, _message, buttons) => {
      buttons?.[1]?.onPress?.();
    });
    const retry = jest.fn();
    mockUseBookingDetails.mockReturnValue({
      detail: {
        ...makeCompletedDetail(false),
        status: 'pending',
        startTime: '2020-04-18T08:00:00.000Z',
        endTime: '2099-04-18T10:00:00.000Z',
      },
      isLoading: false,
      errorMessage: null,
      retry,
    });

    const first = renderScreen();
    fireEvent.press(screen.getByTestId('booking-details-primary-action'));

    await waitFor(() => {
      expect(mockCancelBooking).toHaveBeenCalledWith('booking-1');
      expect(retry).toHaveBeenCalledTimes(1);
    });
    first.unmount();

    mockUseBookingDetails.mockReturnValue({
      detail: {
        ...makeCompletedDetail(false),
        status: 'active',
        startTime: '2020-04-18T08:00:00.000Z',
        endTime: '2099-04-18T10:00:00.000Z',
      },
      isLoading: false,
      errorMessage: null,
      retry,
    });

    renderScreen();
    fireEvent.press(screen.getByTestId('booking-details-primary-action'));

    await waitFor(() => {
      expect(mockChangeBookingStatus).toHaveBeenCalledWith({
        bookingId: 'booking-1',
        status: 'completed',
      });
    });
    expect(alertSpy).toHaveBeenCalled();
  });

  it('renders loading states for mutating primary actions', () => {
    mockCancelState = { isLoading: true };
    mockUseBookingDetails.mockReturnValue({
      detail: {
        ...makeCompletedDetail(false),
        status: 'pending',
        startTime: '2020-04-18T08:00:00.000Z',
        endTime: '2099-04-18T10:00:00.000Z',
      },
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    const pending = renderScreen();
    expect(
      screen.getByTestId('booking-details-primary-action').props.accessibilityState.disabled,
    ).toBe(true);
    pending.unmount();

    mockCancelState = { isLoading: true };
    mockUseBookingDetails.mockReturnValue({
      detail: makeCompletedDetail(false),
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();
    expect(
      screen.getByTestId('booking-details-primary-action').props.accessibilityState.disabled,
    ).toBe(true);
  });

  it('shows mutation errors from primary actions', async () => {
    const alertSpy = jest.spyOn(Alert, 'alert').mockImplementation((_title, _message, buttons) => {
      buttons?.[1]?.onPress?.();
    });
    mockCancelBooking.mockReturnValueOnce({
      unwrap: jest.fn().mockRejectedValue({ data: { message: 'Cancellation denied' } }),
    });
    mockUseBookingDetails.mockReturnValue({
      detail: {
        ...makeCompletedDetail(false),
        status: 'pending',
        startTime: '2020-04-18T08:00:00.000Z',
        endTime: '2099-04-18T10:00:00.000Z',
      },
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();
    fireEvent.press(screen.getByTestId('booking-details-primary-action'));

    await waitFor(() => {
      expect(alertSpy).toHaveBeenCalledWith('Unable to update booking', 'Cancellation denied');
    });
  });
});
