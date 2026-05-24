import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen } from '@testing-library/react-native';
import React from 'react';
import { StyleSheet } from 'react-native';
import { Provider } from 'react-redux';

import {
  DeleteListingModal,
  ManageBottomBar,
  ManagePrimaryButton,
  ManageSpotHeader,
  ManageSwitch,
} from '@/components/parking/manage-spot-controls';
import { themeReducer } from '@/store/slices/theme-slice';

const mockUseDevice = jest.fn();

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

jest.mock('@/hooks/use-device', () => ({
  useDevice: () => mockUseDevice(),
}));

function renderWithTheme(ui: React.ReactElement) {
  const store = configureStore({
    reducer: { theme: themeReducer },
    preloadedState: {
      theme: {
        appearancePreference: 'highContrastDark' as const,
        hasCustomAppearancePreference: true,
      },
    },
  });

  return render(<Provider store={store}>{ui}</Provider>);
}

describe('manage spot controls', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockUseDevice.mockReturnValue({
      isLandscape: false,
      isLargeTablet: false,
      isTablet: false,
      longestSide: 844,
      screenHeight: 844,
      screenWidth: 390,
      shortestSide: 390,
    });
  });

  it('renders header, bottom bar, and primary button states', () => {
    const onBack = jest.fn();
    const onSave = jest.fn();
    const { rerender } = renderWithTheme(
      <>
        <ManageSpotHeader title="Edit Pricing" onBack={onBack} />
        <ManageBottomBar>
          <ManagePrimaryButton icon="check" label="Save" onPress={onSave} testID="save-button" />
        </ManageBottomBar>
      </>,
    );

    expect(screen.getByText('Edit Pricing')).toBeTruthy();
    expect(screen.getByLabelText('Go back').props.pressableStyle({ pressed: true })).toEqual({
      opacity: 0.72,
    });
    expect(screen.getByTestId('save-button').props.pressableStyle({ pressed: true })).toEqual({
      opacity: 0.72,
    });
    fireEvent.press(screen.getByLabelText('Go back'));
    fireEvent.press(screen.getByTestId('save-button'));
    expect(onBack).toHaveBeenCalledTimes(1);
    expect(onSave).toHaveBeenCalledTimes(1);

    rerender(
      <Provider store={configureStore({ reducer: { theme: themeReducer } })}>
        <ManagePrimaryButton isLoading label="Saving" onPress={onSave} testID="saving-button" />
      </Provider>,
    );
    expect(screen.getByTestId('saving-button').props.pressableStyle({ pressed: false })).toEqual({
      opacity: 0.72,
    });

    rerender(
      <Provider store={configureStore({ reducer: { theme: themeReducer } })}>
        <ManagePrimaryButton label="Publish" onPress={onSave} testID="publish-button" />
      </Provider>,
    );
    expect(screen.getByText('Publish')).toBeTruthy();
  });

  it('toggles manage switches with and without subtitles', () => {
    const onValueChange = jest.fn();
    const { rerender } = renderWithTheme(
      <ManageSwitch
        label="Requires entry code"
        onValueChange={onValueChange}
        subtitle="Drivers will see it after booking."
        value={false}
      />,
    );

    fireEvent.press(screen.getByLabelText('Requires entry code'));
    expect(
      screen.getByLabelText('Requires entry code').props.pressableStyle({ pressed: true }),
    ).toEqual({
      opacity: 0.72,
    });
    expect(onValueChange).toHaveBeenCalledWith(true);
    expect(screen.getByText('Drivers will see it after booking.')).toBeTruthy();

    rerender(
      <Provider store={configureStore({ reducer: { theme: themeReducer } })}>
        <ManageSwitch label="No overnight parking" onValueChange={onValueChange} value />
      </Provider>,
    );
    fireEvent.press(screen.getByLabelText('No overnight parking'));
    expect(onValueChange).toHaveBeenCalledWith(false);
  });

  it('uses a visible high-contrast border for the cancel button', () => {
    renderWithTheme(
      <DeleteListingModal isDeleting={false} onCancel={jest.fn()} onConfirm={jest.fn()} visible />,
    );

    const cancelButtonSurface = screen.getByTestId('delete-listing-cancel-button-surface');
    const resolvedStyle = StyleSheet.flatten(cancelButtonSurface.props.style);

    expect(resolvedStyle?.borderColor).toBe('#FFFFFF');
    expect(resolvedStyle?.borderWidth).toBe(1);
  });

  it('runs delete modal actions and loading branches', () => {
    const onCancel = jest.fn();
    const onConfirm = jest.fn();
    const { rerender } = renderWithTheme(
      <DeleteListingModal isDeleting={false} onCancel={onCancel} onConfirm={onConfirm} visible />,
    );

    expect(
      screen.getByTestId('delete-listing-confirm-button').props.pressableStyle({ pressed: true }),
    ).toEqual({ opacity: 0.72 });
    fireEvent.press(screen.getByTestId('delete-listing-confirm-button'));
    fireEvent.press(screen.getByTestId('delete-listing-cancel-button'));
    expect(onConfirm).toHaveBeenCalledTimes(1);
    expect(onCancel).toHaveBeenCalledTimes(1);

    mockUseDevice.mockReturnValue({
      isLandscape: true,
      isLargeTablet: true,
      isTablet: true,
      longestSide: 1194,
      screenHeight: 834,
      screenWidth: 1194,
      shortestSide: 834,
    });
    rerender(
      <Provider store={configureStore({ reducer: { theme: themeReducer } })}>
        <DeleteListingModal isDeleting onCancel={onCancel} onConfirm={onConfirm} visible />
      </Provider>,
    );
    expect(
      screen.getByTestId('delete-listing-confirm-button').props.pressableStyle({ pressed: false }),
    ).toEqual({ opacity: 0.72 });
    expect(
      screen.getByTestId('delete-listing-cancel-button').props.pressableStyle({ pressed: false }),
    ).toEqual({ opacity: 0.72 });
  });
});
