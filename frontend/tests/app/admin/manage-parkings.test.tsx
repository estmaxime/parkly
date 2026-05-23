import { configureStore } from '@reduxjs/toolkit';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import AdminManageParkingsScreen from '@/app/admin/manage-parkings';
import { deleteAdminParkingListing, getAdminParkingListings } from '@/services/admin';
import type { ExploreParkingItem } from '@/services/parking/types';
import { authReducer, type AuthState } from '@/store/slices/auth-slice';

const mockRouterBack = jest.fn();
const mockRouterReplace = jest.fn();
let mockCanGoBack = true;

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
      canGoBack: () => mockCanGoBack,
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
    searchText: undefined,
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

function createDeferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason?: unknown) => void;
  const promise = new Promise<T>((promiseResolve, promiseReject) => {
    resolve = promiseResolve;
    reject = promiseReject;
  });

  return { promise, reject, resolve };
}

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
    mockCanGoBack = true;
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

  it('filters parking listings from the search field', async () => {
    renderScreen();

    await waitFor(() => {
      expect(screen.getByText('Downtown Secure Spot')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('admin-parkings-search-toggle'));
    fireEvent.changeText(screen.getByTestId('admin-parkings-search-input'), 'airport');

    expect(screen.queryByText('Downtown Secure Spot')).toBeNull();
    expect(screen.getByText('Airport Garage B3')).toBeTruthy();

    fireEvent.changeText(screen.getByTestId('admin-parkings-search-input'), 'missing');
    expect(screen.getByTestId('admin-parkings-empty')).toBeTruthy();
  });

  it('shows and retries the initial parking load error', async () => {
    (getAdminParkingListings as jest.Mock)
      .mockRejectedValueOnce(new Error('Listings offline'))
      .mockResolvedValueOnce(PARKINGS);

    renderScreen();

    await waitFor(() => {
      expect(screen.getByTestId('admin-parkings-error')).toBeTruthy();
      expect(screen.getByText('Listings offline')).toBeTruthy();
    });

    fireEvent.press(screen.getByText('Retry'));

    await waitFor(() => {
      expect(screen.getByText('Downtown Secure Spot')).toBeTruthy();
    });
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

  it('closes the delete modal from cancel and keeps it open while deleting', async () => {
    const deleteRequest = createDeferred<void>();
    (deleteAdminParkingListing as jest.Mock).mockReturnValueOnce(deleteRequest.promise);

    renderScreen();

    await waitFor(() => {
      expect(screen.getByTestId('admin-parking-delete-parking-1')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('admin-parking-delete-parking-1'));
    fireEvent.press(screen.getByTestId('admin-delete-cancel'));
    await waitFor(() => {
      expect(screen.queryByTestId('admin-delete-parking-modal')).toBeNull();
    });

    fireEvent.press(screen.getByTestId('admin-parking-delete-parking-1'));
    fireEvent.press(screen.getByTestId('admin-delete-confirm'));

    await waitFor(() => {
      expect(screen.getByText('Deleting')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('admin-delete-cancel'));
    expect(screen.getByTestId('admin-delete-parking-modal')).toBeTruthy();

    await act(async () => {
      deleteRequest.resolve();
      await deleteRequest.promise;
    });
  });

  it('shows a delete error when removing a parking fails', async () => {
    (deleteAdminParkingListing as jest.Mock).mockRejectedValueOnce(new Error('Delete failed'));

    renderScreen();

    await waitFor(() => {
      expect(screen.getByTestId('admin-parking-delete-parking-1')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('admin-parking-delete-parking-1'));
    fireEvent.press(screen.getByTestId('admin-delete-confirm'));

    await waitFor(() => {
      expect(screen.getByTestId('admin-delete-error')).toBeTruthy();
      expect(screen.getAllByText('Delete failed').length).toBeGreaterThan(0);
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

  it('does not load more when scrolling away from the end or without another page', async () => {
    renderScreen();

    await waitFor(() => {
      expect(screen.getByText('Downtown Secure Spot')).toBeTruthy();
    });

    fireEvent.scroll(screen.getByTestId('admin-parkings-list'), {
      nativeEvent: {
        contentOffset: { y: 0 },
        contentSize: { height: 1000, width: 390 },
        layoutMeasurement: { height: 200, width: 390 },
      },
    });
    fireEvent.scroll(screen.getByTestId('admin-parkings-list'), {
      nativeEvent: {
        contentOffset: { y: 900 },
        contentSize: { height: 1000, width: 390 },
        layoutMeasurement: { height: 200, width: 390 },
      },
    });

    expect(getAdminParkingListings).toHaveBeenCalledTimes(1);
  });

  it('shows and retries a load-more parking error', async () => {
    const firstPage = Array.from({ length: 50 }, (_, index) => ({
      ...PARKINGS[index % PARKINGS.length],
      id: `parking-more-${index}`,
      title: `Parking more ${index}`,
    }));
    const finalPage = [
      {
        ...PARKINGS[0],
        id: 'parking-retry',
        title: 'Retry Lot',
      },
    ];
    (getAdminParkingListings as jest.Mock)
      .mockResolvedValueOnce(firstPage)
      .mockRejectedValueOnce(new Error('More listings failed'))
      .mockResolvedValueOnce(finalPage);

    renderScreen();

    await waitFor(() => {
      expect(screen.getByText('Parking more 49')).toBeTruthy();
    });

    fireEvent.scroll(screen.getByTestId('admin-parkings-list'), {
      nativeEvent: {
        contentOffset: { y: 900 },
        contentSize: { height: 1000, width: 390 },
        layoutMeasurement: { height: 200, width: 390 },
      },
    });

    await waitFor(() => {
      expect(screen.getByTestId('admin-parkings-load-more-error')).toBeTruthy();
      expect(screen.getByText('More listings failed')).toBeTruthy();
    });

    fireEvent.press(screen.getByText('Try again'));

    await waitFor(() => {
      expect(screen.getByText('Retry Lot')).toBeTruthy();
    });
  });

  it('replaces with admin route when the back stack is empty', async () => {
    mockCanGoBack = false;
    renderScreen();

    await waitFor(() => {
      expect(screen.getByText('Downtown Secure Spot')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('admin-parkings-back'));

    expect(mockRouterReplace).toHaveBeenCalledWith('/admin');
  });

  it('navigates back when a back stack is available', async () => {
    renderScreen();

    await waitFor(() => {
      expect(screen.getByText('Downtown Secure Spot')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('admin-parkings-back'));

    expect(mockRouterBack).toHaveBeenCalledTimes(1);
  });

  it('redirects non-admin users away from the screen', () => {
    renderScreen('normal_user');

    expect(screen.getByTestId('admin-parkings-redirect').props.children).toBe('/profile');
  });
});
