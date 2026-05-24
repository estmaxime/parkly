import { fireEvent, render, screen } from '@testing-library/react-native';
import React from 'react';

import { OwnerParkingSpotCard } from '@/components/parking/owner-parking-spot-card';
import { getParklyTheme } from '@/constants/theme';
import type { OwnerParkingSpot } from '@/services/parking';

const mockUseParklyTheme = jest.fn();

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

jest.mock('@/hooks/use-parkly-theme', () => ({
  useParklyTheme: () => mockUseParklyTheme(),
}));

jest.mock('@/components/parking/parking-cover-photo-image', () => ({
  ParkingCoverPhotoImage: ({ photoId }: { photoId?: string | null }) => {
    const ReactActual = jest.requireActual<typeof import('react')>('react');
    const { View: MockView } = jest.requireActual<typeof import('react-native')>('react-native');

    return ReactActual.createElement(MockView, {
      testID: `owner-cover-${photoId ?? 'fallback'}`,
    });
  },
}));

const spot = (overrides: Partial<OwnerParkingSpot> = {}): OwnerParkingSpot => ({
  id: 'owner-spot-1',
  title: 'Owner Garage',
  addressShort: '123 Main St',
  latitude: 48.1486,
  longitude: 17.1077,
  priceFrom: 9,
  pricingMode: 'per_hour',
  ratingAvg: 4.6,
  ratingCount: 8,
  distanceMeters: 0,
  coverPhotoId: null,
  ...overrides,
});

describe('OwnerParkingSpotCard', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockUseParklyTheme.mockReturnValue({ theme: getParklyTheme('dark') });
  });

  it('renders fallback, rating, and optional manage handler branches', () => {
    const onManagePress = jest.fn();
    const { rerender } = render(
      <OwnerParkingSpotCard
        onManagePress={onManagePress}
        spot={spot()}
        testID="owner-card"
        width={360}
      />,
    );

    expect(screen.getByText('4.6')).toBeTruthy();
    expect(screen.getByText('(8)')).toBeTruthy();
    expect(
      screen.getByTestId('owner-card-manage-button').props.pressableStyle({ pressed: true }),
    ).toEqual({ opacity: 0.72 });
    fireEvent.press(screen.getByTestId('owner-card-manage-button'));
    expect(onManagePress).toHaveBeenCalledWith(expect.objectContaining({ id: 'owner-spot-1' }));

    rerender(<OwnerParkingSpotCard spot={spot({ ratingCount: 0 })} testID="owner-card" />);
    fireEvent.press(screen.getByTestId('owner-card-manage-button'));
    expect(screen.getByText('New')).toBeTruthy();

    rerender(<OwnerParkingSpotCard spot={spot()} />);
    fireEvent.press(screen.getByLabelText('Manage Owner Garage'));
    expect(screen.queryByTestId('owner-card-manage-button')).toBeNull();
  });

  it('renders local, resolved, and cover photo variants in tablet and light modes', () => {
    const { rerender } = render(
      <OwnerParkingSpotCard isTablet spot={spot({ localImage: 1 })} testID="owner-card" />,
    );

    expect(screen.getByText('Owner Garage')).toBeTruthy();

    rerender(
      <OwnerParkingSpotCard
        isTablet
        resolvedPhotoUrl="https://cdn.test/resolved.jpg"
        spot={spot()}
        testID="owner-card"
      />,
    );
    expect(screen.getByTestId('owner-cover-https://cdn.test/resolved.jpg')).toBeTruthy();

    mockUseParklyTheme.mockReturnValue({ theme: getParklyTheme('light') });
    rerender(
      <OwnerParkingSpotCard spot={spot({ coverPhotoId: 'cover-photo' })} testID="owner-card" />,
    );
    expect(screen.getByTestId('owner-cover-cover-photo')).toBeTruthy();

    rerender(<OwnerParkingSpotCard isTablet spot={spot()} testID="owner-card" />);
    expect(screen.getByText('Owner Garage')).toBeTruthy();
  });
});
