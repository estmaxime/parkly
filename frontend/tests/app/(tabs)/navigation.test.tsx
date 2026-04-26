import { configureStore } from '@reduxjs/toolkit';
import { render, screen } from '@testing-library/react-native';
import React from 'react';
import { View } from 'react-native';
import { Provider } from 'react-redux';

import TabLayout from '@/app/(tabs)/_layout';
import BookingsScreen from '@/app/(tabs)/bookings';
import InboxScreen from '@/app/(tabs)/inbox';
import TabsIndexRedirect from '@/app/(tabs)/index';
import { themeReducer } from '@/store/slices/theme-slice';

jest.mock('expo-router', () => {
  const React = jest.requireActual('react') as typeof import('react');
  const { Text, View } = jest.requireActual('react-native') as typeof import('react-native');

  const Tabs = ({ children }: { children: React.ReactNode }) => (
    <View testID="tabs-root">{children}</View>
  );

  const TabScreen = ({
    name,
    options,
  }: {
    name: string;
    options?: { href?: string | null; tabBarButtonTestID?: string; title?: string };
  }) => (
    <View testID={`tabs-screen-${name}`}>
      {options?.title ? <Text>{options.title}</Text> : null}
      {options?.tabBarButtonTestID ? <Text testID={options.tabBarButtonTestID} /> : null}
      {options?.href === null ? <Text testID={`tabs-hidden-${name}`} /> : null}
    </View>
  );

  Tabs.Screen = TabScreen;

  return {
    Tabs,
    Redirect: ({ href }: { href: string }) => <Text testID="tabs-index-redirect">{href}</Text>,
    useRouter: () => ({ replace: jest.fn(), push: jest.fn(), back: jest.fn() }),
  };
});

function renderWithTheme(children: React.ReactNode) {
  const store = configureStore({
    reducer: {
      theme: themeReducer,
    },
  });

  return render(<Provider store={store}>{children}</Provider>);
}

describe('Tabs navigation shell', () => {
  it('contains Explore, Bookings, Inbox, and Profile tabs', () => {
    renderWithTheme(<TabLayout />);

    expect(screen.getByTestId('tabs-screen-explore')).toBeTruthy();
    expect(screen.getByTestId('tabs-screen-bookings')).toBeTruthy();
    expect(screen.getByTestId('tabs-screen-inbox')).toBeTruthy();
    expect(screen.getByTestId('tabs-screen-profile')).toBeTruthy();

    expect(screen.getByTestId('tab-explore')).toBeTruthy();
    expect(screen.getByTestId('tab-bookings')).toBeTruthy();
    expect(screen.getByTestId('tab-inbox')).toBeTruthy();
    expect(screen.getByTestId('tab-profile')).toBeTruthy();
    expect(screen.getByTestId('tabs-hidden-index')).toBeTruthy();
  });

  it('redirects the tab index route to Explore', () => {
    render(<TabsIndexRedirect />);

    expect(screen.getByTestId('tabs-index-redirect').props.children).toBe('/explore');
  });
});

describe('Placeholder tab screens', () => {
  it('renders Bookings and Inbox placeholders', () => {
    renderWithTheme(
      <View>
        <BookingsScreen />
        <InboxScreen />
      </View>,
    );

    expect(screen.getByTestId('bookings-screen')).toBeTruthy();
    expect(screen.getByTestId('bookings-placeholder')).toBeTruthy();
    expect(screen.getByTestId('inbox-screen')).toBeTruthy();
    expect(screen.getByTestId('inbox-placeholder')).toBeTruthy();
  });
});
