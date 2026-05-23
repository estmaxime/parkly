import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Alert } from 'react-native';
import { Provider } from 'react-redux';

import ParkingDetailScreen from '@/app/parking/[id]';
import { useDevice } from '@/hooks/use-device';
import { useLocation } from '@/hooks/use-location';
import { baseApi } from '@/store/api/base-api';

const mockBack = jest.fn();
const mockPush = jest.fn();
const mockCanOpenURL = jest.fn();
const mockOpenURL = jest.fn();
const mockGetParkingSpotDetail = jest.fn();
const mockGetOrCreateConversation = jest.fn();
let mockRouteParams: Record<string, string | undefined> = {
  id: '1',
  title: 'Secure Driveway near Stadium',
  addressShort: '123 Main St, Downtown',
  latitude: '37.7761',
  longitude: '-122.4189',
  priceFrom: '5',
  ratingAvg: '4.8',
  ratingCount: '124',
  distanceMeters: '278',
};

jest.mock('expo-router', () => ({
  Stack: {
    Screen: () => null,
  },
  useLocalSearchParams: () => mockRouteParams,
  useRouter: () => ({
    back: mockBack,
    push: mockPush,
  }),
}));

jest.mock('@/hooks/use-device', () => ({
  useDevice: jest.fn(),
}));

jest.mock('@/hooks/use-location', () => ({
  useLocation: jest.fn(),
}));

jest.mock('expo-linking', () => ({
  canOpenURL: (...args: unknown[]) => mockCanOpenURL(...args),
  openURL: (...args: unknown[]) => mockOpenURL(...args),
}));

jest.mock('react-native-safe-area-context', () => ({
  useSafeAreaInsets: () => ({
    top: 0,
    right: 0,
    bottom: 0,
    left: 0,
  }),
}));

jest.mock('react-native-maps', () => {
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const React = require('react');
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const { View } = require('react-native');

  const MockMapView = (props: Record<string, unknown>) => (
    <View {...props} testID="detail-map-view" />
  );
  const Marker = ({ children }: { children?: React.ReactNode }) => <View>{children}</View>;

  return {
    __esModule: true,
    default: MockMapView,
    Marker,
  };
});

jest.mock('@/components/parking/parking-cover-photo-image', () => {
  const React = jest.requireActual('react');
  const { View } = jest.requireActual('react-native');

  return {
    ParkingCoverPhotoImage: ({ photoId, ...props }: { photoId?: string | null }) => (
      <View {...props} testID={`parking-cover-photo-${photoId ?? 'fallback'}`} />
    ),
  };
});

jest.mock('@/services/parking', () => ({
  getParkingSpotDetail: (...args: unknown[]) => mockGetParkingSpotDetail(...args),
}));

jest.mock('@/services/chat', () => ({
  getChatRepository: () => ({
    getOrCreateConversation: (...args: unknown[]) => mockGetOrCreateConversation(...args),
  }),
}));

const mockUseDevice = useDevice as jest.MockedFunction<typeof useDevice>;
const mockUseLocation = useLocation as jest.MockedFunction<typeof useLocation>;

function renderParkingDetailScreen() {
  const store = configureStore({
    reducer: {
      [baseApi.reducerPath]: baseApi.reducer,
    },
    middleware: (getDefaultMiddleware) => getDefaultMiddleware().concat(baseApi.middleware),
  });

  return render(
    <Provider store={store}>
      <ParkingDetailScreen />
    </Provider>,
  );
}

