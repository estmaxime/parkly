import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { StyleSheet } from 'react-native';

import { AuthErrorBanner } from '@/components/auth/auth-error-banner';
import { AuthFieldError } from '@/components/auth/auth-field-error';
import { BookingsActiveHeroCard } from '@/components/bookings/bookings-active-hero-card';
import { BookingsEmptyState } from '@/components/bookings/bookings-empty-state';
import { BookingsOwnerItem } from '@/components/bookings/bookings-owner-item';
import { BookingsPastItem } from '@/components/bookings/bookings-past-item';
import { BookingsUpcomingItem } from '@/components/bookings/bookings-upcoming-item';
import { ChatAvatar } from '@/components/chat/chat-avatar';
import { getParklyTheme, type ParklyThemePalette } from '@/constants/theme';
import type {
  ActiveBooking,
  OwnerBooking,
  PastBooking,
  UpcomingBooking,
} from '@/services/bookings';

const mockCanOpenURL = jest.fn();
const mockOpenURL = jest.fn();
const mockUseParklyTheme = jest.fn();

jest.mock('react-native', () => {
  const ReactActual = jest.requireActual<typeof import('react')>('react');
  const actual = jest.requireActual<typeof import('react-native')>('react-native');

  const Pressable = ({
    children,
    style,
    ...props
  }: {
    children?: React.ReactNode;
    style?: ((state: { pressed: boolean }) => unknown) | unknown;
  }) =>
    ReactActual.createElement(
      actual.View,
      {
        ...props,
        pressableStyle: style,
        style: typeof style === 'function' ? style({ pressed: false }) : style,
      },
      children,
    );

  return new Proxy(actual, {
    get(target, property, receiver) {
      if (property === 'Pressable') {
        return Pressable;
      }

      return Reflect.get(target, property, receiver);
    },
  });
});

jest.mock('expo-image', () => ({
  Image: 'Image',
}));

jest.mock('expo-linking', () => ({
  canOpenURL: (...args: unknown[]) => mockCanOpenURL(...args),
  openURL: (...args: unknown[]) => mockOpenURL(...args),
}));

jest.mock('react-native-maps', () => {
  const ReactActual = jest.requireActual<typeof import('react')>('react');
  const { View } = jest.requireActual<typeof import('react-native')>('react-native');

  return {
    __esModule: true,
    default: ({ children, ...props }: { children?: React.ReactNode }) =>
      ReactActual.createElement(View, { ...props, testID: 'mock-map-view' }, children),
    Marker: ({ children, ...props }: { children?: React.ReactNode }) =>
      ReactActual.createElement(View, { ...props, testID: 'mock-map-marker' }, children),
  };
});

jest.mock('@/hooks/use-parkly-theme', () => ({
  useParklyTheme: () => mockUseParklyTheme(),
}));

const baseTheme = (): ParklyThemePalette => ({ ...getParklyTheme('dark') });

const activeBooking = (overrides: Partial<ActiveBooking> = {}): ActiveBooking => ({
  addressDetail: 'Level 2',
  addressShort: '123 Main St',
  endTime: '2026-04-20T11:00:03.000Z',
  entryCode: 'GATE42',
  hostAvatarUrl: null,
  hostId: 'host-1',
  hostIsOnline: true,
  hostName: 'Host User',
  id: 'active-1',
  latitude: 48.1486,
  longitude: 17.1077,
  parkingId: 'parking-1',
  parkingTitle: 'Central Garage',
  thumbnailUrl: null,
  ...overrides,
});

const upcomingBooking = (overrides: Partial<UpcomingBooking> = {}): UpcomingBooking => ({
  addressShort: '456 Pine St',
  endTime: '2026-04-21T13:30:00.000Z',
  id: 'upcoming-1',
  parkingId: 'parking-1',
  parkingTitle: 'Upcoming Garage',
  price: 14.5,
  startTime: '2026-04-21T12:00:00.000Z',
  status: 'confirmed',
  thumbnailUrl: null,
  ...overrides,
});

const pastBooking = (overrides: Partial<PastBooking> = {}): PastBooking => ({
  addressFull: '789 Oak Ave',
  endTime: '2026-04-19T12:30:00.000Z',
  id: 'past-1',
  parkingId: 'parking-1',
  parkingTitle: 'Past Garage',
  startTime: '2026-04-19T11:00:00.000Z',
  status: 'completed',
  thumbnailUrl: null,
  ...overrides,
});

