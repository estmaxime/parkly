import { configureStore } from '@reduxjs/toolkit';
import { render, screen } from '@testing-library/react-native';
import React from 'react';
import { StyleSheet } from 'react-native';
import { Provider } from 'react-redux';

import { DeleteListingModal } from '@/components/parking/manage-spot-controls';
import { themeReducer } from '@/store/slices/theme-slice';

function renderDeleteListingModal() {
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
      <DeleteListingModal isDeleting={false} onCancel={jest.fn()} onConfirm={jest.fn()} visible />
    </Provider>,
  );
}

describe('DeleteListingModal', () => {
  it('uses a visible high-contrast border for the cancel button', () => {
    renderDeleteListingModal();

    const cancelButtonSurface = screen.getByTestId('delete-listing-cancel-button-surface');
    const resolvedStyle = StyleSheet.flatten(cancelButtonSurface.props.style);

    expect(resolvedStyle?.borderColor).toBe('#FFFFFF');
    expect(resolvedStyle?.borderWidth).toBe(1);
  });
});
