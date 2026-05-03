import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import ParkingDetailScreen from '@/app/parking/[id]';
import { baseApi } from '@/store/api/base-api';

const mockBack = jest.fn();
const mockPush = jest.fn();
const mockCanOpenURL = jest.fn();
const mockOpenURL = jest.fn();
const mockGetParkingSpotDetail = jest.fn();
const mockGetOrCreateConversation = jest.fn();

jest.mock('expo-router', () => ({
  Stack: {
    Screen: () => null,
  },
  useLocalSearchParams: () => ({
    id: '1',
    title: 'Secure Driveway near Stadium',
    addressShort: '123 Main St, Downtown',
    latitude: '37.7761',
    longitude: '-122.4189',
    priceFrom: '5',
    ratingAvg: '4.8',
    ratingCount: '124',
    distanceMeters: '278',
  }),
  useRouter: () => ({
    back: mockBack,
    push: mockPush,
  }),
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

jest.mock('@/services/parking', () => ({
  getParkingSpotDetail: (...args: unknown[]) => mockGetParkingSpotDetail(...args),
}));

jest.mock('@/services/chat', () => ({
  getChatRepository: () => ({
    getOrCreateConversation: (...args: unknown[]) => mockGetOrCreateConversation(...args),
  }),
}));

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
});
