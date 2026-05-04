import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import BookingDetailsScreen from '@/app/booking/[id]';
import type { BookingDetails } from '@/services/bookings';
import { authReducer } from '@/store/slices/auth-slice';
import { bookingReviewReducer } from '@/store/slices/booking-review-slice';
import { themeReducer } from '@/store/slices/theme-slice';

const mockBack = jest.fn();
const mockPush = jest.fn();
const mockUseBookingDetails = jest.fn();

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
    useLocalSearchParams: () => ({
      id: 'booking-1',
    }),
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

jest.mock('@/services/chat', () => ({
  getChatRepository: () => ({
    getOrCreateConversation: jest.fn(),
  }),
}));

jest.mock('@/utils/bookings', () => ({
  openParkingDirections: jest.fn(),
}));

jest.mock('@/store/api/booking-api', () => ({
  bookingApi: {
    useCancelBookingMutation: () => [jest.fn(), { isLoading: false }],
    useChangeBookingStatusMutation: () => [jest.fn(), { isLoading: false }],
  },
}));

jest.mock('@/store/api/parking-api', () => ({
  parkingApi: {
    endpoints: {
      getParkingPhotoDownloadUrl: {
        initiate: jest.fn(() => ({
          data: 'https://cdn.parkly.test/parking.jpg',
          type: 'mock/parkingPhoto',
        })),
      },
    },
  },
}));

jest.mock('@/store/api/profile-api', () => ({
  profileApi: {
    endpoints: {
      getAvatarDownloadUrl: {
        initiate: jest.fn(() => ({
          data: '',
          type: 'mock/profileAvatar',
        })),
      },
    },
  },
}));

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
});
