import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Alert } from 'react-native';
import { Provider } from 'react-redux';

import BookingsScreen, { readBookingHostId } from '@/app/(tabs)/bookings';
import { useOwnerMode } from '@/hooks/use-owner-mode';
import type {
  ActiveBooking,
  OwnerBooking,
  PastBooking,
  UpcomingBooking,
} from '@/services/bookings';
import { authReducer } from '@/store/slices/auth-slice';
import { themeReducer } from '@/store/slices/theme-slice';

const mockPush = jest.fn();
const mockGetActiveBooking = jest.fn();
const mockGetUpcomingBookings = jest.fn();
const mockGetPastBookings = jest.fn();
const mockGetOwnerBookings = jest.fn();
const mockConfirmOwnerBooking = jest.fn();
const mockRejectOwnerBooking = jest.fn();
const mockGetOrCreateConversation = jest.fn();
const mockDispatch = jest.fn();

jest.mock('expo-router', () => ({
  useRouter: () => ({ push: mockPush }),
}));

jest.mock('@react-navigation/native', () => {
  const actual = jest.requireActual<typeof import('@react-navigation/native')>(
    '@react-navigation/native',
  );

  return {
    ...actual,
    useFocusEffect: (callback: () => void | (() => void)) => {
      const React = jest.requireActual('react') as typeof import('react');

      React.useEffect(() => callback(), [callback]);
    },
  };
});

jest.mock('@/hooks/use-owner-mode', () => ({
  useOwnerMode: jest.fn(),
}));

jest.mock('@/services/bookings', () => ({
  confirmOwnerBooking: (...args: unknown[]) => mockConfirmOwnerBooking(...args),
  getActiveBooking: (...args: unknown[]) => mockGetActiveBooking(...args),
  getOwnerBookings: (...args: unknown[]) => mockGetOwnerBookings(...args),
  getPastBookings: (...args: unknown[]) => mockGetPastBookings(...args),
  getUpcomingBookings: (...args: unknown[]) => mockGetUpcomingBookings(...args),
  rejectOwnerBooking: (...args: unknown[]) => mockRejectOwnerBooking(...args),
}));

jest.mock('@/services/chat', () => ({
  getChatRepository: () => ({
    getOrCreateConversation: (...args: unknown[]) => mockGetOrCreateConversation(...args),
  }),
}));

