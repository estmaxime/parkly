import { configureStore } from '@reduxjs/toolkit';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Platform, View } from 'react-native';
import { Provider } from 'react-redux';

import TabLayout from '@/app/(tabs)/_layout';
import BookingsScreen from '@/app/(tabs)/bookings';
import InboxScreen from '@/app/(tabs)/inbox';
import TabsIndexRedirect from '@/app/(tabs)/index';
import { DEFAULT_APPEARANCE_PREFERENCE } from '@/constants/theme';
import type { AuthUserRole } from '@/services/auth/types';
import { authReducer, type AuthState } from '@/store/slices/auth-slice';
import { themeReducer } from '@/store/slices/theme-slice';

const mockRouterBack = jest.fn();
const mockRouterPush = jest.fn();
const mockRouterReplace = jest.fn();
const mockListThreads = jest.fn();
const mockSubscribe = jest.fn();

jest.mock('expo-router', () => {
  const React = jest.requireActual('react') as typeof import('react');
  const { Text, View } = jest.requireActual('react-native') as typeof import('react-native');

  const Tabs = ({
    children,
    initialRouteName,
  }: {
    children: React.ReactNode;
    initialRouteName?: string;
  }) => (
    <View testID="tabs-root" data-initial-route-name={initialRouteName}>
      {children}
    </View>
  );

  const TabScreen = ({
    name,
    options,
  }: {
    name: string;
    options?: {
      href?: string | null;
      tabBarButtonTestID?: string;
      tabBarIcon?: (props: { color: string }) => React.ReactNode;
      title?: string;
    };
  }) => {
    const isHidden = options?.href === null;
    const icon = !isHidden && options?.tabBarIcon ? options.tabBarIcon({ color: '#38FF14' }) : null;

    return (
      <View testID={`tabs-screen-${name}`}>
        {icon}
        {!isHidden && options?.title ? <Text>{options.title}</Text> : null}
        {!isHidden && options?.tabBarButtonTestID ? (
          <Text testID={options.tabBarButtonTestID} />
        ) : null}
        {isHidden ? <Text testID={`tabs-hidden-${name}`} /> : null}
      </View>
    );
  };

  Tabs.Screen = TabScreen;

  return {
    Tabs,
    Redirect: ({ href }: { href: string }) => <Text testID="tabs-index-redirect">{href}</Text>,
    useRouter: () => ({
      back: mockRouterBack,
      push: mockRouterPush,
      replace: mockRouterReplace,
    }),
  };
});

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

jest.mock('@/services/chat', () => ({
  getChatRepository: () => ({
    listThreads: (...args: unknown[]) => mockListThreads(...args),
    subscribe: (...args: unknown[]) => mockSubscribe(...args),
  }),
}));

function makeAuthState(role: AuthUserRole | null): AuthState {
  return {
    status: role ? 'authenticated' : 'idle',
    user: role
      ? {
          id: 'user-1',
          email: 'user@parkly.app',
          firstname: 'Test',
          lastname: 'User',
          role,
        }
      : null,
    accessToken: role ? 'access-token' : null,
    refreshToken: role ? 'refresh-token' : null,
    profileModePreferences: {},
    error: null,
    isHydrated: true,
  };
}

function setPlatformOS(os: typeof Platform.OS): void {
  Object.defineProperty(Platform, 'OS', {
    configurable: true,
    value: os,
  });
}

function renderWithRole(
  children: React.ReactNode,
  role: AuthUserRole | null = 'normal_user',
  profileModePreferences?: AuthState['profileModePreferences'],
) {
  const auth = makeAuthState(role);
  if (arguments.length >= 3) {
    auth.profileModePreferences = profileModePreferences as AuthState['profileModePreferences'];
  }

  const store = configureStore({
    reducer: {
      auth: authReducer,
      theme: themeReducer,
    },
    preloadedState: {
      auth,
      theme: {
        appearancePreference: DEFAULT_APPEARANCE_PREFERENCE,
        hasCustomAppearancePreference: false,
      },
    },
  });

  return render(<Provider store={store}>{children}</Provider>);
}

async function flushVirtualizedListUpdate() {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 100));
  });
}

