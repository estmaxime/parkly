import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import CreateListingScreen from '@/app/parking/create-listing';
import { themeReducer } from '@/store/slices/theme-slice';

const mockBack = jest.fn();

jest.mock('expo-router', () => ({
  useRouter: () => ({ back: mockBack }),
}));

jest.mock('expo-image-picker', () => ({
  requestMediaLibraryPermissionsAsync: jest.fn(),
  launchImageLibraryAsync: jest.fn(),
  UIImagePickerPreferredAssetRepresentationMode: {
    Compatible: 'Compatible',
  },
}));

jest.mock('react-native-maps', () => {
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const React = require('react');
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const { View } = require('react-native');

  const MockMapView = (props: Record<string, unknown>) => (
    <View {...props} testID="mock-map-view" />
  );
  const Marker = ({ children }: { children?: React.ReactNode }) => <View>{children}</View>;

  return {
    __esModule: true,
    default: MockMapView,
    Marker,
  };
});

jest.mock('react-native-safe-area-context', () => {
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const React = require('react');
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const { View } = require('react-native');

  return {
    SafeAreaView: ({ children, ...props }: React.ComponentProps<typeof View>) => (
      <View {...props}>{children}</View>
    ),
    useSafeAreaInsets: () => ({
      top: 0,
      right: 0,
      bottom: 0,
      left: 0,
    }),
  };
});

function renderCreateListingScreen() {
  const store = configureStore({
    reducer: { theme: themeReducer },
    preloadedState: {
      theme: {
        appearancePreference: 'dark' as const,
        hasCustomAppearancePreference: false,
      },
    },
  });

  return render(
    <Provider store={store}>
      <CreateListingScreen />
    </Provider>,
  );
}

describe('CreateListingScreen', () => {
  beforeEach(() => {
    jest.clearAllMocks();
  });

  it('starts with an empty address field and no resolved map preview', () => {
    renderCreateListingScreen();

    expect(screen.getByTestId('create-listing-address-input').props.value).toBe('');
    expect(screen.queryByText('128 Garden District, Toronto')).toBeNull();
    expect(screen.getByTestId('create-listing-map-placeholder')).toBeTruthy();
    expect(screen.queryByTestId('mock-map-view')).toBeNull();
  });

  it('clears the resolved map preview when the address text changes', () => {
    renderCreateListingScreen();

    fireEvent.changeText(screen.getByTestId('create-listing-address-input'), '123 Main St');

    expect(screen.getByTestId('create-listing-address-input').props.value).toBe('123 Main St');
    expect(screen.getByTestId('create-listing-map-placeholder')).toBeTruthy();
  });

  it('shows a banner when the user tries to submit without photos', () => {
    renderCreateListingScreen();

    fireEvent.press(screen.getByTestId('create-listing-submit-button'));

    expect(screen.getByTestId('create-listing-error')).toBeTruthy();
    expect(screen.getByText('Add at least one photo of your parking spot.')).toBeTruthy();
  });
});
