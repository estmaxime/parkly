import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { StyleSheet } from 'react-native';
import { Provider } from 'react-redux';

import OwnerParkingTab from '@/app/(tabs)/owner-parking-spots';
import { useDevice } from '@/hooks/use-device';
import type { OwnerParkingSpot } from '@/services/parking';
import { authReducer } from '@/store/slices/auth-slice';
import { themeReducer } from '@/store/slices/theme-slice';

const mockReplace = jest.fn();
const mockGetUserProfile = jest.fn();
const mockListOwnerParkingSpots = jest.fn();

jest.mock('expo-router', () => ({
  useRouter: () => ({ replace: mockReplace }),
}));

jest.mock('@/hooks/use-device', () => ({
  useDevice: jest.fn(),
}));

jest.mock('@/services/profile', () => ({
  getUserProfile: (...args: unknown[]) => mockGetUserProfile(...args),
}));

jest.mock('@/services/parking', () => ({
  listOwnerParkingSpots: (...args: unknown[]) => mockListOwnerParkingSpots(...args),
}));

const mockUseDevice = useDevice as jest.MockedFunction<typeof useDevice>;

const OWNER_SPOTS: OwnerParkingSpot[] = [
  {
    id: 'owner-1',
    title: 'Downtown Private Garage',
    addressShort: '123 Main St, Seattle WA',
    searchText: 'Downtown Private Garage 123 Main St Seattle WA',
    latitude: 47.6062,
    longitude: -122.3321,
    priceFrom: 5,
    pricingMode: 'per_hour',
    ratingAvg: 4.8,
    ratingCount: 12,
    distanceMeters: 0,
    coverPhotoId: null,
  },
  {
    id: 'owner-2',
    title: 'Secure Basement Spot',
    addressShort: '789 Oak Ln, Bellevue WA',
    searchText: 'Secure Basement Spot 789 Oak Ln Bellevue WA',
    latitude: 47.6101,
    longitude: -122.2015,
    priceFrom: 8,
    pricingMode: 'per_hour',
    ratingAvg: 5,
    ratingCount: 3,
    distanceMeters: 0,
    coverPhotoId: null,
  },
];

function makeStore() {
  return configureStore({
    reducer: { auth: authReducer, theme: themeReducer },
    preloadedState: {
      auth: {
        status: 'authenticated' as const,
        user: {
          id: 'mock-user-1',
          email: 'test@parkly.app',
          firstname: 'Test',
          lastname: 'User',
          role: 'parking_owner' as const,
        },
        accessToken: 'mock-access-token',
        refreshToken: 'mock-refresh-token',
        profileModePreferences: {
          'mock-user-1': 'owner' as const,
        },
        error: null,
        isHydrated: true,
      },
      theme: {
        appearancePreference: 'dark' as const,
      },
    },
  });
}

function renderOwnerScreen() {
  return render(
    <Provider store={makeStore()}>
      <OwnerParkingTab />
    </Provider>,
  );
}

describe('OwnerParkingSpotsScreen', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockUseDevice.mockReturnValue({
      isLandscape: false,
      isLargeTablet: false,
      isTablet: false,
      longestSide: 844,
      screenHeight: 844,
      screenWidth: 390,
      shortestSide: 390,
    });
    mockGetUserProfile.mockResolvedValue({
      id: 'mock-user-1',
      email: 'test@parkly.app',
      firstname: 'Alex',
      lastname: 'Rivera',
      role: 'parking_owner',
      avatarUrl: null,
      createdAt: '2023-04-21T08:30:00Z',
    });
    mockListOwnerParkingSpots.mockResolvedValue(OWNER_SPOTS);
  });

  it('loads owner parking spots for parking_owner users', async () => {
    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-card-owner-1')).toBeTruthy();
      expect(screen.getByTestId('owner-parking-card-owner-2')).toBeTruthy();
    });

    expect(mockGetUserProfile).toHaveBeenCalledWith('mock-user-1');
    expect(mockListOwnerParkingSpots).toHaveBeenCalledWith('mock-user-1', {
      limit: 10,
      offset: 0,
    });
    expect(screen.getByText('My Parking Spots')).toBeTruthy();
  });

  it('loads another page of owner parking spots', async () => {
    const firstPage = Array.from({ length: 10 }, (_, index) => ({
      ...OWNER_SPOTS[index % OWNER_SPOTS.length],
      id: `owner-page-1-${index}`,
      title: `Owner spot ${index}`,
    }));
    const secondPage = [
      {
        ...OWNER_SPOTS[0],
        id: 'owner-page-2-1',
        title: 'Overflow Garage',
      },
    ];
    mockListOwnerParkingSpots.mockResolvedValueOnce(firstPage).mockResolvedValueOnce(secondPage);

    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByText('Owner spot 9')).toBeTruthy();
    });

    fireEvent.scroll(screen.getByTestId('owner-parking-scroll'), {
      nativeEvent: {
        contentOffset: { y: 900 },
        contentSize: { height: 1000, width: 390 },
        layoutMeasurement: { height: 200, width: 390 },
      },
    });

    await waitFor(() => {
      expect(mockListOwnerParkingSpots).toHaveBeenLastCalledWith('mock-user-1', {
        limit: 10,
        offset: 10,
      });
      expect(screen.getByText('Overflow Garage')).toBeTruthy();
    });
  });

  it('filters owner spots by name or address', async () => {
    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-card-owner-1')).toBeTruthy();
    });

    fireEvent.changeText(screen.getByTestId('owner-parking-search-input'), 'bellevue');

    expect(screen.queryByTestId('owner-parking-card-owner-1')).toBeNull();
    expect(screen.getByTestId('owner-parking-card-owner-2')).toBeTruthy();
  });

  it('renders the Figma empty state when the owner has no spots', async () => {
    mockListOwnerParkingSpots.mockResolvedValueOnce([]);

    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-empty-state')).toBeTruthy();
    });

    expect(screen.getByText('No parking requests')).toBeTruthy();
    expect(screen.getByText('Your parking spots will be here')).toBeTruthy();
    expect(screen.getByTestId('owner-parking-create-button')).toBeTruthy();
    expect(screen.queryByTestId('owner-parking-search-input')).toBeNull();
  });

  it('uses a two-column card grid on tablets', async () => {
    mockUseDevice.mockReturnValue({
      isLandscape: true,
      isLargeTablet: true,
      isTablet: true,
      longestSide: 1024,
      screenHeight: 768,
      screenWidth: 1024,
      shortestSide: 768,
    });

    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-grid')).toBeTruthy();
    });

    expect(screen.getByTestId('owner-parking-grid').props.style).toEqual(
      expect.objectContaining({
        flexDirection: 'row',
        flexWrap: 'wrap',
        justifyContent: 'space-between',
      }),
    );
    expect(
      StyleSheet.flatten(screen.getByTestId('owner-parking-card-owner-1').props.style)?.width,
    ).toBe(480);
  });

  it('redirects users who do not have the parking_owner role', async () => {
    mockGetUserProfile.mockResolvedValueOnce({
      id: 'mock-user-1',
      email: 'test@parkly.app',
      firstname: 'Alex',
      lastname: 'Rivera',
      role: 'normal_user',
      avatarUrl: null,
      createdAt: '2023-04-21T08:30:00Z',
    });

    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-access-denied')).toBeTruthy();
      expect(mockReplace).toHaveBeenCalledWith('/profile');
    });

    expect(mockListOwnerParkingSpots).not.toHaveBeenCalled();
  });
});
