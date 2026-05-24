import { fireEvent, render, screen } from '@testing-library/react-native';
import React from 'react';
import { ActivityIndicator } from 'react-native';

import { ExploreActionButtons } from '@/components/explore/explore-action-buttons';
import { ExploreLoadingIndicator } from '@/components/explore/explore-loading-indicator';
import { ExploreParkingListCard } from '@/components/explore/explore-parking-list-card';
import { ExploreSelectedParkingCard } from '@/components/explore/explore-selected-parking-card';
import { ExploreTopControls } from '@/components/explore/explore-top-controls';
import { PriceMarkerBubble } from '@/components/explore/price-marker-bubble';
import { getParklyTheme } from '@/constants/theme';
import { useParkingSpotDetail } from '@/hooks/use-parking-spot-detail';
import type { ExploreParkingItem, ParkingSpotDetail } from '@/services/parking';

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

jest.mock('@/components/parking/parking-cover-photo-image', () => ({
  ParkingCoverPhotoImage: ({ photoId, ...props }: { photoId?: string | null }) => {
    const ReactActual = jest.requireActual<typeof import('react')>('react');
    const { View: MockView } = jest.requireActual<typeof import('react-native')>('react-native');

    return ReactActual.createElement(MockView, {
      ...props,
      testID: `mock-cover-photo-${photoId ?? 'fallback'}`,
    });
  },
}));

jest.mock('@/hooks/use-parking-spot-detail', () => ({
  useParkingSpotDetail: jest.fn(),
}));

jest.mock('@/hooks/use-parkly-theme', () => ({
  useParklyTheme: () => mockUseParklyTheme(),
}));

const mockUseParkingSpotDetail = useParkingSpotDetail as jest.MockedFunction<
  typeof useParkingSpotDetail
>;

const spot = (overrides: Partial<ExploreParkingItem> = {}): ExploreParkingItem => ({
  id: 'spot-1',
  title: 'Central Garage',
  addressShort: '123 Main St',
  latitude: 48.1486,
  longitude: 17.1077,
  priceFrom: 7.5,
  pricingMode: 'per_hour',
  ratingAvg: 4.8,
  ratingCount: 12,
  distanceMeters: 350,
  coverPhotoId: null,
  ...overrides,
});

const detail = (overrides: Partial<ParkingSpotDetail> = {}): ParkingSpotDetail => ({
  id: 'spot-1',
  title: 'Central Garage',
  addressShort: '123 Main St',
  addressFull: '123 Main St, Bratislava',
  description: 'Secure parking.',
  latitude: 48.1486,
  longitude: 17.1077,
  priceFrom: 7.5,
  pricingMode: 'per_hour',
  ratingAvg: 4.8,
  ratingCount: 12,
  distanceMeters: 350,
  photoUrls: [],
  owner: {
    id: 'owner-1',
    name: 'Owner',
    avatarUrl: null,
    photoId: null,
    isOnline: false,
    statusLabel: 'Parking host',
  },
  features: [],
  availabilityLabel: 'Available now',
  ...overrides,
});

function expectPressableOpacity(testID: string, pressedOpacity: number) {
  const pressableStyle = screen.getByTestId(testID).props.pressableStyle;

  expect(pressableStyle({ pressed: true })).toEqual(
    expect.objectContaining({ opacity: pressedOpacity }),
  );
  expect(pressableStyle({ pressed: false })).toEqual(expect.objectContaining({ opacity: 1 }));
}

