import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import { InlineErrorBanner } from '@/components/ui/inline-error-banner';

jest.mock('react-native', () => {
  const ReactActual = jest.requireActual<typeof import('react')>('react');
  const actual = jest.requireActual<typeof import('react-native')>('react-native');

  const Pressable = ({
    children,
    style,
    ...props
  }: {
    children?: React.ReactNode;
    style?: ((state: { pressed: boolean }) => unknown) | unknown;
  }) =>
    ReactActual.createElement(
      actual.View,
      {
        ...props,
        pressableStyle: style,
        style: typeof style === 'function' ? style({ pressed: false }) : style,
      },
      children,
    );

  return new Proxy(actual, {
    get(target, property, receiver) {
      if (property === 'Pressable') {
        return Pressable;
      }

      return Reflect.get(target, property, receiver);
    },
  });
});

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
        details={['Server: Timeout']}
        isTablet
        message="Network request failed"
        onAction={onAction}
        onDismiss={onDismiss}
      />,
    );

    fireEvent.press(screen.getByTestId('inline-error-retry'));
    fireEvent.press(screen.getByLabelText('Dismiss error'));
    fireEvent(screen.getByTestId('inline-error-retry'), 'pressIn');
    fireEvent(screen.getByTestId('inline-error-retry'), 'pressOut');

    expect(screen.getByText('Server: Timeout')).toBeTruthy();
    expect(
      screen.getByTestId('inline-error-retry').props.pressableStyle({ pressed: true }),
    ).toEqual({
      opacity: 0.72,
    });
    expect(
      screen.getByTestId('inline-error-retry').props.pressableStyle({ pressed: false }),
    ).toEqual({
      opacity: 1,
    });
    expect(onAction).toHaveBeenCalledTimes(1);
    expect(onDismiss).toHaveBeenCalledTimes(1);
  });

  it('renders compact dismiss affordance', () => {
    const onDismiss = jest.fn();

    renderBanner(<InlineErrorBanner message="Dismiss me" onDismiss={onDismiss} />);

    fireEvent.press(screen.getByLabelText('Dismiss error'));
    expect(onDismiss).toHaveBeenCalledTimes(1);
  });
});
