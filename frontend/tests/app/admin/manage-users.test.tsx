import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import AdminManageUsersScreen from '@/app/admin/manage-users';
import { type AdminUser, deleteAdminUser, getAdminUsers } from '@/services/admin';
import { authReducer, type AuthState } from '@/store/slices/auth-slice';
import { AppError } from '@/utils/error';

const mockBack = jest.fn();

jest.mock('@/services/admin', () => ({
  deleteAdminUser: jest.fn(),
  getAdminUsers: jest.fn(),
}));

jest.mock('expo-router', () => {
  const React = jest.requireActual('react') as typeof import('react');
  const { Text } = jest.requireActual('react-native') as typeof import('react-native');

  return {
    Redirect: ({ href }: { href: string }) => <Text testID="admin-users-redirect">{href}</Text>,
    useFocusEffect: (callback: () => void | (() => void)) => {
      React.useEffect(() => callback(), [callback]);
    },
    useRouter: () => ({ back: mockBack }),
  };
});

const mockUsers: AdminUser[] = [
  {
    avatarUrl: null,
    email: 'alice@example.com',
    firstname: 'Alice',
    id: 'user-alice',
    lastname: 'Johnson',
    role: 'normal_user',
  },
  {
    avatarUrl: null,
    email: 'bob.parking@test.co',
    firstname: 'Bob',
    id: 'user-bob',
    lastname: 'Smith',
    role: 'parking_owner',
  },
];

function renderManageUsers(role: 'admin' | 'normal_user' = 'admin') {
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
      <AdminManageUsersScreen />
    </Provider>,
  );
}

describe('AdminManageUsersScreen', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockBack.mockReset();
    (getAdminUsers as jest.Mock).mockResolvedValue(mockUsers);
    (deleteAdminUser as jest.Mock).mockResolvedValue(undefined);
  });

  it('renders users from the admin users endpoint', async () => {
    renderManageUsers('admin');

    expect(screen.getByTestId('admin-manage-users-screen')).toBeTruthy();
    expect(screen.getByPlaceholderText('Search users...')).toBeTruthy();

    await waitFor(() => {
      expect(screen.getByText('Alice Johnson')).toBeTruthy();
      expect(screen.getByText('bob.parking@test.co')).toBeTruthy();
    });

    expect(getAdminUsers).toHaveBeenCalledWith({ limit: 50, offset: 0 });
  });

  it('requests filtered users when a role filter is selected', async () => {
    renderManageUsers('admin');

    await waitFor(() => {
      expect(getAdminUsers).toHaveBeenCalledTimes(1);
    });

    fireEvent.press(screen.getByTestId('admin-users-filter-owners'));

    await waitFor(() => {
      expect(getAdminUsers).toHaveBeenLastCalledWith({
        limit: 50,
        offset: 0,
        role: 'parking_owner',
      });
    });
  });

  it('requests searched users when the search text changes', async () => {
    renderManageUsers('admin');

    fireEvent.changeText(screen.getByTestId('admin-users-search'), 'alice');

    await waitFor(() => {
      expect(getAdminUsers).toHaveBeenLastCalledWith({
        limit: 50,
        offset: 0,
        search: 'alice',
      });
    });
  });

  it('loads another page of users', async () => {
    const firstPage = Array.from({ length: 50 }, (_, index) => ({
      ...mockUsers[index % mockUsers.length],
      email: `user-${index}@example.com`,
      firstname: `User${index}`,
      id: `user-page-1-${index}`,
      lastname: 'One',
    }));
    const secondPage = [
      {
        ...mockUsers[0],
        email: 'overflow@example.com',
        firstname: 'Overflow',
        id: 'user-page-2-1',
        lastname: 'User',
      },
    ];
    (getAdminUsers as jest.Mock).mockResolvedValueOnce(firstPage).mockResolvedValueOnce(secondPage);

    renderManageUsers('admin');

    await waitFor(() => {
      expect(screen.getByText('User49 One')).toBeTruthy();
    });

    fireEvent.scroll(screen.getByTestId('admin-users-scroll'), {
      nativeEvent: {
        contentOffset: { y: 900 },
        contentSize: { height: 1000, width: 390 },
        layoutMeasurement: { height: 200, width: 390 },
      },
    });

    await waitFor(() => {
      expect(getAdminUsers).toHaveBeenLastCalledWith({ limit: 50, offset: 50 });
      expect(screen.getByText('Overflow User')).toBeTruthy();
    });
  });

  it('renders the Figma empty state when no users are returned', async () => {
    (getAdminUsers as jest.Mock).mockResolvedValueOnce([]);

    renderManageUsers('admin');

    await waitFor(() => {
      expect(screen.getByTestId('admin-users-empty')).toBeTruthy();
      expect(screen.getByText('No users found')).toBeTruthy();
      expect(screen.getByText('When users register, they will appear here.')).toBeTruthy();
    });
  });

  it('shows the delete modal and removes the user after confirmation', async () => {
    renderManageUsers('admin');

    await waitFor(() => {
      expect(screen.getByText('Alice Johnson')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('admin-delete-user-user-alice'));

    expect(screen.getByTestId('admin-delete-user-modal')).toBeTruthy();
    expect(screen.getByText('Delete user?')).toBeTruthy();
    expect(screen.getByText('Delete user only')).toBeTruthy();
    expect(screen.getByText('Delete user + listings')).toBeTruthy();

    fireEvent.press(screen.getByTestId('admin-delete-user-listings-option'));

    expect(
      screen.getByTestId('admin-delete-user-listings-option').props.accessibilityState.checked,
    ).toBe(true);

    fireEvent.press(screen.getByTestId('admin-delete-confirm'));

    await waitFor(() => {
      expect(deleteAdminUser).toHaveBeenCalledWith('user-alice', {
        deleteListingsWithBookings: true,
      });
      expect(screen.queryByText('Alice Johnson')).toBeNull();
    });
  });

  it('keeps the user visible and shows a clear message when admin deletion fails', async () => {
    (deleteAdminUser as jest.Mock).mockRejectedValueOnce(
      new AppError({
        message: 'Cannot delete this user',
        status: 403,
      }),
    );

    renderManageUsers('admin');

    await waitFor(() => {
      expect(screen.getByText('Alice Johnson')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('admin-delete-user-user-alice'));
    fireEvent.press(screen.getByTestId('admin-delete-confirm'));

    await waitFor(() => {
      expect(deleteAdminUser).toHaveBeenCalledWith('user-alice', {
        deleteListingsWithBookings: false,
      });
      expect(screen.getByTestId('admin-delete-user-error')).toBeTruthy();
      expect(screen.getByText('Cannot delete this user')).toBeTruthy();
    });

    expect(screen.getAllByText('Alice Johnson').length).toBeGreaterThan(0);
  });

  it('navigates back from the header button', async () => {
    renderManageUsers('admin');

    await waitFor(() => {
      expect(screen.getByText('Alice Johnson')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('admin-manage-users-back'));

    expect(mockBack).toHaveBeenCalledTimes(1);
  });

  it('redirects non-admin users away from the manage users screen', () => {
    renderManageUsers('normal_user');

    expect(screen.getByTestId('admin-users-redirect').props.children).toBe('/profile');
    expect(getAdminUsers).not.toHaveBeenCalled();
  });
});