jest.mock('@/store/api/parking-api', () => ({
  parkingApi: {
    endpoints: {
      getParkingPhotoDownloadUrl: {
        initiate: (photoId: string) => ({ payload: photoId, type: 'parking/photo' }),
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

jest.mock('@/components/bookings/bookings-active-hero-card', () => ({
  BookingsActiveHeroCard: ({
    booking,
    contactTestID,
    detailsTestID,
    onContactPress,
    onDetailsPress,
    testID,
  }: {
    booking: { id: string; parkingTitle?: string; thumbnailUrl?: string | null };
    contactTestID: string;
    detailsTestID: string;
    onContactPress: () => void;
    onDetailsPress: () => void;
    testID: string;
  }) => {
    const { Pressable, Text, View } =
      jest.requireActual<typeof import('react-native')>('react-native');

    return (
      <View testID={testID}>
        <Text>{booking.parkingTitle ?? booking.id}</Text>
        <Text testID={`${testID}-photo`}>{booking.thumbnailUrl ?? ''}</Text>
        <Pressable testID={detailsTestID} onPress={onDetailsPress}>
          <Text>Details</Text>
        </Pressable>
        <Pressable testID={contactTestID} onPress={onContactPress}>
          <Text>Contact owner</Text>
        </Pressable>
      </View>
    );
  },
}));

jest.mock('@/components/bookings/bookings-upcoming-item', () => ({
  BookingsUpcomingItem: ({
    booking,
    onPress,
    testID,
  }: {
    booking: { id: string; parkingTitle?: string; thumbnailUrl?: string | null };
    onPress: (booking: unknown) => void;
    testID: string;
  }) => {
    const { Pressable, Text } = jest.requireActual<typeof import('react-native')>('react-native');

    return (
      <Pressable testID={testID} onPress={() => onPress(booking)}>
        <Text>{booking.parkingTitle ?? booking.id}</Text>
        <Text testID={`${testID}-photo`}>{booking.thumbnailUrl ?? ''}</Text>
      </Pressable>
    );
  },
}));

jest.mock('@/components/bookings/bookings-past-item', () => ({
  BookingsPastItem: ({
    booking,
    bookAgainTestID,
    onBookAgainPress,
    onViewDetailsPress,
    testID,
    viewDetailsTestID,
  }: {
    booking: { id: string; parkingTitle: string; thumbnailUrl?: string | null };
    bookAgainTestID: string;
    onBookAgainPress: (booking: unknown) => void;
    onViewDetailsPress: (booking: unknown) => void;
    testID: string;
    viewDetailsTestID: string;
  }) => {
    const { Pressable, Text, View } =
      jest.requireActual<typeof import('react-native')>('react-native');

    return (
      <View testID={testID}>
        <Text>{booking.parkingTitle}</Text>
        <Text testID={`${testID}-photo`}>{booking.thumbnailUrl ?? ''}</Text>
        <Pressable testID={bookAgainTestID} onPress={() => onBookAgainPress(booking)}>
          <Text>Book Again</Text>
        </Pressable>
        <Pressable testID={viewDetailsTestID} onPress={() => onViewDetailsPress(booking)}>
          <Text>View Details</Text>
        </Pressable>
      </View>
    );
  },
}));

jest.mock('@/components/bookings/bookings-owner-item', () => ({
  BookingsOwnerItem: ({
    booking,
    confirmTestID,
    messageTestID,
    onConfirm,
    onMessageDriver,
    onReject,
    rejectTestID,
    testID,
  }: {
    booking: { id: string; renterName?: string; thumbnailUrl?: string | null };
    confirmTestID: string;
    messageTestID: string;
    onConfirm: (bookingId: string) => void;
    onMessageDriver: (booking: unknown) => void;
    onReject: (bookingId: string) => void;
    rejectTestID: string;
    testID: string;
  }) => {
    const { Pressable, Text, View } =
      jest.requireActual<typeof import('react-native')>('react-native');

    return (
      <View testID={testID}>
        <Text>{booking.renterName ?? booking.id}</Text>
        <Text testID={`${testID}-photo`}>{booking.thumbnailUrl ?? ''}</Text>
        <Pressable testID={confirmTestID} onPress={() => onConfirm(booking.id)}>
          <Text>Confirm</Text>
        </Pressable>
        <Pressable testID={rejectTestID} onPress={() => onReject(booking.id)}>
          <Text>Reject</Text>
        </Pressable>
        <Pressable testID={messageTestID} onPress={() => onMessageDriver(booking)}>
          <Text>Message</Text>
        </Pressable>
      </View>
    );
  },
}));

jest.mock('@/components/bookings/bookings-empty-state', () => ({
  BookingsEmptyState: () => {
    const { Text } = jest.requireActual<typeof import('react-native')>('react-native');

    return <Text testID="bookings-empty-state">No upcoming bookings</Text>;
  },
}));

const mockUseOwnerMode = useOwnerMode as jest.MockedFunction<typeof useOwnerMode>;

const ACTIVE_BOOKING: ActiveBooking = {
  addressDetail: '',
  addressShort: 'Active address',
  endTime: '2026-05-23T11:00:00.000Z',
  entryCode: '1234',
  id: 'active-1',
  latitude: 37.7761,
  longitude: -122.4189,
  hostId: 'owner-1',
  hostAvatarUrl: null,
  hostIsOnline: true,
  hostName: 'Owner One',
  parkingId: 'parking-active',
  parkingTitle: 'Active Garage',
  thumbnailUrl: 'active-photo-id',
};

const UPCOMING_BOOKINGS: UpcomingBooking[] = [
  {
    addressShort: 'Upcoming address',
    endTime: '2026-05-24T12:00:00.000Z',
    id: 'upcoming-1',
    parkingId: 'parking-upcoming',
    parkingTitle: 'Upcoming Garage',
    price: 12,
    startTime: '2026-05-24T10:00:00.000Z',
    status: 'confirmed',
    thumbnailUrl: 'https://cdn.test/upcoming.png',
  },
  {
    addressShort: 'Second active address',
    endTime: '2026-05-23T12:00:00.000Z',
    id: 'active-secondary',
    parkingId: 'parking-secondary',
    parkingTitle: 'Second Active Garage',
    price: 9,
    startTime: '2026-05-23T10:00:00.000Z',
    status: 'active',
    thumbnailUrl: null,
  },
];

const PAST_BOOKINGS: PastBooking[] = [
  {
    id: 'past-completed',
    addressFull: '123 Main St, Downtown District',
    parkingId: 'parking-1',
    parkingTitle: 'Completed Garage',
    status: 'completed',
    startTime: '2026-05-20T10:00:00.000Z',
    endTime: '2026-05-20T12:00:00.000Z',
    thumbnailUrl: null,
  },
  {
    id: 'past-canceled',
    addressFull: '456 Pine St',
    parkingId: 'parking-2',
    parkingTitle: 'Canceled Garage',
    status: 'canceled',
    startTime: '2026-05-21T10:00:00.000Z',
    endTime: '2026-05-21T12:00:00.000Z',
    thumbnailUrl: 'past-photo-id',
  },
];

const OWNER_BOOKINGS: OwnerBooking[] = [
  {
    id: 'owner-request',
    parkingId: 'parking-owner-request',
    parkingTitle: 'Owner request parking',
    renterId: 'renter-1',
    renterName: 'Pending Renter',
    startTime: '2026-05-24T10:00:00.000Z',
    endTime: '2026-05-24T12:00:00.000Z',
    price: 12,
    status: 'pending',
    thumbnailUrl: 'owner-photo-id',
  },
  {
    id: 'owner-confirmed',
    parkingId: 'parking-owner-confirmed',
    parkingTitle: 'Owner confirmed parking',
    renterId: 'renter-2',
    renterName: 'Confirmed Renter',
    startTime: '2026-05-25T10:00:00.000Z',
    endTime: '2026-05-25T12:00:00.000Z',
    price: 14,
    status: 'confirmed',
    thumbnailUrl: 'https://cdn.test/owner-confirmed.png',
  },
  {
    id: 'owner-completed',
    parkingId: 'parking-owner-completed',
    parkingTitle: 'Owner completed parking',
    renterId: '',
    renterName: 'Completed Renter',
    startTime: '2026-05-20T10:00:00.000Z',
    endTime: '2026-05-20T12:00:00.000Z',
    price: 10,
    status: 'completed',
    thumbnailUrl: null,
  },
];

function mockOwnerMode(isOwnerMode: boolean) {
  mockUseOwnerMode.mockReturnValue({ isOwnerMode, userId: 'user-1' });
}

function renderBookings() {
  const store = configureStore({
    reducer: { auth: authReducer, theme: themeReducer },
    preloadedState: {
      auth: {
        status: 'authenticated' as const,
        user: {
          id: 'user-1',
          email: 'user@parkly.app',
          firstname: 'Test',
          lastname: 'User',
          role: 'normal_user' as const,
        },
        accessToken: 'token',
        refreshToken: 'refresh',
        profileModePreferences: {},
        error: null,
        isHydrated: true,
      },
      theme: {
        appearancePreference: 'dark' as const,
        hasCustomAppearancePreference: false,
      },
    },
  });

  return render(
    <Provider store={store}>
      <BookingsScreen />
    </Provider>,
  );
}

describe('BookingsScreen', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    jest.spyOn(Alert, 'alert').mockImplementation(() => undefined);
    mockOwnerMode(false);
    mockDispatch.mockResolvedValue({ data: 'https://cdn.test/resolved-photo.png' });
    mockGetActiveBooking.mockResolvedValue(ACTIVE_BOOKING);
    mockGetUpcomingBookings.mockResolvedValue(UPCOMING_BOOKINGS);
    mockGetPastBookings.mockResolvedValue(PAST_BOOKINGS);
    mockGetOwnerBookings.mockResolvedValue(OWNER_BOOKINGS);
    mockConfirmOwnerBooking.mockResolvedValue(undefined);
    mockRejectOwnerBooking.mockResolvedValue(undefined);
    mockGetOrCreateConversation.mockResolvedValue({ id: 'conversation-1' });
  });

  it('loads driver bookings, resolves photos, and routes primary actions', async () => {
    renderBookings();

    await waitFor(() => {
      expect(screen.getByTestId('booking-active-card-active-1')).toBeTruthy();
      expect(screen.getByText('More Bookings')).toBeTruthy();
    });
    expect(screen.getByTestId('booking-active-card-active-1-photo').props.children).toBe(
      'https://cdn.test/resolved-photo.png',
    );
    expect(screen.getByTestId('booking-upcoming-item-upcoming-1-photo').props.children).toBe(
      'https://cdn.test/upcoming.png',
    );

    fireEvent.press(screen.getByTestId('booking-active-details-active-1'));
    expect(mockPush).toHaveBeenCalledWith({
      pathname: '/booking/[id]',
      params: { id: 'active-1' },
    });

    fireEvent.press(screen.getByTestId('booking-active-contact-active-1'));
    await waitFor(() => {
      expect(mockGetOrCreateConversation).toHaveBeenCalledWith('owner-1');
      expect(mockPush).toHaveBeenCalledWith('/chat/conversation-1');
    });

    fireEvent.press(screen.getByTestId('booking-upcoming-item-upcoming-1'));
    expect(mockPush).toHaveBeenCalledWith({
      pathname: '/booking/[id]',
      params: { id: 'upcoming-1' },
    });
  });

  it('reads host ids from active bookings defensively', () => {
    expect(readBookingHostId(null)).toBeNull();
    expect(readBookingHostId({ id: 'active-without-host' } as typeof ACTIVE_BOOKING)).toBeNull();
    expect(readBookingHostId({ ...ACTIVE_BOOKING, hostId: '  ' })).toBeNull();
    expect(readBookingHostId(ACTIVE_BOOKING)).toBe('owner-1');
  });

  it('keeps fallback thumbnails when photo id resolution returns no url', async () => {
    mockDispatch.mockResolvedValueOnce({ data: '' });

    renderBookings();

    await waitFor(() => {
      expect(screen.getByTestId('booking-active-card-active-1-photo').props.children).toBe(
        'active-photo-id',
      );
    });
  });

  it('renders the driver empty state and contact-owner guard branches', async () => {
    mockGetActiveBooking.mockResolvedValueOnce(null);
    mockGetUpcomingBookings.mockResolvedValueOnce([]);
    mockGetPastBookings.mockResolvedValueOnce([]);

    renderBookings();

    await waitFor(() => {
      expect(screen.getByTestId('bookings-empty-state')).toBeTruthy();
    });

    mockGetActiveBooking.mockResolvedValueOnce({ ...ACTIVE_BOOKING, hostId: '   ' });
    renderBookings();

    await waitFor(() => {
      expect(screen.getByTestId('booking-active-contact-active-1')).toBeTruthy();
    });
    fireEvent.press(screen.getByTestId('booking-active-contact-active-1'));

    expect(Alert.alert).toHaveBeenCalledWith(
      'Unable to open chat',
      'Owner information is unavailable for this booking.',
    );
  });

  it('renders upcoming content without an active booking', async () => {
    mockGetActiveBooking.mockResolvedValueOnce(null);
    mockGetUpcomingBookings.mockResolvedValueOnce([
      {
        ...UPCOMING_BOOKINGS[0],
        id: 'upcoming-only',
        status: 'confirmed',
        thumbnailUrl: null,
      },
    ]);

    renderBookings();

    await waitFor(() => {
      expect(screen.queryByText('Active Now')).toBeNull();
      expect(screen.getByTestId('booking-upcoming-item-upcoming-only')).toBeTruthy();
    });
  });

  it('renders an active booking without secondary upcoming bookings', async () => {
    mockGetUpcomingBookings.mockResolvedValueOnce([]);

    renderBookings();

    await waitFor(() => {
      expect(screen.getByText('Active Now')).toBeTruthy();
      expect(screen.queryByText('Upcoming')).toBeTruthy();
      expect(screen.queryByTestId('booking-upcoming-item-upcoming-1')).toBeNull();
    });
  });

  it('renders the default empty past-bookings copy', async () => {
    mockGetPastBookings.mockResolvedValueOnce([]);

    renderBookings();

    await waitFor(() => {
      expect(screen.getByTestId('bookings-driver-tab-past')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('bookings-driver-tab-past'));

    expect(screen.getByText('No  bookings yet.')).toBeTruthy();
  });

  it('filters past bookings and routes book-again and detail actions', async () => {
    renderBookings();

    fireEvent.press(screen.getByTestId('bookings-driver-tab-past'));

    await waitFor(() => {
      expect(screen.getByTestId('booking-past-item-past-completed')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('bookings-past-filter-completed'));
    expect(screen.getByTestId('booking-past-item-past-completed')).toBeTruthy();
    expect(screen.queryByTestId('booking-past-item-past-canceled')).toBeNull();

    fireEvent.press(screen.getByTestId('booking-past-book-again-past-completed'));
    expect(mockPush).toHaveBeenCalledWith({
      pathname: '/booking/book-now',
      params: {
        addressShort: '123 Main St, Downtown District',
        id: 'parking-1',
        parkingId: 'parking-1',
        photoUrl: '',
        title: 'Completed Garage',
      },
    });

    fireEvent.press(screen.getByTestId('booking-past-details-past-completed'));
    expect(mockPush).toHaveBeenCalledWith({
      pathname: '/booking/[id]',
      params: { id: 'past-completed' },
    });

    fireEvent.press(screen.getByTestId('bookings-past-filter-rejected'));
    expect(screen.getByText('No rejected bookings yet.')).toBeTruthy();
  });

  it('shows and retries a driver loading error', async () => {
    mockGetActiveBooking.mockRejectedValueOnce(new Error('Bookings offline'));
    mockGetActiveBooking.mockResolvedValueOnce(null);
    mockGetUpcomingBookings.mockResolvedValueOnce([]).mockResolvedValueOnce([]);
    mockGetPastBookings.mockResolvedValueOnce([]).mockResolvedValueOnce([]);

    renderBookings();

    await waitFor(() => {
      expect(screen.getByTestId('bookings-error')).toBeTruthy();
      expect(screen.getByText('Bookings offline')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('bookings-retry-button'));

    await waitFor(() => {
      expect(screen.getByTestId('bookings-empty-state')).toBeTruthy();
    });
  });

  it('shows an alert when contacting an owner fails', async () => {
    mockGetOrCreateConversation.mockRejectedValueOnce(new Error('Chat offline'));

    renderBookings();

    await waitFor(() => {
      expect(screen.getByTestId('booking-active-contact-active-1')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('booking-active-contact-active-1'));

    await waitFor(() => {
      expect(Alert.alert).toHaveBeenCalledWith(
        'Unable to open chat',
        'Please try again in a moment.',
      );
    });
  });

  it('loads owner bookings and handles owner actions', async () => {
    mockOwnerMode(true);
    renderBookings();

    await waitFor(() => {
      expect(screen.getByText('Requests (1)')).toBeTruthy();
      expect(screen.getByTestId('bookings-owner-item-owner-request')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('bookings-owner-message-owner-request'));
    await waitFor(() => {
      expect(mockGetOrCreateConversation).toHaveBeenCalledWith('renter-1');
      expect(mockPush).toHaveBeenCalledWith('/chat/conversation-1');
    });

    fireEvent.press(screen.getByTestId('bookings-owner-confirm-owner-request'));
    await waitFor(() => {
      expect(mockConfirmOwnerBooking).toHaveBeenCalledWith('owner-request');
      expect(screen.getByTestId('bookings-owner-tab-upcoming').props.accessibilityState).toEqual({
        selected: true,
      });
    });

    fireEvent.press(screen.getByTestId('bookings-owner-tab-requests'));
    fireEvent.press(screen.getByTestId('bookings-owner-reject-owner-request'));
    await waitFor(() => {
      expect(mockRejectOwnerBooking).toHaveBeenCalledWith('owner-request');
      expect(screen.getByTestId('bookings-owner-tab-past').props.accessibilityState).toEqual({
        selected: true,
      });
    });
  });

  it('shows the owner loading state while owner bookings are pending', async () => {
    mockOwnerMode(true);
    mockGetOwnerBookings.mockReturnValue(new Promise(() => undefined));

    renderBookings();

    expect(screen.getByTestId('bookings-loading')).toBeTruthy();
  });

  it('shows an owner loading error', async () => {
    mockOwnerMode(true);
    mockGetOwnerBookings.mockRejectedValueOnce(new Error('Owner bookings offline'));

    renderBookings();

    await waitFor(() => {
      expect(screen.getByTestId('bookings-error')).toBeTruthy();
      expect(screen.getByText('Owner bookings offline')).toBeTruthy();
    });
  });

  it('shows owner empty states and ignores invalid owner actions', async () => {
    mockOwnerMode(true);
    mockGetOwnerBookings.mockResolvedValue([]);

    renderBookings();

    await waitFor(() => {
      expect(screen.getByText('No pending requests.')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('bookings-owner-tab-upcoming'));
    expect(screen.getByText('No upcoming bookings.')).toBeTruthy();

    fireEvent.press(screen.getByTestId('bookings-owner-tab-past'));
    expect(screen.getByText('No past bookings.')).toBeTruthy();
  });

  it('reloads when owner actions are invoked for non-pending bookings', async () => {
    mockOwnerMode(true);
    renderBookings();

    await waitFor(() => {
      expect(screen.getByTestId('bookings-owner-tab-upcoming')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('bookings-owner-tab-upcoming'));
    fireEvent.press(screen.getByTestId('bookings-owner-confirm-owner-confirmed'));

    await waitFor(() => {
      expect(screen.getByTestId('bookings-owner-reject-owner-confirmed')).toBeTruthy();
    });
    fireEvent.press(screen.getByTestId('bookings-owner-reject-owner-confirmed'));

    await waitFor(() => {
      expect(mockGetOwnerBookings).toHaveBeenCalledTimes(3);
    });
    expect(mockConfirmOwnerBooking).not.toHaveBeenCalled();
    expect(mockRejectOwnerBooking).not.toHaveBeenCalled();
  });

  it('surfaces owner action and message failures', async () => {
    mockOwnerMode(true);
    mockConfirmOwnerBooking.mockRejectedValueOnce(new Error('Confirm failed'));
    mockGetOrCreateConversation.mockRejectedValueOnce(new Error('Chat failed'));

    renderBookings();

    await waitFor(() => {
      expect(screen.getByTestId('bookings-owner-item-owner-request')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('bookings-owner-message-owner-request'));
    await waitFor(() => {
      expect(Alert.alert).toHaveBeenCalledWith(
        'Unable to open chat',
        'Please try again in a moment.',
      );
    });

    fireEvent.press(screen.getByTestId('bookings-owner-confirm-owner-request'));

    await waitFor(() => {
      expect(screen.getByTestId('bookings-owner-action-error')).toBeTruthy();
      expect(screen.getByText('Confirm failed')).toBeTruthy();
    });

    fireEvent.press(screen.getByLabelText('Dismiss error'));
    await waitFor(() => {
      expect(screen.queryByTestId('bookings-owner-action-error')).toBeNull();
    });
  });

  it('surfaces owner rejection failures', async () => {
    mockOwnerMode(true);
    mockRejectOwnerBooking.mockRejectedValueOnce(new Error('Reject failed'));

    renderBookings();

    await waitFor(() => {
      expect(screen.getByTestId('bookings-owner-reject-owner-request')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('bookings-owner-reject-owner-request'));

    await waitFor(() => {
      expect(screen.getByTestId('bookings-owner-action-error')).toBeTruthy();
      expect(screen.getByText('Reject failed')).toBeTruthy();
    });
  });

  it('skips owner chat when a past booking has no renter id', async () => {
    mockOwnerMode(true);
    renderBookings();

    await waitFor(() => {
      expect(screen.getByTestId('bookings-owner-tab-past')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('bookings-owner-tab-past'));
    fireEvent.press(screen.getByTestId('bookings-owner-message-owner-completed'));

    expect(mockGetOrCreateConversation).not.toHaveBeenCalled();
  });
});
