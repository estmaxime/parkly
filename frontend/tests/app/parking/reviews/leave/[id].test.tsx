import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import { Alert } from 'react-native';
import { Provider } from 'react-redux';

import LeaveReviewRoute from '@/app/parking/reviews/leave/[id]';
import { config as mockEnvConfig } from '@/config/env';
import type { BookingDetails } from '@/services/bookings';
import { authReducer } from '@/store/slices/auth-slice';
import { bookingReviewReducer } from '@/store/slices/booking-review-slice';

const mockBack = jest.fn();
const mockUseBookingDetails = jest.fn();
const mockCreateReview = jest.fn();
const mockMarkBookingReviewed = jest.fn();
const mockRouteParams: {
  bookingId?: string;
  id?: string;
  photoUrl?: string;
  title?: string;
} = {
  bookingId: 'booking-1',
  id: 'parking-1',
};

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
  }),
}));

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

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_URL: undefined,
    EXPO_PUBLIC_API_MODE: 'http',
    EXPO_PUBLIC_PARKING_MODE: 'http',
  },
}));

jest.mock('@/services/bookings/review-state', () => ({
  markBookingReviewed: (...args: unknown[]) => mockMarkBookingReviewed(...args),
}));

jest.mock('@/services/parking', () => ({
  createReview: (...args: unknown[]) => mockCreateReview(...args),
}));

function makeBookingDetail(overrides: Partial<BookingDetails> = {}): BookingDetails {
  return {
    id: 'booking-1',
    parkingId: 'parking-1',
    parkingTitle: 'Secure Driveway near Stadium',
    addressShort: '12 Main St',
    addressFull: '12 Main St, Seattle, WA',
    accessInstructions: 'This booking has ended.',
    entryCode: '',
    status: 'completed',
    startTime: '2026-10-12T14:00:00.000Z',
    endTime: '2026-10-12T18:00:00.000Z',
    totalPrice: 24,
    latitude: 47.6062,
    longitude: -122.3321,
    thumbnailUrl: 'https://cdn.parkly.test/review-card.jpg',
    hostId: 'host-1',
    hostName: 'Sarah M.',
    hostAvatarUrl: null,
    hostIsOnline: false,
    hostStatusLabel: 'Offline',
    distanceMeters: 120,
    hasUserReview: false,
    ...overrides,
  };
}

function formatExpectedBookingWindow(startIso: string, endIso: string): string {
  const start = new Date(startIso);
  const end = new Date(endIso);

  const formatDate = (value: Date) =>
    value.toLocaleDateString('en-US', {
      month: 'short',
      day: 'numeric',
    });
  const formatTime = (value: Date) =>
    value.toLocaleTimeString('en-US', {
      hour: 'numeric',
      minute: '2-digit',
      hour12: true,
    });

  return `${formatDate(start)}, ${formatTime(start)} - ${formatTime(end)}`;
}

function renderScreen(options?: { locallyReviewedBookingIds?: string[] }) {
  const store = configureStore({
    reducer: {
      auth: authReducer,
      bookingReviews: bookingReviewReducer,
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
    },
  });

  return render(
    <Provider store={store}>
      <LeaveReviewRoute />
    </Provider>,
  );
}

