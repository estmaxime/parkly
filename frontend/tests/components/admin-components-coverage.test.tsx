import { Feather } from '@expo/vector-icons';
import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen } from '@testing-library/react-native';
import React from 'react';
import { Text } from 'react-native';
import { Provider } from 'react-redux';

import { AdminDeleteParkingModal } from '@/components/admin/admin-delete-parking-modal';
import { AdminManagementRow } from '@/components/admin/admin-management-row';
import { AdminParkingCard } from '@/components/admin/admin-parking-card';
import { AdminUserRow } from '@/components/admin/admin-user-row';
import * as adminUsers from '@/components/admin/admin-users';
import {
  ADMIN_USERS_MODULE_LOADED,
  AdminUserAvatar,
  DeleteUserModal,
  FilterChip,
  getDisplayName,
  PAGE_LIMIT,
} from '@/components/admin/admin-users';
import type { AppearancePreference } from '@/constants/theme';
import type { AdminParkingListing, AdminUser } from '@/services/admin';
import { themeReducer } from '@/store/slices/theme-slice';

const parking: AdminParkingListing = {
  addressShort: '123 Main St, New York',
  coverPhotoId: 'https://cdn.example.test/parking.jpg',
  distanceMeters: 0,
  id: 'parking-coverage',
  latitude: 40.7128,
  longitude: -74.006,
  priceFrom: 12.5,
  pricingMode: 'per_hour',
  ratingAvg: 4.8,
  ratingCount: 12,
  searchText: 'Downtown Secure Spot 123 Main St New York',
  title: 'Downtown Secure Spot',
};

const user: AdminUser = {
  avatarUrl: 'https://cdn.example.test/alice.jpg',
  email: 'alice@example.com',
  firstname: 'Alice',
  id: 'user-alice',
  lastname: 'Johnson',
  role: 'normal_user',
};

function renderWithTheme(
  children: React.ReactElement,
  appearancePreference: AppearancePreference = 'dark',
) {
  const store = configureStore({
    reducer: { theme: themeReducer },
    preloadedState: {
      theme: {
        appearancePreference,
        hasCustomAppearancePreference: true,
      },
    },
  });

  return render(<Provider store={store}>{children}</Provider>);
}

describe('admin component coverage', () => {
  it('covers the admin users barrel exports', () => {
    expect(ADMIN_USERS_MODULE_LOADED).toBe(true);
    expect(PAGE_LIMIT).toBe(50);
    expect(adminUsers.ADMIN_USERS_MODULE_LOADED).toBe(true);
    expect(adminUsers.PAGE_LIMIT).toBe(50);
    expect(getDisplayName(user)).toBe('Alice Johnson');
    expect(AdminUserAvatar).toBeTruthy();
    expect(DeleteUserModal).toBeTruthy();
    expect(FilterChip).toBeTruthy();
  });

  it('renders parking cards with remote images and alternate price formats', () => {
    const onDeletePress = jest.fn();
    renderWithTheme(
      <>
        <AdminParkingCard onDeletePress={onDeletePress} parking={parking} testID="parking-card" />
        <AdminParkingCard
          onDeletePress={onDeletePress}
          parking={{ ...parking, id: 'parking-nan', priceFrom: Number.NaN }}
          testID="parking-card-nan"
        />
      </>,
    );

    fireEvent.press(screen.getByTestId('admin-parking-delete-parking-coverage'));
    expect(onDeletePress).toHaveBeenCalledWith(parking);
  });

  it('renders user avatars with remote images and forwards row delete presses', () => {
    const onDeletePress = jest.fn();
    renderWithTheme(
      <>
        <AdminUserAvatar size={32} user={user} />
        <AdminUserRow onDeletePress={onDeletePress} user={user} />
      </>,
    );

    fireEvent.press(screen.getByTestId('admin-delete-user-user-alice'));
    expect(onDeletePress).toHaveBeenCalledWith(user);
  });

  it('covers pressed and inactive filter chip styles', () => {
    const onPress = jest.fn();
    renderWithTheme(
      <FilterChip isActive={false} label="Owners" onPress={onPress} testID="owners-chip" />,
    );

    fireEvent.press(screen.getByTestId('owners-chip'));
    expect(onPress).toHaveBeenCalledTimes(1);
  });

  it('covers management row normal and high-contrast-light branches', () => {
    const onPress = jest.fn();
    renderWithTheme(
      <AdminManagementRow
        icon={<Text>P</Text>}
        onPress={onPress}
        subtitle="View and delete listings"
        title="Manage Parkings"
      />,
      'light',
    );

    fireEvent.press(screen.getByRole('button'));
    expect(onPress).toHaveBeenCalledTimes(1);

    const { unmount } = renderWithTheme(
      <AdminManagementRow
        icon={<Feather name="users" size={16} />}
        subtitle="Review accounts"
        testID="high-contrast-row"
        title="Manage Users"
      />,
      'highContrastLight',
    );

    expect(screen.getByTestId('high-contrast-row-surface')).toBeTruthy();
    unmount();
  });

  it('covers delete parking modal remote images', () => {
    renderWithTheme(
      <AdminDeleteParkingModal
        isDeleting={false}
        onCancel={jest.fn()}
        onConfirm={jest.fn()}
        onToggleRemoveRelated={jest.fn()}
        parking={parking}
        removeRelatedReservations={false}
      />,
    );

    expect(screen.getByTestId('admin-delete-remove-related')).toBeTruthy();
    expect(screen.getByTestId('admin-delete-cancel')).toBeTruthy();
  });

  it('covers delete user modal option changes', () => {
    const onModeChange = jest.fn();
    renderWithTheme(
      <DeleteUserModal
        deleteMode="userWithListings"
        errorMessage={null}
        isDeleting={false}
        onCancel={jest.fn()}
        onConfirm={jest.fn()}
        onModeChange={onModeChange}
        user={user}
      />,
    );

    fireEvent.press(screen.getByTestId('admin-delete-user-only-option'));
    expect(onModeChange).toHaveBeenCalledWith('userOnly');
  });
});