describe('explore component coverage', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockUseParklyTheme.mockReturnValue({
      theme: getParklyTheme('dark'),
    });
    mockUseParkingSpotDetail.mockReturnValue({
      detail: null,
      errorMessage: null,
      isLoading: false,
      retry: jest.fn(),
    });
  });

  it('renders action buttons defaults and tablet load-more branches', () => {
    const onListPress = jest.fn();
    const onLoadMorePress = jest.fn();
    const onRecenterPress = jest.fn();
    const { rerender } = render(
      <ExploreActionButtons onListPress={onListPress} onRecenterPress={onRecenterPress} />,
    );

    expectPressableOpacity('explore-recenter-button', 0.78);
    expectPressableOpacity('explore-list-mode-button', 0.78);
    expect(screen.queryByTestId('explore-map-load-more-button')).toBeNull();

    fireEvent.press(screen.getByTestId('explore-recenter-button'));
    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    expect(onRecenterPress).toHaveBeenCalledTimes(1);
    expect(onListPress).toHaveBeenCalledTimes(1);

    rerender(
      <ExploreActionButtons
        hasMoreSpots
        isTablet
        onListPress={onListPress}
        onLoadMorePress={onLoadMorePress}
        onRecenterPress={onRecenterPress}
      />,
    );
    expectPressableOpacity('explore-map-load-more-button', 0.72);
    fireEvent.press(screen.getByTestId('explore-map-load-more-button'));
    expect(onLoadMorePress).toHaveBeenCalledTimes(1);

    rerender(
      <ExploreActionButtons
        hasMoreSpots
        isLoadingMoreSpots
        onListPress={onListPress}
        onLoadMorePress={onLoadMorePress}
        onRecenterPress={onRecenterPress}
      />,
    );
    expect(
      screen.getByTestId('explore-map-load-more-button').props.pressableStyle({ pressed: false }),
    ).toEqual({ opacity: 0.72 });
    expect(screen.UNSAFE_getByType(ActivityIndicator)).toBeTruthy();
    expect(screen.getByText('Loading...')).toBeTruthy();

    rerender(
      <ExploreActionButtons
        hasMoreSpots
        onListPress={onListPress}
        onLoadMorePress={onLoadMorePress}
        onRecenterPress={onRecenterPress}
      />,
    );
    expect(screen.getByText('Load more')).toBeTruthy();
  });

  it('renders loading indicator defaults and custom offsets', () => {
    const { rerender } = render(<ExploreLoadingIndicator />);

    expect(screen.getByText('Loading parking data...')).toBeTruthy();

    rerender(<ExploreLoadingIndicator label="Searching nearby spots..." topOffset={72} />);
    expect(screen.getByText('Searching nearby spots...')).toBeTruthy();
  });

  it('renders list cards with disabled and pressable states', () => {
    const onPress = jest.fn();
    const { rerender } = render(
      <ExploreParkingListCard distanceMiles={1.234} spot={spot()} testID="list-card" />,
    );

    expect(screen.getByTestId('list-card').props.disabled).toBe(true);
    expect(screen.getByText('1.2 mi')).toBeTruthy();
    expect(screen.getByTestId('list-card').props.pressableStyle({ pressed: true })).toEqual(
      expect.objectContaining({
        opacity: 0.84,
        padding: 12,
        width: undefined,
      }),
    );

    rerender(
      <ExploreParkingListCard
        distanceMiles={2}
        isTablet
        onPress={onPress}
        spot={spot({ coverPhotoId: 'photo-1' })}
        testID="list-card"
        width={420}
      />,
    );
    fireEvent.press(screen.getByTestId('list-card'));
    expect(onPress).toHaveBeenCalledTimes(1);
    expect(screen.getByTestId('list-card').props.pressableStyle({ pressed: false })).toEqual(
      expect.objectContaining({
        padding: 16,
        width: 420,
      }),
    );
    expect(screen.getByTestId('mock-cover-photo-photo-1')).toBeTruthy();
  });

  it('resolves selected parking cover photos from spot and detail fallbacks', () => {
    const onPress = jest.fn();
    const { rerender } = render(
      <ExploreSelectedParkingCard
        containerStyle={{ bottom: 24 }}
        onPress={onPress}
        spot={spot({ coverPhotoId: 'spot-cover' })}
        testID="selected-card"
        width={320}
      />,
    );

    expect(mockUseParkingSpotDetail).toHaveBeenCalledWith(null);
    expect(screen.getByTestId('mock-cover-photo-spot-cover')).toBeTruthy();
    expect(screen.getByTestId('selected-card').props.pressableStyle({ pressed: true })).toEqual({
      opacity: 0.88,
      width: '100%',
    });
    fireEvent.press(screen.getByTestId('selected-card'));
    expect(onPress).toHaveBeenCalledTimes(1);

    mockUseParkingSpotDetail.mockReturnValue({
      detail: detail({ photoUrls: ['detail-photo'], coverPhotoId: 'cover-photo' }),
      errorMessage: null,
      isLoading: false,
      retry: jest.fn(),
    });
    rerender(
      <ExploreSelectedParkingCard
        isTablet
        spot={spot({ coverPhotoId: null })}
        testID="selected-card"
        width={420}
      />,
    );
    expect(screen.getByTestId('selected-card').props.disabled).toBe(true);
    expect(screen.getByTestId('mock-cover-photo-detail-photo')).toBeTruthy();

    mockUseParkingSpotDetail.mockReturnValue({
      detail: detail({ photoUrls: [], coverPhotoId: 'detail-cover' }),
      errorMessage: null,
      isLoading: false,
      retry: jest.fn(),
    });
    rerender(
      <ExploreSelectedParkingCard
        spot={spot({ coverPhotoId: null })}
        testID="selected-card"
        width={300}
      />,
    );
    expect(screen.getByTestId('mock-cover-photo-detail-cover')).toBeTruthy();

    mockUseParkingSpotDetail.mockReturnValue({
      detail: null,
      errorMessage: null,
      isLoading: false,
      retry: jest.fn(),
    });
    rerender(
      <ExploreSelectedParkingCard
        spot={spot({ coverPhotoId: null })}
        testID="selected-card"
        width={300}
      />,
    );
    expect(screen.getByTestId('mock-cover-photo-fallback')).toBeTruthy();

    mockUseParkingSpotDetail.mockReturnValue({
      detail: detail({ coverPhotoId: null, photoUrls: [] }),
      errorMessage: null,
      isLoading: false,
      retry: jest.fn(),
    });
    rerender(
      <ExploreSelectedParkingCard
        spot={spot({ coverPhotoId: null })}
        testID="selected-card"
        width={300}
      />,
    );
    expect(screen.getByTestId('mock-cover-photo-fallback')).toBeTruthy();
  });

  it('handles search and vehicle type menu branches', () => {
    const onSearchFocus = jest.fn();
    const onSearchQueryChange = jest.fn();
    const onSearchSubmit = jest.fn();
    const onToggleVehicleTypeMenu = jest.fn();
    const onToggleVehicleType = jest.fn();

    const { rerender } = render(
      <ExploreTopControls
        isVehicleTypeMenuOpen={false}
        onSearchFocus={onSearchFocus}
        onSearchQueryChange={onSearchQueryChange}
        onSearchSubmit={onSearchSubmit}
        onToggleVehicleType={onToggleVehicleType}
        onToggleVehicleTypeMenu={onToggleVehicleTypeMenu}
        searchQuery=""
        selectedVehicleType={null}
      />,
    );

    fireEvent(screen.getByTestId('explore-header-search-input'), 'focus');
    fireEvent.changeText(screen.getByTestId('explore-header-search-input'), 'garage');
    fireEvent(screen.getByTestId('explore-header-search-input'), 'submitEditing', {
      nativeEvent: { text: 'garage' },
    });
    expectPressableOpacity('explore-vehicle-type-button', 0.78);
    fireEvent.press(screen.getByTestId('explore-vehicle-type-button'));

    expect(onSearchFocus).toHaveBeenCalledTimes(1);
    expect(onSearchQueryChange).toHaveBeenCalledWith('garage');
    expect(onSearchSubmit).toHaveBeenCalledWith('garage');
    expect(onToggleVehicleTypeMenu).toHaveBeenCalledTimes(1);
    expect(screen.queryByTestId('explore-vehicle-type-menu')).toBeNull();

    rerender(
      <ExploreTopControls
        isTablet
        isVehicleTypeMenuOpen
        onSearchFocus={onSearchFocus}
        onSearchQueryChange={onSearchQueryChange}
        onSearchSubmit={onSearchSubmit}
        onToggleVehicleType={onToggleVehicleType}
        onToggleVehicleTypeMenu={onToggleVehicleTypeMenu}
        searchQuery="garage"
        selectedVehicleType="SUV"
      />,
    );

    expect(screen.getByTestId('explore-vehicle-type-menu')).toBeTruthy();
    expect(screen.getAllByText('SUV').length).toBeGreaterThan(0);
    fireEvent.press(screen.getByTestId('explore-vehicle-type-option-compact'));
    fireEvent.press(screen.getByTestId('explore-vehicle-type-option-van'));
    expect(onToggleVehicleType).toHaveBeenCalledWith('Compact');
    expect(onToggleVehicleType).toHaveBeenCalledWith('Van');

    rerender(
      <ExploreTopControls
        isVehicleTypeMenuOpen
        onSearchFocus={onSearchFocus}
        onSearchQueryChange={onSearchQueryChange}
        onSearchSubmit={onSearchSubmit}
        onToggleVehicleType={onToggleVehicleType}
        onToggleVehicleTypeMenu={onToggleVehicleTypeMenu}
        searchQuery="garage"
        selectedVehicleType={null}
      />,
    );

    const compactOption = screen.getByTestId('explore-vehicle-type-option-compact');
    const vanOption = screen.getByTestId('explore-vehicle-type-option-van');
    expect(compactOption.props.style).toEqual(
      expect.objectContaining({
        backgroundColor: 'transparent',
        borderBottomWidth: 1,
        minHeight: 44,
      }),
    );
    expect(vanOption.props.style).toEqual(
      expect.objectContaining({
        borderBottomWidth: 0,
        minHeight: 44,
      }),
    );
  });

  it('renders active and inactive price markers', () => {
    const { rerender } = render(<PriceMarkerBubble price={8} />);

    expect(screen.getByText('$8.00')).toBeTruthy();

    rerender(<PriceMarkerBubble active price={12.5} />);
    expect(screen.getByText('$12.50')).toBeTruthy();
  });
});
