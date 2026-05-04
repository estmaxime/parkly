import { configureStore } from '@reduxjs/toolkit';
import { render, screen } from '@testing-library/react-native';
import { Provider } from 'react-redux';

import LeaveReviewRoute from '@/app/parking/reviews/leave/[id]';
import type { BookingDetails } from '@/services/bookings';
import { authReducer } from '@/store/slices/auth-slice';
import { bookingReviewReducer } from '@/store/slices/booking-review-slice';

const mockBack = jest.fn();
const mockUseBookingDetails = jest.fn();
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

jest.mock('@/services/parking', () => ({
  createReview: jest.fn(),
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
    jest.clearAllMocks();
    mockRouteParams.bookingId = 'booking-1';
    mockRouteParams.id = 'parking-1';
    mockRouteParams.photoUrl = undefined;
    mockRouteParams.title = undefined;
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
});
