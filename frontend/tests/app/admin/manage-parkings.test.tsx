import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import AdminManageParkingsScreen from '@/app/admin/manage-parkings';
import { deleteAdminParkingListing, getAdminParkingListings } from '@/services/admin';
import type { ExploreParkingItem } from '@/services/parking/types';
import { authReducer, type AuthState } from '@/store/slices/auth-slice';

const mockRouterBack = jest.fn();
const mockRouterReplace = jest.fn();

jest.mock('@/services/admin', () => ({
  deleteAdminParkingListing: jest.fn(),
  getAdminParkingListings: jest.fn(),
}));

jest.mock('expo-router', () => {
  const { Text } = jest.requireActual('react-native') as typeof import('react-native');

  return {
    Redirect: ({ href }: { href: string }) => <Text testID="admin-parkings-redirect">{href}</Text>,
    useRouter: () => ({
      back: mockRouterBack,
      canGoBack: () => true,
      replace: mockRouterReplace,
    }),
  };
});

const PARKINGS: ExploreParkingItem[] = [
  {
    id: 'parking-1',
    title: 'Downtown Secure Spot',
    addressShort: '123 Main St, New York',
    searchText: 'Downtown Secure Spot 123 Main St New York',
    latitude: 40.7128,
    longitude: -74.006,
    priceFrom: 15,
    pricingMode: 'per_hour',
    ratingAvg: 4.8,
    ratingCount: 12,
    distanceMeters: 0,
    coverPhotoId: null,
  },
  {
    id: 'parking-2',
    title: 'Airport Garage B3',
    addressShort: '45 Terminal Rd, Queens',
    searchText: 'Airport Garage B3 45 Terminal Rd Queens',
    latitude: 40.6413,
    longitude: -73.7781,
    priceFrom: 22,
    pricingMode: 'per_hour',
    ratingAvg: 4.6,
    ratingCount: 8,
    distanceMeters: 0,
    coverPhotoId: null,
  },
];

function renderScreen(role: 'admin' | 'normal_user' = 'admin') {
  const preloadedState: { auth: AuthState } = {
    auth: {
      status: 'authenticated',
      user: {
        id: 'user-1',
        email: 'user@parkly.app',
        firstname: 'Test',
        lastname: 'User',
        role,
      },
      accessToken: 'access-token',
      refreshToken: 'refresh-token',
      profileModePreferences: {},
      error: null,
      isHydrated: true,
    },
  };

  const store = configureStore({
    reducer: { auth: authReducer },
    preloadedState,
  });

  return render(
    <Provider store={store}>
      <AdminManageParkingsScreen />
    </Provider>,
  );
}

describe('AdminManageParkingsScreen', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    (deleteAdminParkingListing as jest.Mock).mockResolvedValue(undefined);
    (getAdminParkingListings as jest.Mock).mockResolvedValue(PARKINGS);
  });

  it('renders parking listings for admins', async () => {
    renderScreen();

    expect(screen.getByTestId('admin-manage-parkings-screen')).toBeTruthy();

    await waitFor(() => {
      expect(screen.getByText('Downtown Secure Spot')).toBeTruthy();
      expect(screen.getByText('Airport Garage B3')).toBeTruthy();
    });

    expect(screen.getByTestId('admin-parking-card-parking-1')).toBeTruthy();
    expect(getAdminParkingListings).toHaveBeenCalledWith({ limit: 50, offset: 0 });
  });

  it('shows the empty state when no parkings exist', async () => {
    (getAdminParkingListings as jest.Mock).mockResolvedValueOnce([]);

    renderScreen();

    await waitFor(() => {
      expect(screen.getByTestId('admin-parkings-empty')).toBeTruthy();
    });

    expect(screen.getByText('No parking spots yet')).toBeTruthy();
  });

  it('opens the delete modal and removes a parking after confirmation', async () => {
    renderScreen();

    await waitFor(() => {
      expect(screen.getByTestId('admin-parking-delete-parking-1')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('admin-parking-delete-parking-1'));
    expect(screen.getByTestId('admin-delete-parking-modal')).toBeTruthy();

    fireEvent.press(screen.getByTestId('admin-delete-remove-related'));
    fireEvent.press(screen.getByTestId('admin-delete-confirm'));

    await waitFor(() => {
      expect(deleteAdminParkingListing).toHaveBeenCalledWith('parking-1', {
        removeRelatedReservations: true,
      });
    });

    await waitFor(() => {
      expect(screen.queryByText('Downtown Secure Spot')).toBeNull();
      expect(screen.getByText('Airport Garage B3')).toBeTruthy();
    });
  });

  it('loads another page of parking listings', async () => {
    const firstPage = Array.from({ length: 50 }, (_, index) => ({
      ...PARKINGS[index % PARKINGS.length],
      id: `parking-page-1-${index}`,
      title: `Parking page 1 ${index}`,
    }));
    const secondPage = [
      {
        ...PARKINGS[0],
        id: 'parking-page-2-1',
        title: 'Overflow Lot',
      },
    ];
    (getAdminParkingListings as jest.Mock)
      .mockResolvedValueOnce(firstPage)
      .mockResolvedValueOnce(secondPage);

    renderScreen();

    await waitFor(() => {
      expect(screen.getByText('Parking page 1 49')).toBeTruthy();
    });

    fireEvent.scroll(screen.getByTestId('admin-parkings-list'), {
      nativeEvent: {
        contentOffset: { y: 900 },
        contentSize: { height: 1000, width: 390 },
        layoutMeasurement: { height: 200, width: 390 },
      },
    });

    await waitFor(() => {
      expect(getAdminParkingListings).toHaveBeenLastCalledWith({ limit: 50, offset: 50 });
      expect(screen.getByText('Overflow Lot')).toBeTruthy();
    });
  });

  it('redirects non-admin users away from the screen', () => {
    renderScreen('normal_user');

    expect(screen.getByTestId('admin-parkings-redirect').props.children).toBe('/profile');
  });
});
