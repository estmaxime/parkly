import { configureStore } from '@reduxjs/toolkit';
import { render, screen } from '@testing-library/react-native';
import React from 'react';
import { StyleSheet } from 'react-native';
import { Provider } from 'react-redux';

import { DeleteUserModal } from '@/components/admin/admin-delete-user-modal';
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
      <DeleteUserModal
        deleteMode="userOnly"
        errorMessage={null}
        isDeleting={false}
        onCancel={jest.fn()}
        onConfirm={jest.fn()}
        onModeChange={jest.fn()}
        user={{
          avatarUrl: null,
          email: 'alice@example.com',
          firstname: 'Alice',
          id: 'user-alice',
          lastname: 'Johnson',
          role: 'normal_user',
        }}
      />
    </Provider>,
  );
}

describe('DeleteUserModal', () => {
  it('uses a visible high-contrast border for the cancel button', () => {
    renderModal();

    const cancelButtonSurface = screen.getByTestId('admin-delete-user-cancel-surface');
    const resolvedStyle = StyleSheet.flatten(cancelButtonSurface.props.style);

    expect(resolvedStyle?.borderColor).toBe('#FFFFFF');
    expect(resolvedStyle?.borderWidth).toBe(1);
  });
});
