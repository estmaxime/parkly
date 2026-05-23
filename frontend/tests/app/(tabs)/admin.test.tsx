import { configureStore } from '@reduxjs/toolkit';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import AdminScreen from '@/app/(tabs)/admin';
import { getAdminDashboardSummary } from '@/services/admin';
import { authReducer, type AuthState } from '@/store/slices/auth-slice';

const mockPush = jest.fn();

jest.mock('@/services/admin', () => ({
  getAdminDashboardSummary: jest.fn(),
}));

jest.mock('expo-router', () => {
  const React = jest.requireActual('react') as typeof import('react');
  const { Text } = jest.requireActual('react-native') as typeof import('react-native');

  return {
    Redirect: ({ href }: { href: string }) => <Text testID="admin-redirect">{href}</Text>,
    useFocusEffect: (callback: () => void | (() => void)) => {
      React.useEffect(() => callback(), [callback]);
    },
    useRouter: () => ({ push: mockPush }),
  };
});

function renderAdmin(role: 'admin' | 'normal_user' = 'admin') {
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
      <AdminScreen />
    </Provider>,
  );
}

function createDeferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason?: unknown) => void;
  const promise = new Promise<T>((promiseResolve, promiseReject) => {
    resolve = promiseResolve;
    reject = promiseReject;
  });

  return { promise, reject, resolve };
}

describe('AdminScreen', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockPush.mockReset();
    (getAdminDashboardSummary as jest.Mock).mockResolvedValue({
      users: 1240,
      parkings: 3510,
    });
  });

  it('renders the admin dashboard metrics and management actions', async () => {
    renderAdmin('admin');

    expect(screen.getByTestId('admin-screen')).toBeTruthy();
    expect(screen.getByText('Admin Dashboard')).toBeTruthy();

    await waitFor(() => {
      expect(screen.getByText('1,240')).toBeTruthy();
      expect(screen.getByText('3,510')).toBeTruthy();
    });

    expect(screen.getByTestId('admin-stat-users')).toBeTruthy();
    expect(screen.getByTestId('admin-stat-spots')).toBeTruthy();
    expect(screen.getByTestId('admin-manage-parkings')).toBeTruthy();
    expect(screen.getByTestId('admin-manage-users')).toBeTruthy();
  });

  it('opens the manage parkings route from the management action', async () => {
    renderAdmin('admin');

    await waitFor(() => {
      expect(screen.getByText('1,240')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('admin-manage-parkings'));

    expect(mockPush).toHaveBeenCalledWith('/admin/manage-parkings');
  });

  it('opens the manage users route from the management action', async () => {
    renderAdmin('admin');

    await waitFor(() => {
      expect(screen.getByText('1,240')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('admin-manage-users'));

    expect(mockPush).toHaveBeenCalledWith('/admin/manage-users');
  });

  it('shows a metrics error when the dashboard summary cannot load', async () => {
    (getAdminDashboardSummary as jest.Mock).mockRejectedValueOnce(new Error('Metrics offline'));

    renderAdmin('admin');

    await waitFor(() => {
      expect(screen.getByTestId('admin-metrics-error')).toBeTruthy();
    });
    expect(screen.getAllByText('--').length).toBeGreaterThanOrEqual(2);
  });

  it('ignores a dashboard summary that resolves after unmount', async () => {
    const deferred = createDeferred<{ users: number; parkings: number }>();
    (getAdminDashboardSummary as jest.Mock).mockReturnValueOnce(deferred.promise);

    const { unmount } = renderAdmin('admin');
    unmount();

    await act(async () => {
      deferred.resolve({ users: 1, parkings: 2 });
      await deferred.promise;
    });

    expect(getAdminDashboardSummary).toHaveBeenCalledTimes(1);
  });

  it('ignores a dashboard summary error that rejects after unmount', async () => {
    const deferred = createDeferred<{ users: number; parkings: number }>();
    (getAdminDashboardSummary as jest.Mock).mockReturnValueOnce(deferred.promise);

    const { unmount } = renderAdmin('admin');
    unmount();

    await act(async () => {
      deferred.reject(new Error('late failure'));
      await expect(deferred.promise).rejects.toThrow('late failure');
    });

    expect(getAdminDashboardSummary).toHaveBeenCalledTimes(1);
  });

  it('redirects non-admin users away from the dashboard', () => {
    renderAdmin('normal_user');

    expect(screen.getByTestId('admin-redirect').props.children).toBe('/profile');
  });
});
