import { configureStore } from '@reduxjs/toolkit';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Keyboard, StyleSheet } from 'react-native';
import { Provider } from 'react-redux';

import OwnerParkingTab from '@/app/(tabs)/owner-parking-spots';
import { useDevice } from '@/hooks/use-device';
import type { AuthUserRole } from '@/services/auth/types';
import type { OwnerParkingSpot } from '@/services/parking';
import { authReducer } from '@/store/slices/auth-slice';
import { themeReducer } from '@/store/slices/theme-slice';

const mockReplace = jest.fn();
const mockPush = jest.fn();
const mockUseFocusEffect = jest.fn();
const mockListOwnerParkingSpots = jest.fn();
const mockDispatch = jest.fn();

jest.mock('expo-router', () => ({
  useFocusEffect: (effect: () => void | (() => void)) => mockUseFocusEffect(effect),
  useRouter: () => ({ push: mockPush, replace: mockReplace }),
}));

jest.mock('@/hooks/use-device', () => ({
  useDevice: jest.fn(),
}));

jest.mock('@/store/hooks', () => {
  const actual = jest.requireActual<typeof import('@/store/hooks')>('@/store/hooks');

  return {
    ...actual,
    useAppDispatch: () => mockDispatch,
  };
});

jest.mock('@/store/api/parking-api', () => ({
  parkingApi: {
    endpoints: {
      getParkingPhotoDownloadUrl: {
        initiate: (photoId: string) => ({ payload: photoId, type: 'parking/photo' }),
      },
    },
  },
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

function makeStore(role: AuthUserRole = 'parking_owner') {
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
          role,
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
        hasCustomAppearancePreference: false,
      },
    },
  });
}

function renderOwnerScreen(role?: AuthUserRole) {
  return render(
    <Provider store={makeStore(role)}>
      <OwnerParkingTab />
    </Provider>,
  );
}

