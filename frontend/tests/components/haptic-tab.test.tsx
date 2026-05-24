import { fireEvent, render, screen } from '@testing-library/react-native';
import React from 'react';

const mockImpactAsync = jest.fn();

jest.mock('expo-haptics', () => ({
  __esModule: true,
  ImpactFeedbackStyle: {
    Light: 'light',
  },
  impactAsync: mockImpactAsync,
}));

jest.mock('@react-navigation/elements', () => {
  const React = jest.requireActual('react') as typeof import('react');
  const { Pressable } = jest.requireActual('react-native') as typeof import('react-native');

  return {
    PlatformPressable: (props: React.ComponentProps<typeof Pressable>) => <Pressable {...props} />,
  };
});

const { HapticTab } =
  jest.requireActual<typeof import('@/components/haptic-tab')>('@/components/haptic-tab');

describe('HapticTab', () => {
  const previousExpoOs = process.env.EXPO_OS;

  afterEach(() => {
    process.env.EXPO_OS = previousExpoOs;
    jest.clearAllMocks();
  });

  it('fires light haptics on iOS before forwarding press-in events', () => {
    const onPressIn = jest.fn();
    process.env.EXPO_OS = 'ios';

    render(
      <HapticTab
        {...({ testID: 'haptic-tab', onPressIn } as unknown as React.ComponentProps<
          typeof HapticTab
        >)}
      />,
    );

    fireEvent(screen.getByTestId('haptic-tab'), 'pressIn', { nativeEvent: {} });

    expect(mockImpactAsync).toHaveBeenCalledWith('light');
    expect(onPressIn).toHaveBeenCalledTimes(1);
  });

  it('forwards press-in events without haptics on other platforms', () => {
    process.env.EXPO_OS = 'android';

    render(
      <HapticTab
        {...({ testID: 'haptic-tab' } as unknown as React.ComponentProps<typeof HapticTab>)}
      />,
    );

    fireEvent(screen.getByTestId('haptic-tab'), 'pressIn', { nativeEvent: {} });

    expect(mockImpactAsync).not.toHaveBeenCalled();
  });
});