describe('Tabs navigation shell', () => {
  afterEach(() => {
    setPlatformOS('ios');
  });

  it('contains Explore, Bookings, Inbox, and Profile tabs for non-admin users', () => {
    renderWithRole(<TabLayout />, 'normal_user');

    expect(screen.getByTestId('tabs-root').props['data-initial-route-name']).toBe('explore');
    expect(screen.getByTestId('tabs-screen-explore')).toBeTruthy();
    expect(screen.getByTestId('tabs-screen-bookings')).toBeTruthy();
    expect(screen.getByTestId('tabs-screen-inbox')).toBeTruthy();
    expect(screen.getByTestId('tabs-screen-profile')).toBeTruthy();
    expect(screen.getByTestId('tabs-hidden-admin')).toBeTruthy();

    expect(screen.getByTestId('tab-explore')).toBeTruthy();
    expect(screen.getByTestId('tab-bookings')).toBeTruthy();
    expect(screen.getByTestId('tab-inbox')).toBeTruthy();
    expect(screen.getByTestId('tab-profile')).toBeTruthy();
    expect(screen.getByTestId('tabs-hidden-index')).toBeTruthy();
    expect(screen.queryByTestId('tab-admin')).toBeNull();
  });

  it('shows only Admin and Profile tabs for admin users', () => {
    renderWithRole(<TabLayout />, 'admin');

    expect(screen.getByTestId('tabs-root').props['data-initial-route-name']).toBe('admin');
    expect(screen.getByTestId('tab-admin')).toBeTruthy();
    expect(screen.getByTestId('tab-profile')).toBeTruthy();
    expect(screen.getByTestId('tabs-hidden-explore')).toBeTruthy();
    expect(screen.getByTestId('tabs-hidden-bookings')).toBeTruthy();
    expect(screen.getByTestId('tabs-hidden-inbox')).toBeTruthy();
    expect(screen.queryByTestId('tab-explore')).toBeNull();
    expect(screen.queryByTestId('tab-bookings')).toBeNull();
    expect(screen.queryByTestId('tab-inbox')).toBeNull();
  });

  it('starts owners on their parking spots tab and hides driver-only tabs', () => {
    renderWithRole(<TabLayout />, 'parking_owner');

    expect(screen.getByTestId('tabs-root').props['data-initial-route-name']).toBe(
      'owner-parking-spots',
    );
    expect(screen.getByTestId('tab-owner-parking-spots')).toBeTruthy();
    expect(screen.getByTestId('tabs-hidden-explore')).toBeTruthy();
    expect(screen.queryByTestId('tab-explore')).toBeNull();
  });

  it('lets owners use driver mode when their preference asks for it', () => {
    renderWithRole(<TabLayout />, 'parking_owner', { 'user-1': 'driver' });

    expect(screen.getByTestId('tabs-root').props['data-initial-route-name']).toBe('explore');
    expect(screen.getByTestId('tab-explore')).toBeTruthy();
    expect(screen.getByTestId('tabs-hidden-owner-parking-spots')).toBeTruthy();
  });

  it('handles unauthenticated tab layout state without exposing privileged tabs', () => {
    renderWithRole(<TabLayout />, null);

    expect(screen.getByTestId('tabs-root').props['data-initial-route-name']).toBe('explore');
    expect(screen.getByTestId('tabs-hidden-admin')).toBeTruthy();
    expect(screen.getByTestId('tabs-hidden-owner-parking-spots')).toBeTruthy();
  });

  it('falls back to empty profile mode preferences and Android tab sizing', () => {
    setPlatformOS('android');
    renderWithRole(<TabLayout />, 'normal_user', undefined);

    expect(screen.getByTestId('tabs-root').props['data-initial-route-name']).toBe('explore');
    expect(screen.getByTestId('tab-bookings')).toBeTruthy();
  });

  it('redirects the tab index route to Explore for non-admin users', () => {
    renderWithRole(<TabsIndexRedirect />, 'normal_user');

    expect(screen.getByTestId('tabs-index-redirect').props.children).toBe('/explore');
  });

  it('redirects the tab index route to Admin for admin users', () => {
    renderWithRole(<TabsIndexRedirect />, 'admin');

    expect(screen.getByTestId('tabs-index-redirect').props.children).toBe('/admin');
  });
});

describe('Placeholder tab screens', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockListThreads.mockImplementation(() => new Promise<never>(() => undefined));
    mockSubscribe.mockReturnValue(jest.fn());
  });

  it('renders Bookings and Inbox screens', async () => {
    renderWithRole(
      <View>
        <BookingsScreen />
        <InboxScreen />
      </View>,
    );
    await flushVirtualizedListUpdate();

    expect(screen.getByTestId('bookings-screen')).toBeTruthy();
    expect(screen.getByTestId('inbox-screen')).toBeTruthy();
    expect(screen.getByText('Inbox')).toBeTruthy();
  });

  it('routes completed past bookings to the Book Now screen when Book Again is pressed', async () => {
    renderWithRole(<BookingsScreen />);
    fireEvent.press(screen.getByRole('tab', { name: /past/i }));

    await waitFor(() => {
      expect(screen.getAllByText('Book Again').length).toBeGreaterThan(0);
    });

    fireEvent.press(screen.getAllByText('Book Again')[0]!);

    expect(mockRouterPush).toHaveBeenCalledWith({
      pathname: '/booking/book-now',
      params: {
        addressShort: '123 Main St, Downtown District',
        id: 'parking-4',
        parkingId: 'parking-4',
        photoUrl: '',
        title: 'Downtown Lot A',
      },
    });
  });

  it('renders a retryable inbox error state when conversations fail to load', async () => {
    mockListThreads.mockRejectedValueOnce(new Error('Inbox offline'));

    renderWithRole(<InboxScreen />);

    await waitFor(() => {
      expect(screen.getByTestId('inbox-error-state')).toBeTruthy();
      expect(screen.getByText('Inbox offline')).toBeTruthy();
      expect(screen.getByTestId('inbox-retry-button')).toBeTruthy();
    });
    await flushVirtualizedListUpdate();
  });
});
