import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import * as ImagePicker from 'expo-image-picker';
import React from 'react';
import { Provider } from 'react-redux';

import CreateListingScreen from '@/app/parking/create-listing';
import { config as mockEnvConfig } from '@/config/env';
import { useDevice } from '@/hooks/use-device';
import { resolveSearchCoordinate } from '@/services/geocoding';
import { createParkingListing } from '@/services/parking';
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

jest.mock('@/hooks/use-device', () => ({
  useDevice: jest.fn(),
}));

jest.mock('@/services/geocoding', () => ({
  resolveSearchCoordinate: jest.fn(),
}));

jest.mock('@/services/parking', () => ({
  createParkingListing: jest.fn(),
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

const mockUseDevice = useDevice as jest.MockedFunction<typeof useDevice>;
const mockResolveSearchCoordinate = resolveSearchCoordinate as jest.MockedFunction<
  typeof resolveSearchCoordinate
>;
const mockCreateParkingListing = createParkingListing as jest.MockedFunction<
  typeof createParkingListing
>;
const mockRequestMediaLibraryPermissionsAsync =
  ImagePicker.requestMediaLibraryPermissionsAsync as jest.MockedFunction<
    typeof ImagePicker.requestMediaLibraryPermissionsAsync
  >;
const mockLaunchImageLibraryAsync = ImagePicker.launchImageLibraryAsync as jest.MockedFunction<
  typeof ImagePicker.launchImageLibraryAsync
>;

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
    mockEnvConfig.EXPO_PUBLIC_API_MODE = 'mock';
    mockUseDevice.mockReturnValue({
      isLandscape: false,
      isLargeTablet: false,
      isTablet: false,
      longestSide: 844,
      screenHeight: 844,
      screenWidth: 390,
      shortestSide: 390,
    });
    mockResolveSearchCoordinate.mockResolvedValue({
      latitude: 43.6532,
      longitude: -79.3832,
    });
    mockCreateParkingListing.mockResolvedValue({
      id: 'created-parking-1',
      title: 'Created spot',
      addressShort: '128 Garden District, Toronto',
      searchText: 'Created spot 128 Garden District Toronto',
      latitude: 43.6532,
      longitude: -79.3832,
      priceFrom: 5,
      pricingMode: 'per_hour',
      ratingAvg: 0,
      ratingCount: 0,
      distanceMeters: 0,
      coverPhotoId: null,
    });
    mockRequestMediaLibraryPermissionsAsync.mockResolvedValue({
      canAskAgain: true,
      expires: 'never',
      granted: true,
      status: 'granted',
    });
    mockLaunchImageLibraryAsync.mockResolvedValue({
      assets: [
        {
          assetId: 'asset-1',
          base64: null,
          duration: null,
          exif: null,
          fileName: 'spot.jpg',
          fileSize: 1234,
          height: 600,
          mimeType: 'image/jpeg',
          type: 'image',
          uri: 'file:///spot.jpg',
          width: 800,
        },
      ],
      canceled: false,
    });
  });

  it('starts with an empty address field and no resolved map preview', () => {
    renderCreateListingScreen();

    expect(screen.getByTestId('create-listing-address-input').props.value).toBe('');
    expect(screen.queryByText('128 Garden District, Toronto')).toBeNull();
    expect(screen.getByTestId('create-listing-map-placeholder')).toBeTruthy();
    expect(screen.queryByTestId('mock-map-view')).toBeNull();
  });

  it('renders without sample photos outside mock API mode', () => {
    mockEnvConfig.EXPO_PUBLIC_API_MODE = 'http';

    renderCreateListingScreen();

    expect(screen.getByTestId('create-listing-add-photo-button')).toBeTruthy();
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

  it('handles photo picker permission denial, cancellation, unsupported photos, and removal', async () => {
    renderCreateListingScreen();

    mockRequestMediaLibraryPermissionsAsync.mockResolvedValueOnce({
      canAskAgain: true,
      expires: 'never',
      granted: false,
      status: 'denied',
    });

    fireEvent.press(screen.getByTestId('create-listing-add-photo-button'));

    await waitFor(() => {
      expect(
        screen.getByText('Photo library access is required to add listing photos.'),
      ).toBeTruthy();
    });

    mockLaunchImageLibraryAsync.mockResolvedValueOnce({
      assets: null,
      canceled: true,
    });

    fireEvent.press(screen.getByTestId('create-listing-add-photo-button'));

    await waitFor(() => {
      expect(mockLaunchImageLibraryAsync).toHaveBeenCalledTimes(1);
    });
    expect(screen.queryByLabelText('Remove photo')).toBeNull();

    mockLaunchImageLibraryAsync.mockResolvedValueOnce({
      assets: [
        {
          assetId: 'asset-2',
          base64: null,
          duration: null,
          exif: null,
          fileName: 'spot.png',
          fileSize: 1234,
          height: 600,
          mimeType: 'image/png',
          type: 'image',
          uri: 'file:///spot.png',
          width: 800,
        },
        {
          assetId: 'asset-3',
          base64: null,
          duration: null,
          exif: null,
          fileName: 'spot.txt',
          fileSize: 20,
          height: 1,
          mimeType: 'text/plain',
          type: 'image',
          uri: 'file:///spot.txt',
          width: 1,
        },
      ],
      canceled: false,
    });

    fireEvent.press(screen.getByTestId('create-listing-add-photo-button'));

    await waitFor(() => {
      expect(
        screen.getByText(
          'Some selected photos are not supported. Use JPG, PNG, GIF, or WebP images.',
        ),
      ).toBeTruthy();
      expect(screen.getByLabelText('Remove photo')).toBeTruthy();
    });

    fireEvent.press(screen.getByLabelText('Remove photo'));

    expect(screen.queryByLabelText('Remove photo')).toBeNull();
  });

  it('accepts photos without an explicit mime type and hides add after the max count', async () => {
    mockLaunchImageLibraryAsync.mockResolvedValueOnce({
      assets: Array.from({ length: 5 }, (_, index) => ({
        assetId: `asset-max-${index}`,
        base64: null,
        duration: null,
        exif: null,
        fileName: `spot-${index}.jpg`,
        fileSize: 1234,
        height: 600,
        type: 'image' as const,
        uri: `file:///spot-${index}.jpg`,
        width: 800,
      })),
      canceled: false,
    });

    renderCreateListingScreen();

    fireEvent.press(screen.getByTestId('create-listing-add-photo-button'));

    await waitFor(() => {
      expect(screen.getAllByLabelText('Remove photo')).toHaveLength(5);
    });
    expect(screen.queryByTestId('create-listing-add-photo-button')).toBeNull();
  });

  it('resolves the map preview and clears it when the address changes', async () => {
    renderCreateListingScreen();

    fireEvent(screen.getByTestId('create-listing-address-input'), 'submitEditing');
    expect(mockResolveSearchCoordinate).not.toHaveBeenCalled();

    fireEvent.changeText(
      screen.getByTestId('create-listing-address-input'),
      '128 Garden District, Toronto',
    );
    fireEvent(screen.getByTestId('create-listing-address-input'), 'submitEditing');

    await waitFor(() => {
      expect(mockResolveSearchCoordinate).toHaveBeenCalledWith('128 Garden District, Toronto');
      expect(screen.getByTestId('mock-map-view')).toBeTruthy();
    });

    fireEvent.changeText(screen.getByTestId('create-listing-address-input'), '129 Garden District');

    expect(screen.getByTestId('create-listing-map-placeholder')).toBeTruthy();
  });

  it('validates title, address, price, and unresolved addresses after photos are present', async () => {
    renderCreateListingScreen();

    fireEvent.press(screen.getByTestId('create-listing-add-photo-button'));

    await waitFor(() => {
      expect(screen.getByLabelText('Remove photo')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('create-listing-submit-button'));
    expect(screen.getByText('Add a title for your parking spot.')).toBeTruthy();

    fireEvent.changeText(screen.getByTestId('create-listing-title-input'), 'Garden driveway');
    fireEvent.press(screen.getByTestId('create-listing-submit-button'));
    expect(screen.getByText('Add the parking spot address.')).toBeTruthy();

    fireEvent.changeText(screen.getByTestId('create-listing-address-input'), '128 Garden District');
    fireEvent.changeText(screen.getByTestId('create-listing-price-input'), '0');
    fireEvent.press(screen.getByTestId('create-listing-submit-button'));
    expect(screen.getByText('Enter a valid parking price.')).toBeTruthy();

    mockResolveSearchCoordinate.mockResolvedValueOnce(null);
    fireEvent.changeText(screen.getByTestId('create-listing-price-input'), '5');
    fireEvent.press(screen.getByTestId('create-listing-submit-button'));

    await waitFor(() => {
      expect(
        screen.getByText('We could not find that address. Check it and try again.'),
      ).toBeTruthy();
    });
  });

  it('limits the price input to two decimal places', () => {
    renderCreateListingScreen();

    const priceInput = screen.getByTestId('create-listing-price-input');

    fireEvent.changeText(priceInput, '12.345');
    expect(screen.getByTestId('create-listing-price-input').props.value).toBe('12.34');

    fireEvent.changeText(priceInput, '48,999');
    expect(screen.getByTestId('create-listing-price-input').props.value).toBe('48.99');
  });

  it('submits hourly and daily listings with resolved coordinates', async () => {
    renderCreateListingScreen();

    fireEvent.press(screen.getByTestId('create-listing-add-photo-button'));

    await waitFor(() => {
      expect(screen.getByLabelText('Remove photo')).toBeTruthy();
    });

    fireEvent.changeText(screen.getByTestId('create-listing-title-input'), 'Garden driveway');
    fireEvent.changeText(
      screen.getByTestId('create-listing-description-input'),
      'Covered spot near downtown.',
    );
    fireEvent.changeText(
      screen.getByTestId('create-listing-address-input'),
      '128 Garden District, Toronto',
    );
    fireEvent.press(screen.getByText('Garage'));
    fireEvent.press(screen.getByText('Compact'));
    fireEvent.press(screen.getByTestId('create-listing-submit-button'));

    await waitFor(() => {
      expect(mockCreateParkingListing).toHaveBeenCalledWith(
        expect.objectContaining({
          address: '128 Garden District, Toronto',
          dailyRate: 120,
          hourlyRate: 5,
          latitude: 43.6532,
          longitude: -79.3832,
          maxVehicleSize: 'compact',
          spotType: 'garage',
          title: 'Garden driveway',
        }),
      );
      expect(mockBack).toHaveBeenCalledTimes(1);
    });

    mockCreateParkingListing.mockClear();
    fireEvent.press(screen.getByText('Per Day'));
    fireEvent.changeText(screen.getByTestId('create-listing-price-input'), '48');
    fireEvent.press(screen.getByTestId('create-listing-submit-button'));

    await waitFor(() => {
      expect(mockCreateParkingListing).toHaveBeenCalledWith(
        expect.objectContaining({
          dailyRate: 48,
          hourlyRate: 2,
        }),
      );
    });
  });

  it('shows create-listing submit errors and tablet sizing states', async () => {
    mockUseDevice.mockReturnValue({
      isLandscape: true,
      isLargeTablet: true,
      isTablet: true,
      longestSide: 1194,
      screenHeight: 834,
      screenWidth: 1194,
      shortestSide: 834,
    });
    mockCreateParkingListing.mockRejectedValueOnce(new Error('Listing failed'));

    renderCreateListingScreen();

    fireEvent.press(screen.getByTestId('create-listing-add-photo-button'));
    await waitFor(() => expect(screen.getByLabelText('Remove photo')).toBeTruthy());
    fireEvent.changeText(screen.getByTestId('create-listing-title-input'), 'Garden driveway');
    fireEvent.changeText(
      screen.getByTestId('create-listing-address-input'),
      '128 Garden District, Toronto',
    );
    fireEvent.press(screen.getByTestId('create-listing-submit-button'));

    await waitFor(() => {
      expect(screen.getByText('Listing failed')).toBeTruthy();
    });
  });

  it('ignores duplicate submit and photo-pick attempts while submitting', async () => {
    let resolveCreateListing: (() => void) | undefined;
    mockCreateParkingListing.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          resolveCreateListing = () =>
            resolve({
              id: 'created-parking-2',
              title: 'Created spot',
              addressShort: '128 Garden District, Toronto',
              searchText: 'Created spot 128 Garden District Toronto',
              latitude: 43.6532,
              longitude: -79.3832,
              priceFrom: 5,
              pricingMode: 'per_hour',
              ratingAvg: 0,
              ratingCount: 0,
              distanceMeters: 0,
              coverPhotoId: null,
            });
        }),
    );

    renderCreateListingScreen();

    fireEvent.press(screen.getByTestId('create-listing-add-photo-button'));
    await waitFor(() => expect(screen.getByLabelText('Remove photo')).toBeTruthy());
    fireEvent.changeText(screen.getByTestId('create-listing-title-input'), 'Garden driveway');
    fireEvent.changeText(
      screen.getByTestId('create-listing-address-input'),
      '128 Garden District, Toronto',
    );
    fireEvent.press(screen.getByTestId('create-listing-submit-button'));

    await waitFor(() => {
      expect(mockCreateParkingListing).toHaveBeenCalledTimes(1);
    });

    fireEvent.press(screen.getByTestId('create-listing-submit-button'));
    fireEvent.press(screen.getByTestId('create-listing-add-photo-button'));

    expect(mockCreateParkingListing).toHaveBeenCalledTimes(1);
    expect(mockLaunchImageLibraryAsync).toHaveBeenCalledTimes(1);

    resolveCreateListing?.();

    await waitFor(() => {
      expect(mockBack).toHaveBeenCalledTimes(1);
    });
  });

  it('navigates back from the header button', () => {
    renderCreateListingScreen();

    fireEvent.press(screen.getByTestId('create-listing-back-button'));

    expect(mockBack).toHaveBeenCalledTimes(1);
  });
});