describe('ParkingDetailScreen', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockRouteParams = {
      id: '1',
      title: 'Secure Driveway near Stadium',
      addressShort: '123 Main St, Downtown',
      latitude: '37.7761',
      longitude: '-122.4189',
      priceFrom: '5',
      ratingAvg: '4.8',
      ratingCount: '124',
      distanceMeters: '278',
    };
    mockUseDevice.mockReturnValue({
      isLandscape: false,
      isLargeTablet: false,
      isTablet: false,
      longestSide: 844,
      screenHeight: 844,
      screenWidth: 390,
      shortestSide: 390,
    });
    mockUseLocation.mockReturnValue({
      error: null,
      hasCheckedPermission: true,
      isLoading: false,
      location: null,
      permissionStatus: 'denied',
      requestPermission: jest.fn(),
    });
    mockCanOpenURL.mockResolvedValue(true);
    mockGetOrCreateConversation.mockResolvedValue({ id: 'conv-1' });
    mockGetParkingSpotDetail.mockResolvedValue({
      id: '1',
      title: 'Secure Driveway near Stadium',
      addressShort: '123 Main St, Downtown',
      addressFull: '123 Main St, Downtown, San Francisco, CA',
      description:
        'Spacious spot available for weekends and game days. Fits large SUVs and trucks easily. Just a 5 minute walk to the stadium entrance. The area is quiet and safe.',
      latitude: 37.7761,
      longitude: -122.4189,
      priceFrom: 5,
      pricingMode: 'per_hour',
      ratingAvg: 4.8,
      ratingCount: 124,
      distanceMeters: 278,
      photoUrls: [],
      owner: {
        id: 'owner-1',
        name: 'Sarah M.',
        photoId: null,
        avatarUrl: null,
        isOnline: true,
        statusLabel: 'Online now',
      },
      features: [
        { id: 'cctv-24-7', label: 'CCTV 24/7', kind: 'camera' },
        { id: 'well-lit', label: 'Well Lit', kind: 'sun' },
      ],
      availabilityLabel: 'Available Now',
      minimumBookingDurationHours: null,
    });
  });

  it('renders fetched parking details', async () => {
    renderParkingDetailScreen();

    await waitFor(() => {
      expect(screen.getByText('Secure Driveway near Stadium')).toBeTruthy();
    });

    expect(mockGetParkingSpotDetail).toHaveBeenCalledWith('1');
    expect(screen.getByText('About this spot')).toBeTruthy();
    expect(screen.getByText('Location')).toBeTruthy();
    expect(screen.getByTestId('parking-detail-book-button')).toBeTruthy();
    expect(screen.getByTestId('parking-detail-open-maps-button')).toBeTruthy();
  });

  it('routes message and booking actions to the appropriate screens', async () => {
    renderParkingDetailScreen();

    await waitFor(() => {
      expect(screen.getByText('Sarah M.')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('parking-detail-message-button'));

    await waitFor(() => {
      expect(mockPush).toHaveBeenCalledWith('/chat/conv-1');
    });

    fireEvent.press(screen.getByTestId('parking-detail-book-button'));

    expect(mockPush).toHaveBeenNthCalledWith(2, {
      pathname: '/booking/book-now',
      params: {
        addressShort: '123 Main St, Downtown',
        id: '1',
        latitude: '37.7761',
        longitude: '-122.4189',
        parkingId: '1',
        photoUrl: '',
        priceFrom: '5',
        title: 'Secure Driveway near Stadium',
      },
    });
  });

  it('navigates to the parking reviews placeholder when the reviews link is pressed', async () => {
    renderParkingDetailScreen();

    await waitFor(() => {
      expect(screen.getByTestId('parking-detail-reviews-link')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('parking-detail-reviews-link'));

    expect(mockPush).toHaveBeenCalledWith({
      pathname: '/parking/reviews/[id]',
      params: {
        id: '1',
        title: 'Secure Driveway near Stadium',
      },
    });
  });

  it('shows only online/offline presence instead of backend response-time text', async () => {
    mockGetParkingSpotDetail.mockResolvedValueOnce({
      id: '2',
      title: 'Mission Garage',
      addressShort: '450 Mission St',
      addressFull: '450 Mission St, San Francisco, CA',
      description: 'Private garage close to downtown.',
      latitude: 37.7732,
      longitude: -122.4177,
      priceFrom: 8,
      pricingMode: 'per_hour',
      ratingAvg: 4.6,
      ratingCount: 17,
      distanceMeters: 112,
      photoUrls: [],
      owner: {
        id: 'owner-4',
        name: 'Jordan K.',
        photoId: null,
        avatarUrl: null,
        isOnline: false,
        statusLabel: 'Usually responds within 30 min',
      },
      features: [],
      availabilityLabel: 'Available Today',
    });

    renderParkingDetailScreen();

    await waitFor(() => {
      expect(screen.getByTestId('parking-detail-owner-presence')).toBeTruthy();
    });

    expect(screen.getByTestId('parking-detail-owner-presence').props.children).toBe('Offline');
    expect(screen.queryByText('Usually responds within 30 min')).toBeNull();
  });

  it('opens the map app when requested', async () => {
    renderParkingDetailScreen();

    await waitFor(() => {
      expect(screen.getByTestId('parking-detail-open-maps-button')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('parking-detail-open-maps-button'));

    await waitFor(() => {
      expect(mockCanOpenURL).toHaveBeenCalledWith(
        'https://www.google.com/maps/search/?api=1&query=37.7761,-122.4189',
      );
      expect(mockOpenURL).toHaveBeenCalledWith(
        'https://www.google.com/maps/search/?api=1&query=37.7761,-122.4189',
      );
    });
  });

  it('renders loading and error states when no fallback detail is available', async () => {
    mockRouteParams = {
      id: 'missing-id',
    };
    mockGetParkingSpotDetail.mockImplementationOnce(() => new Promise(() => undefined));

    const loading = renderParkingDetailScreen();
    expect(screen.getByTestId('parking-detail-loading')).toBeTruthy();
    loading.unmount();

    mockRouteParams = {};
    renderParkingDetailScreen();

    await waitFor(() => {
      expect(screen.getByTestId('parking-detail-error')).toBeTruthy();
    });
  });

  it('uses photoUrls, coverPhotoId, local distance, and read-more expansion', async () => {
    mockUseLocation.mockReturnValueOnce({
      error: null,
      hasCheckedPermission: true,
      isLoading: false,
      location: { latitude: 37.776, longitude: -122.419, accuracy: 8 },
      permissionStatus: 'granted',
      requestPermission: jest.fn(),
    });
    mockGetParkingSpotDetail.mockResolvedValueOnce({
      id: '1',
      title: 'Photo Garage',
      addressShort: '12 Photo St',
      addressFull: '12 Photo St, San Francisco, CA',
      description:
        'This covered parking spot is close to downtown, has a wide entry, bright lights, camera coverage, easy instructions, and enough room for a larger vehicle during busy event days.',
      latitude: 37.7761,
      longitude: -122.4189,
      priceFrom: 9,
      pricingMode: 'per_hour',
      ratingAvg: 4.9,
      ratingCount: 31,
      distanceMeters: 999,
      coverPhotoId: 'cover-photo-1',
      photoUrls: ['gallery-photo-1', 'gallery-photo-2'],
      owner: {
        id: 'owner-1',
        name: 'Sarah M.',
        photoId: null,
        avatarUrl: null,
        isOnline: true,
        statusLabel: 'Online now',
      },
      features: [],
      availabilityLabel: 'Available Now',
      minimumBookingDurationHours: 2,
    });

    renderParkingDetailScreen();

    await waitFor(() => {
      expect(screen.getByText('Photo Garage')).toBeTruthy();
    });

    fireEvent(screen.getByTestId('parking-detail-hero-scroll'), 'momentumScrollEnd', {
      nativeEvent: {
        contentOffset: {
          x: 390,
        },
      },
    });

    fireEvent.press(screen.getByTestId('parking-detail-read-more-button'));
    expect(screen.getByTestId('parking-detail-description').props.numberOfLines).toBeUndefined();

    fireEvent.press(screen.getByTestId('parking-detail-book-button'));
    expect(mockPush).toHaveBeenCalledWith(
      expect.objectContaining({
        pathname: '/booking/book-now',
        params: expect.objectContaining({
          minimumBookingDurationHours: '2',
          photoUrl: 'gallery-photo-1',
        }),
      }),
    );
  });

  it('uses coverPhotoId when there are no gallery photos', async () => {
    mockGetParkingSpotDetail.mockResolvedValueOnce({
      id: '1',
      title: 'Covered Garage',
      addressShort: '12 Cover St',
      addressFull: '12 Cover St, San Francisco, CA',
      description: 'Covered parking.',
      latitude: 37.7761,
      longitude: -122.4189,
      priceFrom: 9,
      pricingMode: 'per_hour',
      ratingAvg: 4.9,
      ratingCount: 31,
      distanceMeters: 999,
      coverPhotoId: 'cover-photo-1',
      photoUrls: [],
      owner: {
        id: 'owner-1',
        name: 'Sarah M.',
        photoId: null,
        avatarUrl: null,
        isOnline: true,
        statusLabel: 'Online now',
      },
      features: [],
      availabilityLabel: 'Available Now',
      minimumBookingDurationHours: null,
    });

    renderParkingDetailScreen();

    await waitFor(() => {
      expect(screen.getByText('Covered Garage')).toBeTruthy();
    });
  });

  it('handles back, map launch guard paths, and chat failures', async () => {
    const alertSpy = jest.spyOn(Alert, 'alert').mockImplementation(() => undefined);
    renderParkingDetailScreen();

    await waitFor(() => {
      expect(screen.getByTestId('parking-detail-back-button')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('parking-detail-back-button'));
    expect(mockBack).toHaveBeenCalledTimes(1);

    mockCanOpenURL.mockResolvedValueOnce(false);
    fireEvent.press(screen.getByTestId('parking-detail-open-maps-button'));
    await waitFor(() => {
      expect(mockOpenURL).not.toHaveBeenCalledWith(expect.stringContaining('query=37.7761'));
    });

    mockCanOpenURL.mockResolvedValueOnce(true);
    mockOpenURL.mockRejectedValueOnce(new Error('maps failed'));
    fireEvent.press(screen.getByTestId('parking-detail-open-maps-button'));

    await waitFor(() => {
      expect(mockCanOpenURL).toHaveBeenCalled();
    });

    mockGetOrCreateConversation.mockRejectedValueOnce(new Error('chat failed'));
    fireEvent.press(screen.getByTestId('parking-detail-message-button'));

    await waitFor(() => {
      expect(alertSpy).toHaveBeenCalledWith('Unable to open chat', 'Please try again in a moment.');
    });
  });

  it('shows fallback detail with a fetch warning and skips maps without coordinates', async () => {
    mockGetParkingSpotDetail.mockRejectedValueOnce(new Error('Detail offline'));
    mockRouteParams = {
      id: 'fallback-id',
      title: 'Fallback Spot',
      addressShort: 'Fallback Ave',
      latitude: '999',
      longitude: '999',
      priceFrom: '6',
      ratingAvg: '4.2',
      ratingCount: '8',
      distanceMeters: '300',
    };

    renderParkingDetailScreen();

    await waitFor(() => {
      expect(screen.getByText('Fallback Spot')).toBeTruthy();
      expect(
        screen.getByText(
          'Full details are temporarily unavailable. Showing preview information where possible.',
        ),
      ).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('parking-detail-open-maps-button'));

    await waitFor(() => {
      expect(mockCanOpenURL).not.toHaveBeenCalled();
    });
  });

  it('keeps disabled owner messaging inert without an owner id', async () => {
    mockGetParkingSpotDetail.mockResolvedValueOnce({
      id: '1',
      title: 'No Owner Garage',
      addressShort: '12 No Owner St',
      addressFull: '12 No Owner St, San Francisco, CA',
      description: 'Parking with missing owner id.',
      latitude: 37.7761,
      longitude: -122.4189,
      priceFrom: 9,
      pricingMode: 'per_hour',
      ratingAvg: 4.9,
      ratingCount: 31,
      distanceMeters: 999,
      photoUrls: [],
      owner: {
        id: '',
        name: 'Unknown Host',
        photoId: null,
        avatarUrl: null,
        isOnline: false,
        statusLabel: 'Offline',
      },
      features: [],
      availabilityLabel: 'Available Now',
      minimumBookingDurationHours: null,
    });

    renderParkingDetailScreen();

    await waitFor(() => {
      expect(screen.getByText('No Owner Garage')).toBeTruthy();
    });

    expect(
      screen.getByTestId('parking-detail-message-button').props.accessibilityState.disabled,
    ).toBe(true);
    expect(mockGetOrCreateConversation).not.toHaveBeenCalled();
  });
});