const ownerBooking = (overrides: Partial<OwnerBooking> = {}): OwnerBooking => ({
  endTime: '2026-04-21T12:30:00.000Z',
  id: 'owner-1',
  parkingId: 'parking-1',
  parkingTitle: 'Owner Garage',
  price: 18.25,
  renterId: 'renter-1',
  renterName: 'Renter One',
  startTime: '2026-04-21T11:00:00.000Z',
  status: 'pending',
  thumbnailUrl: null,
  ...overrides,
});

function expectPressedOpacity(testID: string, pressedOpacity: number) {
  const pressableStyle = screen.getByTestId(testID).props.pressableStyle;

  expect(typeof pressableStyle).toBe('function');
  expect(pressableStyle({ pressed: true })).toEqual(
    expect.objectContaining({ opacity: pressedOpacity }),
  );
  expect(pressableStyle({ pressed: false })).toEqual(expect.objectContaining({ opacity: 1 }));
  expect(StyleSheet.flatten(screen.getByTestId(testID).props.style)).toEqual(
    expect.objectContaining({ opacity: 1 }),
  );
}

describe('auth component coverage', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockUseParklyTheme.mockReturnValue({ theme: baseTheme() });
  });

  it('renders field errors only when a message is present', () => {
    const { rerender } = render(<AuthFieldError />);

    expect(screen.queryByText('Required')).toBeNull();

    rerender(<AuthFieldError message="Required" />);

    expect(screen.getByText('Required')).toBeTruthy();
  });

  it('passes defaults and rich actions through the auth error banner', () => {
    const onAction = jest.fn();
    const onDismiss = jest.fn();
    const error = {
      message: 'Please correct the highlighted fields.',
      status: 422,
    };

    const { rerender } = render(
      <AuthErrorBanner
        error={error}
        fallbackTitle="Sign in failed"
        onDismiss={onDismiss}
        testID="auth-error"
      />,
    );

    expect(screen.getByText('Check the highlighted fields')).toBeTruthy();
    expect(screen.getByText(error.message)).toBeTruthy();

    rerender(
      <AuthErrorBanner
        actionLabel="Try again"
        details={['Email: Invalid', 'Password: Too short']}
        error={{ message: 'Network failed', code: 'FETCH_ERROR' }}
        fallbackTitle="Register failed"
        isTablet
        onAction={onAction}
        onDismiss={onDismiss}
        testID="auth-error"
      />,
    );

    fireEvent.press(screen.getByText('Try again'));
    fireEvent.press(screen.getByLabelText('Dismiss error'));

    expect(screen.getByText('Connection problem')).toBeTruthy();
    expect(screen.getByText('Email: Invalid')).toBeTruthy();
    expect(onAction).toHaveBeenCalledTimes(1);
    expect(onDismiss).toHaveBeenCalledTimes(1);
  });
});

