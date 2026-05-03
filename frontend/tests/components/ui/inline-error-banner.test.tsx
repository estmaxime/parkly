import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import { InlineErrorBanner } from '@/components/ui/inline-error-banner';

function renderBanner(ui: React.ReactElement) {
  const store = configureStore({ reducer: (state = {}) => state });
  return render(<Provider store={store}>{ui}</Provider>);
}

describe('InlineErrorBanner', () => {
  it('renders alert content and validation details', () => {
    renderBanner(
      <InlineErrorBanner
        testID="inline-error"
        title="Login failed"
        message="Validation failed"
        details={['email: Enter a valid email address']}
      />,
    );

    const banner = screen.getByTestId('inline-error');
    expect(banner.props.accessibilityRole).toBe('alert');
    expect(screen.getByText('Login failed')).toBeTruthy();
    expect(screen.getByText('Validation failed')).toBeTruthy();
    expect(screen.getByText('email: Enter a valid email address')).toBeTruthy();
  });

  it('runs action and dismiss handlers', () => {
    const onAction = jest.fn();
    const onDismiss = jest.fn();

    renderBanner(
      <InlineErrorBanner
        testID="inline-error"
        actionLabel="Retry"
        actionTestID="inline-error-retry"
        message="Network request failed"
        onAction={onAction}
        onDismiss={onDismiss}
      />,
    );

    fireEvent.press(screen.getByTestId('inline-error-retry'));
    fireEvent.press(screen.getByLabelText('Dismiss error'));

    expect(onAction).toHaveBeenCalledTimes(1);
    expect(onDismiss).toHaveBeenCalledTimes(1);
  });
});
