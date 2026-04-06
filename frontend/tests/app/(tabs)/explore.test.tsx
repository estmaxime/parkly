import { fireEvent, render, screen, within } from '@testing-library/react-native';
import React from 'react';

import ExploreScreenRoute from '@/app/(tabs)/explore';
import { useExploreMapState } from '@/hooks/use-explore-map-state';
import type { ExploreParkingItem } from '@/services/parking';

jest.mock('@react-navigation/native', () => {
  const actual = jest.requireActual('@react-navigation/native');
  return {
    ...actual,
    useTheme: () => ({ dark: true }),
  };
});

jest.mock('react-native-maps', () => {
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const React = require('react');
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const { View } = require('react-native');

  const MockMapView = React.forwardRef((props: Record<string, unknown>, ref: unknown) => (
    <View ref={ref} {...props} />
  ));
  MockMapView.displayName = 'MockMapView';

  return { __esModule: true, default: MockMapView };
});

jest.mock('@/hooks/use-explore-map-state', () => ({
  useExploreMapState: jest.fn(),
}));

type ExploreMapState = ReturnType<typeof useExploreMapState>;

const mockUseExploreMapState = useExploreMapState as jest.MockedFunction<typeof useExploreMapState>;

const BASE_ITEMS: ExploreParkingItem[] = [
  {
    id: '1',
    title: 'Central Plaza Garage',
    addressShort: '123 Main St, Downtown',
    latitude: 37.7761,
    longitude: -122.4189,
    priceFrom: 4.5,
    pricingMode: 'per_hour',
    ratingAvg: 4.8,
    ratingCount: 20,
    distanceMeters: 278,
    coverPhotoId: null,
  },
  {
    id: '2',
    title: 'City Center Parking',
    addressShort: '80 Market St, Downtown',
    latitude: 37.7773,
    longitude: -122.4159,
    priceFrom: 10,
    pricingMode: 'per_hour',
    ratingAvg: 4.5,
    ratingCount: 14,
    distanceMeters: 454,
    coverPhotoId: null,
  },
  {
    id: '3',
    title: 'Mission Garage',
    addressShort: '450 Mission St',
    latitude: 37.7732,
    longitude: -122.4177,
    priceFrom: 7,
    pricingMode: 'per_hour',
    ratingAvg: 4.6,
    ratingCount: 17,
    distanceMeters: 112,
    coverPhotoId: null,
  },
];

function makeExploreMapState(overrides?: Partial<ExploreMapState>): ExploreMapState {
  return {
    mapRef: { current: null },
    parkingSpots: BASE_ITEMS,
    selectedParking: null,
    selectedParkingId: null,
    setSelectedParkingId: jest.fn(),
    isLoadingSpots: false,
    markerPoints: {},
    userPoint: null,
    scheduleProjectedPointsUpdate: jest.fn(),
    handleRegionChangeComplete: jest.fn(),
    recenterMap: jest.fn(),
    ...overrides,
  };
}

describe('ExploreScreenRoute', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockUseExploreMapState.mockReturnValue(makeExploreMapState());
  });

  it('starts in map mode by default', () => {
    render(<ExploreScreenRoute />);

    expect(screen.getByTestId('explore-map-mode')).toBeTruthy();
    expect(screen.queryByTestId('explore-list-mode')).toBeNull();
  });

  it('switches from map mode to list mode when List is pressed', () => {
    render(<ExploreScreenRoute />);

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));

    expect(screen.getByTestId('explore-list-mode')).toBeTruthy();
    expect(screen.queryByTestId('explore-map-mode')).toBeNull();
  });

  it('switches back to map mode when Map is pressed in list mode', () => {
    render(<ExploreScreenRoute />);

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    fireEvent.press(screen.getByTestId('explore-map-mode-button'));

    expect(screen.getByTestId('explore-map-mode')).toBeTruthy();
    expect(screen.queryByTestId('explore-list-mode')).toBeNull();
  });

  it('renders list cards from fetched parking data', () => {
    render(<ExploreScreenRoute />);

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));

    expect(screen.getByTestId('explore-list-card-1')).toBeTruthy();
    expect(screen.getByTestId('explore-list-card-2')).toBeTruthy();
    expect(screen.getByTestId('explore-list-card-3')).toBeTruthy();
  });

  it('filters list cards by search query (title and addressShort)', () => {
    render(<ExploreScreenRoute />);

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    fireEvent.changeText(screen.getByTestId('explore-search-input'), 'mission');

    expect(screen.getByTestId('explore-list-card-3')).toBeTruthy();
    expect(screen.queryByTestId('explore-list-card-1')).toBeNull();
    expect(screen.queryByTestId('explore-list-card-2')).toBeNull();
  });

  it('sorts list cards by price directly when pressing the price chip', () => {
    render(<ExploreScreenRoute />);

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    expect(screen.queryByTestId('explore-price-filter-menu')).toBeNull();

    // First press → lowToHigh (4.5, 7, 10)
    fireEvent.press(screen.getByTestId('explore-price-filter-button'));
    const lowToHighCards = screen.getAllByTestId(/explore-list-card-/);
    expect(lowToHighCards.map((card) => card.props.testID)).toEqual([
      'explore-list-card-1',
      'explore-list-card-3',
      'explore-list-card-2',
    ]);

    // Second press → highToLow (10, 7, 4.5)
    fireEvent.press(screen.getByTestId('explore-price-filter-button'));
    const highToLowCards = screen.getAllByTestId(/explore-list-card-/);
    expect(highToLowCards.map((card) => card.props.testID)).toEqual([
      'explore-list-card-2',
      'explore-list-card-3',
      'explore-list-card-1',
    ]);
  });

  it('keeps vehicle type selection state when switching between modes', () => {
    render(<ExploreScreenRoute />);

    // Select SUV in map mode via ExploreTopControls
    const mapVehicleTypeButton = screen.getByTestId('explore-vehicle-type-button');
    fireEvent.press(mapVehicleTypeButton);
    fireEvent.press(screen.getByTestId('explore-vehicle-type-option-suv'));
    expect(within(mapVehicleTypeButton).getByText('SUV')).toBeTruthy();

    // Switch to list mode — vehicle type chip should reflect the same selection
    fireEvent.press(screen.getByTestId('explore-list-mode-button'));

    const listVehicleTypeButton = screen.getByTestId('explore-vehicle-type-button');
    expect(within(listVehicleTypeButton).getByText('SUV')).toBeTruthy();
  });

  it('shows loading indicator while parking data is being fetched', () => {
    mockUseExploreMapState.mockReturnValueOnce(makeExploreMapState({ isLoadingSpots: true }));

    render(<ExploreScreenRoute />);

    expect(screen.getByText('Loading parking data...')).toBeTruthy();
  });

  it('shows selected parking card when a spot is selected', () => {
    mockUseExploreMapState.mockReturnValueOnce(
      makeExploreMapState({
        selectedParking: BASE_ITEMS[0],
        selectedParkingId: '1',
      }),
    );

    render(<ExploreScreenRoute />);

    expect(screen.getByTestId('explore-selected-parking-card')).toBeTruthy();
  });

  it('shows empty state when no list items match the search query', () => {
    render(<ExploreScreenRoute />);

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    fireEvent.changeText(screen.getByTestId('explore-search-input'), 'zzznomatch');

    expect(screen.getByTestId('explore-empty-state')).toBeTruthy();
  });
});