describe('OwnerParkingSpotsScreen', () => {
  beforeEach(() => {
    mockReplace.mockReset();
    mockPush.mockReset();
    mockUseFocusEffect.mockReset();
    mockListOwnerParkingSpots.mockReset();
    mockDispatch.mockReset();
    mockUseDevice.mockReset();
    mockUseFocusEffect.mockImplementation((effect: () => void | (() => void)) => {
      React.useEffect(effect, [effect]);
    });
    mockUseDevice.mockReturnValue({
      isLandscape: false,
      isLargeTablet: false,
      isTablet: false,
      longestSide: 844,
      screenHeight: 844,
      screenWidth: 390,
      shortestSide: 390,
    });
    mockListOwnerParkingSpots.mockResolvedValue(OWNER_SPOTS);
    mockDispatch.mockResolvedValue({ data: 'https://cdn.test/owner-photo.png' });
  });

  it('loads owner parking spots for parking_owner users', async () => {
    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-card-owner-1')).toBeTruthy();
      expect(screen.getByTestId('owner-parking-card-owner-2')).toBeTruthy();
    });

    expect(mockListOwnerParkingSpots).toHaveBeenCalledWith(
      'mock-user-1',
      {
        limit: 10,
        offset: 0,
      },
      true,
    );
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
    jest.spyOn(Keyboard, 'dismiss').mockImplementation(() => undefined);
    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-card-owner-1')).toBeTruthy();
    });

    fireEvent.changeText(screen.getByTestId('owner-parking-search-input'), 'bellevue');

    expect(screen.queryByTestId('owner-parking-card-owner-1')).toBeNull();
    expect(screen.getByTestId('owner-parking-card-owner-2')).toBeTruthy();

    fireEvent(screen.getByTestId('owner-parking-search-input'), 'submitEditing');
    expect(Keyboard.dismiss).toHaveBeenCalledTimes(1);

    fireEvent.changeText(screen.getByTestId('owner-parking-search-input'), 'missing');
    expect(screen.getByTestId('owner-parking-search-empty-state')).toBeTruthy();
  });

  it('resolves cover photo ids for owner spots', async () => {
    mockListOwnerParkingSpots.mockResolvedValueOnce([
      {
        ...OWNER_SPOTS[0],
        coverPhotoId: 'photo-1',
      },
    ]);

    renderOwnerScreen();

    await waitFor(() => {
      expect(mockDispatch).toHaveBeenCalledWith({ payload: 'photo-1', type: 'parking/photo' });
      expect(screen.getByTestId('owner-parking-card-owner-1')).toBeTruthy();
    });
  });

  it('keeps owner cards when a cover photo download result has no URL', async () => {
    mockListOwnerParkingSpots.mockResolvedValueOnce([
      {
        ...OWNER_SPOTS[0],
        coverPhotoId: 'missing-photo',
      },
    ]);
    mockDispatch.mockResolvedValueOnce({});

    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-card-owner-1')).toBeTruthy();
    });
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

    fireEvent.press(screen.getByTestId('owner-parking-create-button'));
    expect(mockPush).toHaveBeenCalledWith('/parking/create-listing');
  });

  it('opens the create listing screen from owner actions', async () => {
    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-add-button')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('owner-parking-add-button'));

    expect(mockPush).toHaveBeenCalledWith('/parking/create-listing');
  });

  it('opens the manage spot screen from an owner spot card', async () => {
    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-card-owner-1-manage-button')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('owner-parking-card-owner-1-manage-button'));

    expect(mockPush).toHaveBeenCalledWith({
      pathname: '/parking/manage/[id]',
      params: { id: 'owner-1' },
    });
  });

  it('shows a styled retry action when owner spots fail to load', async () => {
    mockListOwnerParkingSpots
      .mockRejectedValueOnce(new Error('invalid or expired token'))
      .mockResolvedValueOnce([]);

    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-error')).toBeTruthy();
    });

    expect(screen.getByText('Try Again')).toBeTruthy();

    fireEvent.press(screen.getByTestId('owner-parking-retry-button'));

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-empty-state')).toBeTruthy();
    });
    expect(mockListOwnerParkingSpots).toHaveBeenCalledTimes(2);
  });

  it('does not load more when scrolling away from the end or without another page', async () => {
    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-card-owner-1')).toBeTruthy();
    });

    fireEvent.scroll(screen.getByTestId('owner-parking-scroll'), {
      nativeEvent: {
        contentOffset: { y: 0 },
        contentSize: { height: 1000, width: 390 },
        layoutMeasurement: { height: 200, width: 390 },
      },
    });
    fireEvent.scroll(screen.getByTestId('owner-parking-scroll'), {
      nativeEvent: {
        contentOffset: { y: 900 },
        contentSize: { height: 1000, width: 390 },
        layoutMeasurement: { height: 200, width: 390 },
      },
    });

    expect(mockListOwnerParkingSpots).toHaveBeenCalledTimes(1);
  });

  it('shows and retries a load-more error', async () => {
    const firstPage = Array.from({ length: 10 }, (_, index) => ({
      ...OWNER_SPOTS[index % OWNER_SPOTS.length],
      id: `owner-error-page-${index}`,
      title: `Owner error page ${index}`,
    }));
    const retryPage = [
      {
        ...OWNER_SPOTS[0],
        id: 'owner-error-retry',
        title: 'Retry Garage',
      },
    ];
    mockListOwnerParkingSpots
      .mockResolvedValueOnce(firstPage)
      .mockRejectedValueOnce(new Error('More spots failed'))
      .mockResolvedValueOnce(retryPage);

    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByText('Owner error page 9')).toBeTruthy();
    });

    fireEvent.scroll(screen.getByTestId('owner-parking-scroll'), {
      nativeEvent: {
        contentOffset: { y: 900 },
        contentSize: { height: 1000, width: 390 },
        layoutMeasurement: { height: 200, width: 390 },
      },
    });

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-load-more-error')).toBeTruthy();
      expect(screen.getByText('More spots failed')).toBeTruthy();
    });

    fireEvent.press(screen.getByText('Try again'));

    await waitFor(() => {
      expect(screen.getByText('Retry Garage')).toBeTruthy();
    });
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

  it('uses tablet sizing for the empty owner state', async () => {
    mockUseDevice.mockReturnValue({
      isLandscape: true,
      isLargeTablet: true,
      isTablet: true,
      longestSide: 1024,
      screenHeight: 768,
      screenWidth: 1024,
      shortestSide: 768,
    });
    mockListOwnerParkingSpots.mockResolvedValueOnce([]);

    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-empty-state')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('owner-parking-create-button'));
    expect(mockPush).toHaveBeenCalledWith('/parking/create-listing');
  });

  it('shows tablet loading-more feedback while the next page is pending', async () => {
    mockUseDevice.mockReturnValue({
      isLandscape: true,
      isLargeTablet: true,
      isTablet: true,
      longestSide: 1024,
      screenHeight: 768,
      screenWidth: 1024,
      shortestSide: 768,
    });
    const firstPage = Array.from({ length: 10 }, (_, index) => ({
      ...OWNER_SPOTS[index % OWNER_SPOTS.length],
      id: `owner-loading-page-${index}`,
      title: `Owner loading page ${index}`,
    }));
    let resolveNextPage: ((spots: OwnerParkingSpot[]) => void) | undefined;
    mockListOwnerParkingSpots.mockResolvedValueOnce(firstPage).mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          resolveNextPage = resolve;
        }),
    );

    renderOwnerScreen();

    await waitFor(() => {
      expect(screen.getByText('Owner loading page 9')).toBeTruthy();
    });

    fireEvent.scroll(screen.getByTestId('owner-parking-scroll'), {
      nativeEvent: {
        contentOffset: { y: 900 },
        contentSize: { height: 1000, width: 1024 },
        layoutMeasurement: { height: 200, width: 1024 },
      },
    });

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-loading-more')).toBeTruthy();
    });

    await act(async () => {
      resolveNextPage?.([]);
    });
  });

  it('redirects users who do not have the parking_owner role', async () => {
    renderOwnerScreen('normal_user');

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-access-denied')).toBeTruthy();
      expect(mockReplace).toHaveBeenCalledWith('/(tabs)/profile');
    });

    expect(mockListOwnerParkingSpots).not.toHaveBeenCalled();
  });

  it('uses tablet copy sizes for denied owner access', async () => {
    mockUseDevice.mockReturnValue({
      isLandscape: true,
      isLargeTablet: true,
      isTablet: true,
      longestSide: 1024,
      screenHeight: 768,
      screenWidth: 1024,
      shortestSide: 768,
    });

    renderOwnerScreen('normal_user');

    await waitFor(() => {
      expect(screen.getByTestId('owner-parking-access-denied')).toBeTruthy();
    });
  });
});
