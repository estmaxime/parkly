import { configureStore } from '@reduxjs/toolkit';
import { render, screen } from '@testing-library/react-native';
import React from 'react';
import { StyleSheet, Text } from 'react-native';
import { Provider } from 'react-redux';

import { AdminManagementRow } from '@/components/admin/admin-management-row';
import { themeReducer } from '@/store/slices/theme-slice';

function renderRow() {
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
      <AdminManagementRow
        testID="admin-management-row"
        title="Manage Parkings"
        subtitle="View and delete listings"
        icon={<Text>P</Text>}
      />
    </Provider>,
  );
}

describe('AdminManagementRow', () => {
  it('uses a white high-contrast border without a dark shadow', () => {
    renderRow();

    const rowSurface = screen.getByTestId('admin-management-row-surface');
    const resolvedStyle = StyleSheet.flatten(rowSurface.props.style);

    expect(resolvedStyle?.borderColor).toBe('#FFFFFF');
    expect(resolvedStyle?.borderWidth).toBe(2);
    expect(resolvedStyle?.shadowOpacity).toBe(0);
    expect(resolvedStyle?.elevation).toBe(0);
  });
});
