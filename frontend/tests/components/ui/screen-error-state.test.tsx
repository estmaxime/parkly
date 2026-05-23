import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import { ScreenErrorState } from '@/components/ui/screen-error-state';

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

function renderErrorState(ui: React.ReactElement) {
  const store = configureStore({ reducer: (state = {}) => state });
  return render(<Provider store={store}>{ui}</Provider>);
}

describe('ScreenErrorState', () => {
  it('renders default title and primary action', () => {
    const onAction = jest.fn();

    renderErrorState(
      <ScreenErrorState
        actionLabel="Retry"
        actionTestID="screen-error-retry"
        message="The request failed"
        onAction={onAction}
        testID="screen-error"
      />,
    );

    expect(screen.getByTestId('screen-error')).toBeTruthy();
    expect(screen.getByText('Something went wrong')).toBeTruthy();

    fireEvent.press(screen.getByTestId('screen-error-retry'));
    expect(onAction).toHaveBeenCalledTimes(1);
  });

  it('renders secondary action with tablet pressed styles', () => {
    const onSecondaryAction = jest.fn();

    renderErrorState(
      <ScreenErrorState
        backgroundColor="#123456"
        isTablet
        message="Still unavailable"
        onSecondaryAction={onSecondaryAction}
        secondaryActionLabel="Go back"
        secondaryActionTestID="screen-error-secondary"
        title="Offline"
      />,
    );

    const secondary = screen.getByTestId('screen-error-secondary');
    fireEvent(secondary, 'pressIn');
    fireEvent(secondary, 'pressOut');
    expect(secondary.props.pressableStyle({ pressed: true })).toEqual(
      expect.objectContaining({
        opacity: 0.72,
        paddingHorizontal: 18,
        paddingVertical: 9,
      }),
    );
    expect(secondary.props.pressableStyle({ pressed: false })).toEqual(
      expect.objectContaining({ opacity: 1 }),
    );
    fireEvent.press(secondary);
    expect(onSecondaryAction).toHaveBeenCalledTimes(1);
  });

  it('renders compact secondary action styles', () => {
    const onSecondaryAction = jest.fn();

    renderErrorState(
      <ScreenErrorState
        message="Still unavailable"
        onSecondaryAction={onSecondaryAction}
        secondaryActionLabel="Cancel"
        secondaryActionTestID="screen-error-secondary"
      />,
    );

    const secondary = screen.getByTestId('screen-error-secondary');
    expect(secondary.props.pressableStyle({ pressed: true })).toEqual(
      expect.objectContaining({
        opacity: 0.72,
        paddingHorizontal: 16,
        paddingVertical: 8,
      }),
    );
    expect(screen.getByText('Cancel').props.style).toEqual(
      expect.objectContaining({
        fontSize: 12,
      }),
    );
    fireEvent.press(secondary);
    expect(onSecondaryAction).toHaveBeenCalledTimes(1);
  });
});