describe('bookings component coverage', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockCanOpenURL.mockResolvedValue(false);
    mockOpenURL.mockResolvedValue(undefined);
    mockUseParklyTheme.mockReturnValue({ theme: baseTheme() });
  });

  it('renders the empty bookings state', () => {
    render(<BookingsEmptyState />);

    expect(screen.getByText('No booking requests')).toBeTruthy();
    expect(screen.getByText('New booking requests from drivers will appear here.')).toBeTruthy();
  });

  it('renders and updates the active hero with coordinates and custom actions', () => {
    jest.useFakeTimers();
    jest.setSystemTime(new Date('2026-04-20T11:00:00.000Z'));

    const onContactPress = jest.fn();
    const onDetailsPress = jest.fn();
    const onNavigatePress = jest.fn();
    const { unmount } = render(
      <BookingsActiveHeroCard
        booking={activeBooking()}
        contactTestID="active-contact"
        detailsTestID="active-details"
        navigateTestID="active-navigate"
        onContactPress={onContactPress}
        onDetailsPress={onDetailsPress}
        onNavigatePress={onNavigatePress}
        testID="active-card"
      />,
    );

    expect(screen.getByTestId('mock-map-view')).toBeTruthy();
    expect(screen.getByTestId('mock-map-marker')).toBeTruthy();
    expect(screen.getByText('GATE42')).toBeTruthy();
    expect(screen.getByText('00:00:03')).toBeTruthy();

    expectPressedOpacity('active-details', 0.9);
    expectPressedOpacity('active-navigate', 0.8);
    expectPressedOpacity('active-contact', 0.8);

    fireEvent.press(screen.getByTestId('active-details'));
    fireEvent.press(screen.getByTestId('active-navigate'));
    fireEvent.press(screen.getByTestId('active-contact'));

    expect(onDetailsPress).toHaveBeenCalledTimes(1);
    expect(onNavigatePress).toHaveBeenCalledTimes(1);
    expect(onContactPress).toHaveBeenCalledTimes(1);

    act(() => {
      jest.advanceTimersByTime(1000);
    });

    expect(screen.getByText('00:00:02')).toBeTruthy();

    unmount();
    jest.useRealTimers();
  });

  it('falls back when an active booking has no usable coordinate', () => {
    render(
      <BookingsActiveHeroCard
        booking={activeBooking({
          addressDetail: '',
          entryCode: '',
          latitude: null,
          longitude: null,
        })}
        navigateTestID="active-navigate"
        testID="active-card"
      />,
    );

    expect(screen.queryByTestId('mock-map-view')).toBeNull();

    fireEvent.press(screen.getByTestId('active-navigate'));

    expect(mockCanOpenURL).not.toHaveBeenCalled();
    expect(mockOpenURL).not.toHaveBeenCalled();
  });

  it('opens external directions from the active hero when no override is provided', async () => {
    mockCanOpenURL.mockResolvedValueOnce(true);

    render(
      <BookingsActiveHeroCard
        booking={activeBooking()}
        navigateTestID="active-navigate"
        testID="active-card"
      />,
    );

    fireEvent.press(screen.getByTestId('active-navigate'));

    await waitFor(() => {
      expect(mockOpenURL).toHaveBeenCalledTimes(1);
    });
  });

  it('renders upcoming booking status and press branches', () => {
    const onPress = jest.fn();
    const { rerender } = render(
      <BookingsUpcomingItem
        booking={upcomingBooking({ thumbnailUrl: 'https://cdn.test/upcoming.jpg' })}
        onPress={onPress}
        testID="upcoming-item"
      />,
    );

    expect(screen.getByText('Confirmed')).toBeTruthy();
    expectPressedOpacity('upcoming-item', 0.85);

    fireEvent.press(screen.getByTestId('upcoming-item'));
    expect(onPress).toHaveBeenCalledWith(
      expect.objectContaining({ id: 'upcoming-1', status: 'confirmed' }),
    );

    rerender(
      <BookingsUpcomingItem
        booking={upcomingBooking({
          id: 'upcoming-active',
          status: 'active',
          thumbnailUrl: null,
        })}
        testID="upcoming-item"
      />,
    );

    expect(screen.getByText('Active')).toBeTruthy();
    expect(screen.getByText(/Ends/)).toBeTruthy();
    fireEvent.press(screen.getByTestId('upcoming-item'));

    rerender(
      <BookingsUpcomingItem
        booking={upcomingBooking({
          id: 'upcoming-pending',
          startTime: 'not-a-date',
          status: 'pending',
        })}
        testID="upcoming-item"
      />,
    );

    expect(screen.getByText('Pending')).toBeTruthy();
    expect(screen.getByText('Unavailable')).toBeTruthy();
  });

  it('renders past booking actions and status branches', () => {
    const onBookAgainPress = jest.fn();
    const onViewDetailsPress = jest.fn();
    const { rerender } = render(
      <BookingsPastItem
        bookAgainTestID="past-book-again"
        booking={pastBooking({ thumbnailUrl: 'https://cdn.test/past.jpg' })}
        onBookAgainPress={onBookAgainPress}
        onViewDetailsPress={onViewDetailsPress}
        testID="past-item"
        viewDetailsTestID="past-details"
      />,
    );

    expect(screen.getByText('COMPLETED')).toBeTruthy();
    expectPressedOpacity('past-details', 0.75);
    expectPressedOpacity('past-book-again', 0.75);

    fireEvent.press(screen.getByTestId('past-details'));
    fireEvent.press(screen.getByTestId('past-book-again'));

    expect(onViewDetailsPress).toHaveBeenCalledWith(expect.objectContaining({ id: 'past-1' }));
    expect(onBookAgainPress).toHaveBeenCalledWith(expect.objectContaining({ id: 'past-1' }));

    rerender(
      <BookingsPastItem
        booking={pastBooking({ id: 'past-canceled', status: 'canceled' })}
        testID="past-item"
        viewDetailsTestID="past-details"
      />,
    );

    expect(screen.getByText('CANCELED')).toBeTruthy();
    expect(screen.queryByText('Book Again')).toBeNull();
    fireEvent.press(screen.getByTestId('past-details'));

    rerender(
      <BookingsPastItem
        booking={pastBooking({ id: 'past-rejected', status: 'rejected' })}
        testID="past-item"
      />,
    );

    expect(screen.getByText('REJECTED')).toBeTruthy();
  });

  it('renders owner booking controls for pending and confirmed bookings', () => {
    const onConfirm = jest.fn();
    const onMessageDriver = jest.fn();
    const onReject = jest.fn();
    const { rerender } = render(
      <BookingsOwnerItem
        booking={ownerBooking()}
        confirmTestID="owner-confirm"
        messageTestID="owner-message"
        onConfirm={onConfirm}
        onMessageDriver={onMessageDriver}
        onReject={onReject}
        rejectTestID="owner-reject"
        testID="owner-item"
      />,
    );

    expect(screen.getByText('Pending')).toBeTruthy();
    expectPressedOpacity('owner-reject', 0.72);
    expectPressedOpacity('owner-confirm', 0.72);

    fireEvent.press(screen.getByTestId('owner-reject'));
    fireEvent.press(screen.getByTestId('owner-confirm'));

    expect(onReject).toHaveBeenCalledWith('owner-1');
    expect(onConfirm).toHaveBeenCalledWith('owner-1');

    rerender(
      <BookingsOwnerItem
        booking={ownerBooking({
          id: 'owner-confirmed',
          status: 'confirmed',
          thumbnailUrl: 'https://cdn.test/owner.jpg',
        })}
        confirmTestID="owner-confirm"
        messageTestID="owner-message"
        onConfirm={onConfirm}
        onMessageDriver={onMessageDriver}
        onReject={onReject}
        rejectTestID="owner-reject"
        testID="owner-item"
      />,
    );

    expect(screen.getByText('Confirmed')).toBeTruthy();
    expectPressedOpacity('owner-message', 0.72);

    fireEvent.press(screen.getByTestId('owner-message'));
    expect(onMessageDriver).toHaveBeenCalledWith(
      expect.objectContaining({ id: 'owner-confirmed' }),
    );
  });

  it('renders owner past statuses and danger color fallbacks', () => {
    const themeWithoutDangerAliases = {
      ...baseTheme(),
      dangerBackground: '',
      dangerText: '',
    };

    mockUseParklyTheme.mockReturnValue({ theme: themeWithoutDangerAliases });

    const props = {
      confirmTestID: 'owner-confirm',
      messageTestID: 'owner-message',
      onConfirm: jest.fn(),
      onMessageDriver: jest.fn(),
      onReject: jest.fn(),
      rejectTestID: 'owner-reject',
      testID: 'owner-item',
    };

    const { rerender } = render(<BookingsOwnerItem booking={ownerBooking()} {...props} />);

    fireEvent.press(screen.getByTestId('owner-reject'));
    expect(props.onReject).toHaveBeenCalledWith('owner-1');

    mockUseParklyTheme.mockReturnValue({ theme: baseTheme() });

    rerender(
      <BookingsOwnerItem
        booking={ownerBooking({ id: 'owner-completed', status: 'completed' })}
        {...props}
      />,
    );
    expect(screen.getByText('Completed')).toBeTruthy();

    rerender(
      <BookingsOwnerItem
        booking={ownerBooking({ id: 'owner-canceled', status: 'canceled' })}
        {...props}
      />,
    );
    expect(screen.getByText('Canceled')).toBeTruthy();

    rerender(
      <BookingsOwnerItem
        booking={ownerBooking({ id: 'owner-rejected', status: 'rejected' })}
        {...props}
      />,
    );
    expect(screen.getByText('Rejected')).toBeTruthy();
  });
});

describe('chat component coverage', () => {
  it('renders avatar initials and remote images', () => {
    const { rerender } = render(<ChatAvatar backgroundColor="#123456" initials="AB" size={20} />);

    expect(screen.getByText('AB')).toBeTruthy();

    rerender(
      <ChatAvatar
        avatarUrl="https://cdn.test/avatar.jpg"
        backgroundColor="#123456"
        initials="AB"
        size={48}
      />,
    );

    expect(screen.queryByText('AB')).toBeNull();
  });
});
