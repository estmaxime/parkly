import { configureStore } from '@reduxjs/toolkit';
import { render, screen } from '@testing-library/react-native';
import React from 'react';
import { StyleSheet } from 'react-native';
import { Provider } from 'react-redux';

import { AdminDeleteParkingModal } from '@/components/admin/admin-delete-parking-modal';
import { themeReducer } from '@/store/slices/theme-slice';

function renderModal() {
  const store = configureStore({
    reducer: { theme: themeReducer },
    preloadedState: {
      theme: {
        appearancePreference: 'highContrastDark' as const,
        hasCustomAppearancePreference: true,
      },
    },
  });

  return render(
    <Provider store={store}>
      <AdminDeleteParkingModal
        isDeleting={false}
        onCancel={jest.fn()}
        onConfirm={jest.fn()}
        onToggleRemoveRelated={jest.fn()}
        parking={{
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
        }}
        removeRelatedReservations={false}
      />
    </Provider>,
  );
}

describe('AdminDeleteParkingModal', () => {
  it('uses a visible high-contrast border for the cancel button', () => {
    renderModal();

    const cancelButtonSurface = screen.getByTestId('admin-delete-cancel-surface');
    const resolvedStyle = StyleSheet.flatten(cancelButtonSurface.props.style);

    expect(resolvedStyle?.borderColor).toBe('#FFFFFF');
    expect(resolvedStyle?.borderWidth).toBe(1);
  });
});