describe('LeaveReviewRoute', () => {
  beforeEach(() => {
    jest.useRealTimers();
    jest.clearAllMocks();
    mockEnvConfig.EXPO_PUBLIC_API_MODE = 'http';
    mockEnvConfig.EXPO_PUBLIC_PARKING_MODE = 'http';
    mockRouteParams.bookingId = 'booking-1';
    mockRouteParams.id = 'parking-1';
    mockRouteParams.photoUrl = undefined;
    mockRouteParams.title = undefined;
    mockCreateReview.mockResolvedValue({
      id: 'review-1',
      parkingId: 'parking-1',
      userId: 'user-1',
      rating: 5,
      reviewText: null,
      createdAt: '2026-01-01T00:00:00.000Z',
    });
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('loads booking context and shows the booking window', () => {
    const detail = makeBookingDetail();
    mockUseBookingDetails.mockReturnValue({
      detail,
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();

    expect(mockUseBookingDetails).toHaveBeenCalledWith('booking-1');
    expect(screen.getByText('Secure Driveway near Stadium')).toBeTruthy();
    expect(
      screen.getByText(formatExpectedBookingWindow(detail.startTime, detail.endTime)),
    ).toBeTruthy();
  });

  it('formats booking windows that span multiple days', () => {
    const detail = makeBookingDetail({
      startTime: '2026-10-12T10:00:00.000Z',
      endTime: '2026-10-13T12:30:00.000Z',
    });
    mockUseBookingDetails.mockReturnValue({
      detail,
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();

    expect(screen.getByText(/Oct 12/)).toBeTruthy();
    expect(screen.getByText(/Oct 13/)).toBeTruthy();
  });

  it('keeps the routed title when booking details fall back to a generic label', () => {
    mockRouteParams.title = 'Reserved Garage Downtown';
    mockUseBookingDetails.mockReturnValue({
      detail: makeBookingDetail({
        parkingTitle: 'Parking spot',
        thumbnailUrl: null,
      }),
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();

    expect(screen.getByText('Reserved Garage Downtown')).toBeTruthy();
    expect(screen.queryByText('Parking spot')).toBeNull();
  });

  it('shows the already-reviewed state for locally submitted reviews', () => {
    mockUseBookingDetails.mockReturnValue({
      detail: makeBookingDetail({
        hasUserReview: false,
      }),
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen({ locallyReviewedBookingIds: ['booking-1'] });

    expect(screen.getByText('You already submitted a review for this booking.')).toBeTruthy();
    expect(screen.getByTestId('leave-review-submit-button').props.accessibilityState.disabled).toBe(
      true,
    );
  });

  it('shows the missing parking state and goes back', () => {
    mockRouteParams.id = undefined;
    mockUseBookingDetails.mockReturnValue({
      detail: null,
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();

    expect(screen.getByText('Parking not found')).toBeTruthy();
    fireEvent.press(screen.getByText('Go back'));
    expect(mockBack).toHaveBeenCalledTimes(1);
  });

  it('shows booking loading context and handles invalid booking windows', () => {
    mockUseBookingDetails.mockReturnValueOnce({
      detail: null,
      isLoading: true,
      errorMessage: null,
      retry: jest.fn(),
    });

    const loading = renderScreen();
    expect(screen.getByText('Loading booking details...')).toBeTruthy();
    loading.unmount();

    mockUseBookingDetails.mockReturnValueOnce({
      detail: makeBookingDetail({
        startTime: 'not-a-date',
        endTime: 'also-not-a-date',
      }),
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();
    expect(screen.getByText('Secure Driveway near Stadium')).toBeTruthy();
    expect(screen.queryByText('Loading booking details...')).toBeNull();
  });

  it('requires a rating before submit', () => {
    const alertSpy = jest.spyOn(Alert, 'alert').mockImplementation(() => undefined);
    mockUseBookingDetails.mockReturnValue({
      detail: makeBookingDetail(),
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();

    fireEvent.press(screen.getByTestId('leave-review-submit-button'));

    expect(alertSpy).toHaveBeenCalledWith(
      'Rating required',
      'Please select at least one star before submitting your review.',
    );
    expect(
      screen.getByText('Please select at least one star before submitting your review.'),
    ).toBeTruthy();
  });

  it('submits a UUID parking review with perks and trimmed text', async () => {
    mockRouteParams.id = '123e4567-e89b-12d3-a456-426614174000';
    mockRouteParams.bookingId = 'booking-1';
    mockUseBookingDetails.mockReturnValue({
      detail: makeBookingDetail({
        hasUserReview: false,
      }),
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();

    fireEvent.press(screen.getByTestId('leave-review-star-5'));
    fireEvent.press(screen.getByTestId('leave-review-perk-easyAccess'));
    fireEvent.press(screen.getByTestId('leave-review-perk-safe'));
    fireEvent.changeText(screen.getByTestId('leave-review-text-input'), '  Great parking.  ');
    fireEvent.press(screen.getByTestId('leave-review-submit-button'));

    await waitFor(() => {
      expect(mockCreateReview).toHaveBeenCalledWith(
        expect.objectContaining({
          parkingId: '123e4567-e89b-12d3-a456-426614174000',
          rating: 5,
          reviewText: 'Great parking.',
          easyAccess: true,
          safe: true,
        }),
      );
      expect(mockMarkBookingReviewed).toHaveBeenCalledWith('booking-1');
      expect(mockBack).toHaveBeenCalledTimes(1);
    });
  });

  it('blocks duplicate and demo listing submissions before creating a review', () => {
    mockUseBookingDetails.mockReturnValue({
      detail: makeBookingDetail({
        hasUserReview: true,
      }),
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    const duplicate = renderScreen();
    fireEvent.press(screen.getByTestId('leave-review-star-4'));
    expect(screen.getByText('You already submitted a review for this booking.')).toBeTruthy();
    duplicate.unmount();

    mockUseBookingDetails.mockReturnValue({
      detail: makeBookingDetail({
        hasUserReview: false,
      }),
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });
    renderScreen();
    fireEvent.press(screen.getByTestId('leave-review-star-3'));
    fireEvent.press(screen.getByTestId('leave-review-submit-button'));

    expect(
      screen.getByText(
        'This parking spot cannot be reviewed yet — it may be a demo listing. Please try a real parking spot.',
      ),
    ).toBeTruthy();
    expect(mockCreateReview).not.toHaveBeenCalled();
  });

  it('submits without marking a booking when no booking id is present', async () => {
    mockRouteParams.id = '123e4567-e89b-12d3-a456-426614174000';
    mockRouteParams.bookingId = undefined;
    mockUseBookingDetails.mockReturnValue({
      detail: null,
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();

    fireEvent.press(screen.getByTestId('leave-review-star-5'));
    fireEvent.press(screen.getByTestId('leave-review-submit-button'));

    await waitFor(() => {
      expect(mockCreateReview).toHaveBeenCalledWith(
        expect.objectContaining({
          parkingId: '123e4567-e89b-12d3-a456-426614174000',
        }),
      );
      expect(mockMarkBookingReviewed).not.toHaveBeenCalled();
      expect(mockBack).toHaveBeenCalledTimes(1);
    });
  });

  it('ignores review text beyond the character limit', () => {
    mockUseBookingDetails.mockReturnValue({
      detail: makeBookingDetail(),
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();

    const input = screen.getByTestId('leave-review-text-input');
    fireEvent.changeText(input, 'a'.repeat(501));

    expect(screen.getByTestId('leave-review-text-input').props.value).toBe('');
  });

  it('allows mock-mode demo listing reviews and displays submit failures', async () => {
    mockEnvConfig.EXPO_PUBLIC_API_MODE = 'mock';
    mockCreateReview.mockRejectedValueOnce(new Error('Review failed'));
    mockUseBookingDetails.mockReturnValue({
      detail: makeBookingDetail({
        hasUserReview: false,
      }),
      isLoading: false,
      errorMessage: null,
      retry: jest.fn(),
    });

    renderScreen();
    fireEvent.press(screen.getByTestId('leave-review-back-button'));
    expect(mockBack).toHaveBeenCalledTimes(1);

    fireEvent.press(screen.getByTestId('leave-review-star-2'));
    fireEvent.press(screen.getByTestId('leave-review-submit-button'));

    await waitFor(() => {
      expect(screen.getByText('Review failed')).toBeTruthy();
    });
  });
});
