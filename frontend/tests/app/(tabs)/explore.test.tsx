import { configureStore } from '@reduxjs/toolkit';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react-native';
import React from 'react';
import { Keyboard, StyleSheet } from 'react-native';
import { Provider } from 'react-redux';

import ExploreScreenRoute from '@/app/(tabs)/explore';
import { useDevice } from '@/hooks/use-device';
import { useExploreMapState } from '@/hooks/use-explore-map-state';
import { useLocation } from '@/hooks/use-location';
import { resolveSearchCoordinate } from '@/services/geocoding';
import type { ExploreParkingItem } from '@/services/parking';
import { themeReducer } from '@/store/slices/theme-slice';

const mockPush = jest.fn();
const mockUseLocalSearchParams = jest.fn(() => ({}));

jest.mock('@react-navigation/native', () => {
  const actual = jest.requireActual('@react-navigation/native');
  return {
    ...actual,
    useTheme: () => ({ dark: true }),
  };
});

jest.mock('expo-router', () => ({
  useLocalSearchParams: () => mockUseLocalSearchParams(),
  useRouter: () => ({
    push: mockPush,
  }),
}));

jest.mock('react-native-maps', () => {
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const React = require('react');
  // eslint-disable-next-line @typescript-eslint/no-require-imports
  const { View } = require('react-native');

  const MockMapView = React.forwardRef((props: Record<string, unknown>, _ref: unknown) => (
    <View {...props} />
  ));
  MockMapView.displayName = 'MockMapView';

  return { __esModule: true, default: MockMapView };
});

jest.mock('@/components/parking/parking-cover-photo-image', () => {
  const React = jest.requireActual('react');
  const { View } = jest.requireActual('react-native');

  return {
    ParkingCoverPhotoImage: ({ photoId, ...props }: { photoId?: string | null }) => (
      <View {...props} testID={`parking-cover-photo-${photoId ?? 'fallback'}`} />
    ),
  };
});

jest.mock('@/hooks/use-explore-map-state', () => ({
  useExploreMapState: jest.fn(),
}));

jest.mock('@/hooks/use-location', () => ({
  useLocation: jest.fn(),
}));

jest.mock('@/hooks/use-device', () => ({
  useDevice: jest.fn(),
}));

jest.mock('@/services/geocoding', () => ({
  resolveSearchCoordinate: jest.fn(),
}));

type ExploreMapState = ReturnType<typeof useExploreMapState>;

const mockUseExploreMapState = useExploreMapState as jest.MockedFunction<typeof useExploreMapState>;
const mockUseLocation = useLocation as jest.MockedFunction<typeof useLocation>;
const mockUseDevice = useDevice as jest.MockedFunction<typeof useDevice>;
const mockResolveSearchCoordinate = resolveSearchCoordinate as jest.MockedFunction<
  typeof resolveSearchCoordinate
>;

const BASE_ITEMS: ExploreParkingItem[] = [
  {
    id: '1',
    title: 'Central Plaza Garage',
    addressShort: '123 Main St, Downtown',
    searchText: 'Central Plaza Garage 123 Main St Downtown San Francisco',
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
    searchText: 'City Center Parking 80 Market St Downtown Oakland',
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
    searchText: 'Mission Garage 450 Mission St San Jose',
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
    currentRegion: {
      latitude: 37.7749,
      longitude: -122.4194,
      latitudeDelta: 0.012,
      longitudeDelta: 0.012,
    },
    selectedParking: null,
    selectedParkingId: null,
    setSelectedParkingId: jest.fn(),
    isLoadingSpots: false,
    errorMessage: null,
    isLoadingMoreSpots: false,
    hasMoreParkingSpots: false,
    loadMoreParkingSpots: jest.fn(),
    markerPoints: {},
    userPoint: null,
    focusRegion: jest.fn(),
    handleMapLayout: jest.fn(),
    handleRegionChange: jest.fn(),
    scheduleProjectedPointsUpdate: jest.fn(),
    handleRegionChangeComplete: jest.fn(),
    recenterMap: jest.fn(),
    retryLoadParkingSpots: jest.fn(),
    ...overrides,
  };
}

function renderExplore() {
  const store = configureStore({
    reducer: {
      theme: themeReducer,
    },
  });

  return render(
    <Provider store={store}>
      <ExploreScreenRoute />
    </Provider>,
  );
}

describe('ExploreScreenRoute', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockUseLocalSearchParams.mockReturnValue({});
    mockUseDevice.mockReturnValue({
      isLandscape: false,
      isLargeTablet: false,
      isTablet: false,
      longestSide: 844,
      screenHeight: 844,
      screenWidth: 390,
      shortestSide: 390,
    });
    mockUseLocation.mockReturnValue({
      location: null,
      permissionStatus: 'denied',
      hasCheckedPermission: true,
      isLoading: false,
      error: null,
      requestPermission: jest.fn(),
    });
    mockUseExploreMapState.mockImplementation((_location, options) =>
      makeExploreMapState({
        currentRegion: options?.initialRegion,
      }),
    );
  });

  it('starts in map mode by default', () => {
    renderExplore();

    expect(screen.getByTestId('explore-map-mode')).toBeTruthy();
    expect(screen.getByTestId('explore-map-view')).toBeTruthy();
    expect(screen.queryByTestId('explore-list-mode')).toBeNull();
  });

  it('waits for the initial location decision before mounting the map', () => {
    mockUseLocation.mockReturnValueOnce({
      location: null,
      permissionStatus: 'undetermined',
      hasCheckedPermission: false,
      isLoading: true,
      error: null,
      requestPermission: jest.fn(),
    });

    renderExplore();

    expect(screen.getByTestId('explore-map-initializing')).toBeTruthy();
    expect(screen.queryByTestId('explore-map-view')).toBeNull();
    expect(screen.getByText('Finding your location...')).toBeTruthy();
  });

  it('uses the current location as the initial map region once resolved', () => {
    mockUseLocation.mockReturnValueOnce({
      location: {
        latitude: 48.1486,
        longitude: 17.1077,
        accuracy: 12,
      },
      permissionStatus: 'granted',
      hasCheckedPermission: true,
      isLoading: false,
      error: null,
      requestPermission: jest.fn(),
    });
    mockUseExploreMapState.mockImplementationOnce((_location, options) =>
      makeExploreMapState({
        currentRegion: options?.initialRegion,
        userPoint: { x: 120, y: 220 },
      }),
    );

    renderExplore();

    expect(screen.getByTestId('explore-map-view').props.initialRegion).toEqual({
      latitude: 48.1486,
      longitude: 17.1077,
      latitudeDelta: 0.012,
      longitudeDelta: 0.012,
    });
    expect(screen.getByTestId('explore-map-view').props.showsUserLocation).toBe(true);
    expect(screen.getByTestId('explore-map-view').props.followsUserLocation).toBe(true);
    expect(StyleSheet.flatten(screen.getByTestId('explore-user-marker').props.style)).toEqual(
      expect.objectContaining({
        left: 120,
        top: 220,
      }),
    );
  });

  it('passes a wider search radius and viewport to the map hook on tablets', () => {
    mockUseDevice.mockReturnValue({
      isLandscape: true,
      isLargeTablet: true,
      isTablet: true,
      longestSide: 1024,
      screenHeight: 768,
      screenWidth: 1024,
      shortestSide: 768,
    });

    renderExplore();

    expect(mockUseExploreMapState).toHaveBeenCalledWith(
      null,
      expect.objectContaining({
        initialRegion: expect.objectContaining({
          latitudeDelta: 0.02,
          longitudeDelta: 0.02,
        }),
        mapRegionDelta: 0.02,
        searchRadiusMeters: 2000,
      }),
    );
  });

  it('switches from map mode to list mode when List is pressed', () => {
    renderExplore();

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));

    expect(screen.getByTestId('explore-list-mode')).toBeTruthy();
    expect(screen.queryByTestId('explore-map-mode')).toBeNull();
  });

  it('switches back to map mode when Map is pressed in list mode', () => {
    renderExplore();

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    fireEvent.press(screen.getByTestId('explore-map-mode-button'));

    expect(screen.getByTestId('explore-map-mode')).toBeTruthy();
    expect(screen.queryByTestId('explore-list-mode')).toBeNull();
  });

  it('keeps only one selected vehicle filter at a time', () => {
    renderExplore();

    fireEvent.press(screen.getByTestId('explore-vehicle-type-button'));
    fireEvent.press(screen.getByTestId('explore-vehicle-type-option-suv'));
    fireEvent.press(screen.getByTestId('explore-vehicle-type-option-compact'));

    expect(mockUseExploreMapState).toHaveBeenLastCalledWith(
      null,
      expect.objectContaining({
        vehicleTypes: ['compact'],
      }),
    );
  });

  it('renders list cards from fetched parking data', () => {
    renderExplore();

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));

    expect(StyleSheet.flatten(screen.getByTestId('explore-list-content').props.style)?.flex).toBe(
      1,
    );
    expect(screen.getByTestId('explore-list-card-1')).toBeTruthy();
    expect(screen.getByTestId('explore-list-card-2')).toBeTruthy();
    expect(screen.getByTestId('explore-list-card-3')).toBeTruthy();
  });

  it('uses a two-column list layout on wider tablets', () => {
    mockUseDevice.mockReturnValue({
      isLandscape: true,
      isLargeTablet: true,
      isTablet: true,
      longestSide: 1024,
      screenHeight: 768,
      screenWidth: 1024,
      shortestSide: 768,
    });

    renderExplore();
    fireEvent.press(screen.getByTestId('explore-list-mode-button'));

    expect(screen.getByTestId('explore-list-results').props.style).toEqual(
      expect.objectContaining({
        flexDirection: 'row',
        flexWrap: 'wrap',
        justifyContent: 'space-between',
      }),
    );
    expect(StyleSheet.flatten(screen.getByTestId('explore-list-card-1').props.style)?.width).toBe(
      480,
    );
  });

  it('navigates to the detail screen when a list card is pressed', () => {
    renderExplore();

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    fireEvent.press(screen.getByTestId('explore-list-card-1'));

    expect(mockPush).toHaveBeenCalledWith({
      pathname: '/parking/[id]',
      params: {
        id: '1',
        title: 'Central Plaza Garage',
        addressShort: '123 Main St, Downtown',
        latitude: '37.7761',
        longitude: '-122.4189',
        priceFrom: '4.5',
        ratingAvg: '4.8',
        ratingCount: '20',
        distanceMeters: '278',
      },
    });
  });

  it('filters list cards by search query (title and addressShort)', () => {
    renderExplore();

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    fireEvent.changeText(screen.getByTestId('explore-search-input'), 'mission');

    expect(screen.getByTestId('explore-list-card-3')).toBeTruthy();
    expect(screen.queryByTestId('explore-list-card-1')).toBeNull();
    expect(screen.queryByTestId('explore-list-card-2')).toBeNull();
  });

  it('filters list cards by city search text', () => {
    renderExplore();

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    fireEvent.changeText(screen.getByTestId('explore-search-input'), 'san francisco');

    expect(screen.getByTestId('explore-list-card-1')).toBeTruthy();
    expect(screen.queryByTestId('explore-list-card-2')).toBeNull();
    expect(screen.queryByTestId('explore-list-card-3')).toBeNull();
  });

  it('recenters the map when a city search is submitted', async () => {
    const focusRegion = jest.fn();
    const exploreMapState = makeExploreMapState({
      focusRegion,
    });

    mockResolveSearchCoordinate.mockResolvedValueOnce({ latitude: 48.1486, longitude: 17.1077 });
    mockUseExploreMapState.mockReturnValue(exploreMapState);

    renderExplore();

    fireEvent.changeText(screen.getByTestId('explore-header-search-input'), 'Bratislava');
    fireEvent(screen.getByTestId('explore-header-search-input'), 'focus');
    fireEvent(screen.getByTestId('explore-header-search-input'), 'submitEditing', {
      nativeEvent: { text: 'Bratislava' },
    });

    await waitFor(() => {
      expect(mockResolveSearchCoordinate).toHaveBeenCalledWith('Bratislava');
      expect(focusRegion).toHaveBeenCalledWith(
        expect.objectContaining({
          latitude: 48.1486,
          longitude: 17.1077,
          latitudeDelta: 0.012,
          longitudeDelta: 0.012,
        }),
      );
    });
  });

  it('keeps the searched area when switching from list mode back to map mode', async () => {
    const focusRegion = jest.fn();
    mockUseExploreMapState.mockImplementation((_location, options) =>
      makeExploreMapState({
        currentRegion: options?.initialRegion,
        focusRegion,
      }),
    );

    renderExplore();

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    fireEvent.changeText(screen.getByTestId('explore-search-input'), 'mission');
    fireEvent.press(screen.getByTestId('explore-map-mode-button'));

    await waitFor(() => {
      expect(focusRegion).toHaveBeenCalledWith(
        expect.objectContaining({
          latitude: 37.7732,
          longitude: -122.4177,
          latitudeDelta: 0.012,
          longitudeDelta: 0.012,
        }),
        false,
      );
    });
  });

  it('requests location and recenters when the recenter button is pressed without a loaded location', async () => {
    const requestPermission = jest.fn().mockResolvedValue({
      latitude: 48.1486,
      longitude: 17.1077,
      accuracy: 12,
    });
    const animateToRegion = jest.fn();
    const handleRegionChangeComplete = jest.fn();
    const setSelectedParkingId = jest.fn();

    mockUseLocation.mockReturnValueOnce({
      location: null,
      permissionStatus: 'undetermined',
      hasCheckedPermission: true,
      isLoading: false,
      error: null,
      requestPermission,
    });
    mockUseExploreMapState.mockReturnValueOnce(
      makeExploreMapState({
        mapRef: { current: { animateToRegion } as never },
        handleRegionChangeComplete,
        setSelectedParkingId,
      }),
    );

    renderExplore();
    fireEvent.press(screen.getByTestId('explore-recenter-button'));

    await waitFor(() => {
      expect(requestPermission).toHaveBeenCalledTimes(1);
      expect(animateToRegion).toHaveBeenCalledWith(
        expect.objectContaining({
          latitude: 48.1486,
          longitude: 17.1077,
          latitudeDelta: 0.012,
          longitudeDelta: 0.012,
        }),
        350,
      );
      expect(handleRegionChangeComplete).toHaveBeenCalledWith(
        expect.objectContaining({
          latitude: 48.1486,
          longitude: 17.1077,
        }),
      );
      expect(setSelectedParkingId).toHaveBeenCalledWith(null);
    });
  });

  it('sorts list cards by price directly when pressing the price chip', () => {
    renderExplore();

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

    fireEvent.press(screen.getByTestId('explore-price-filter-button'));
    expect(screen.getByTestId('explore-price-sort-label').props.children).toBe('Price');
  });

  it('keeps vehicle type selection state when switching between modes', () => {
    renderExplore();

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

  it('clears the vehicle filter when the selected type is pressed again', () => {
    renderExplore();

    const vehicleTypeButton = screen.getByTestId('explore-vehicle-type-button');
    fireEvent.press(vehicleTypeButton);
    fireEvent.press(screen.getByTestId('explore-vehicle-type-option-suv'));
    expect(within(vehicleTypeButton).getByText('SUV')).toBeTruthy();

    fireEvent.press(screen.getByTestId('explore-vehicle-type-option-suv'));

    expect(within(vehicleTypeButton).getByText('Vehicle Type')).toBeTruthy();
    expect(mockUseExploreMapState).toHaveBeenLastCalledWith(
      null,
      expect.objectContaining({
        vehicleTypes: [],
      }),
    );
  });

  it('shows loading indicator while parking data is being fetched', () => {
    mockUseExploreMapState.mockReturnValueOnce(makeExploreMapState({ isLoadingSpots: true }));

    renderExplore();

    expect(screen.getByText('Loading parking data...')).toBeTruthy();
  });

  it('keeps the loading indicator available after switching to list mode', () => {
    mockUseExploreMapState.mockReturnValue(makeExploreMapState({ isLoadingSpots: true }));

    renderExplore();

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));

    expect(screen.getByText('Loading parking data...')).toBeTruthy();
  });

  it('shows selected parking card when a spot is selected', () => {
    mockUseExploreMapState.mockReturnValueOnce(
      makeExploreMapState({
        selectedParking: BASE_ITEMS[0],
        selectedParkingId: '1',
      }),
    );

    renderExplore();

    expect(screen.getByTestId('explore-selected-parking-card')).toBeTruthy();
  });

  it('clusters nearby parking markers and zooms into the cluster when pressed', () => {
    const focusRegion = jest.fn();
    const setSelectedParkingId = jest.fn();
    mockUseExploreMapState.mockReturnValueOnce(
      makeExploreMapState({
        focusRegion,
        markerPoints: {
          '1': { x: 100, y: 100 },
          '2': { x: 124, y: 112 },
          '3': { x: 320, y: 280 },
        },
        setSelectedParkingId,
      }),
    );

    renderExplore();

    const cluster = screen.getByLabelText('2 parking spots');
    expect(cluster.props.testID).toMatch(/^explore-cluster:2:/);
    expect(screen.queryByTestId('explore-marker-1')).toBeNull();
    expect(screen.queryByTestId('explore-marker-2')).toBeNull();
    expect(screen.getByTestId('explore-marker-3')).toBeTruthy();

    fireEvent.press(cluster);

    expect(setSelectedParkingId).toHaveBeenCalledWith(null);
    expect(focusRegion).toHaveBeenCalledTimes(1);
    const [targetRegion] = focusRegion.mock.calls[0];
    expect(targetRegion.latitude).toBeCloseTo(37.7767);
    expect(targetRegion.longitude).toBeCloseTo(-122.4174);
  });

  it('shows empty state when no list items match the search query', () => {
    renderExplore();

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    fireEvent.changeText(screen.getByTestId('explore-search-input'), 'zzznomatch');

    expect(screen.getByTestId('explore-empty-state')).toBeTruthy();
  });

  it('loads the next parking page when the list scroll reaches the bottom', () => {
    const loadMoreParkingSpots = jest.fn();
    mockUseExploreMapState.mockReturnValue(
      makeExploreMapState({
        hasMoreParkingSpots: true,
        loadMoreParkingSpots,
      }),
    );

    renderExplore();

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    fireEvent.scroll(screen.getByTestId('explore-list-scroll'), {
      nativeEvent: {
        contentOffset: { y: 900 },
        contentSize: { height: 1000, width: 390 },
        layoutMeasurement: { height: 200, width: 390 },
      },
    });

    expect(loadMoreParkingSpots).toHaveBeenCalledTimes(1);
  });

  it('loads the next parking page from map mode', () => {
    const loadMoreParkingSpots = jest.fn();
    mockUseExploreMapState.mockReturnValue(
      makeExploreMapState({
        hasMoreParkingSpots: true,
        loadMoreParkingSpots,
      }),
    );

    renderExplore();

    fireEvent.press(screen.getByTestId('explore-map-load-more-button'));

    expect(loadMoreParkingSpots).toHaveBeenCalledTimes(1);
  });

  it('dismisses empty and duplicate search submissions', async () => {
    const dismissSpy = jest.spyOn(Keyboard, 'dismiss').mockImplementation(() => undefined);
    let resolveSearch:
      | ((value: { latitude: number; longitude: number } | null) => void)
      | undefined;
    mockResolveSearchCoordinate.mockImplementation(
      () =>
        new Promise((resolve) => {
          resolveSearch = resolve;
        }),
    );

    renderExplore();

    fireEvent.changeText(screen.getByTestId('explore-header-search-input'), '   ');
    fireEvent(screen.getByTestId('explore-header-search-input'), 'submitEditing', {
      nativeEvent: { text: '   ' },
    });
    expect(dismissSpy).toHaveBeenCalledTimes(1);

    fireEvent.changeText(screen.getByTestId('explore-header-search-input'), 'Vienna');
    fireEvent(screen.getByTestId('explore-header-search-input'), 'submitEditing', {
      nativeEvent: { text: 'Vienna' },
    });
    fireEvent(screen.getByTestId('explore-header-search-input'), 'submitEditing', {
      nativeEvent: { text: 'Vienna' },
    });

    expect(dismissSpy).toHaveBeenCalledTimes(2);
    resolveSearch?.(null);

    await waitFor(() => {
      expect(mockResolveSearchCoordinate).toHaveBeenCalledWith('Vienna');
    });
  });

  it('submits list search text and falls back to geocoding when no list item matches', async () => {
    const focusRegion = jest.fn();
    mockResolveSearchCoordinate.mockResolvedValueOnce({ latitude: 51.5072, longitude: -0.1276 });
    mockUseExploreMapState.mockReturnValue(
      makeExploreMapState({
        focusRegion,
      }),
    );

    renderExplore();

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    fireEvent.changeText(screen.getByTestId('explore-search-input'), 'London');
    fireEvent(screen.getByTestId('explore-search-input'), 'submitEditing', {
      nativeEvent: { text: 'London' },
    });
    fireEvent.press(screen.getByTestId('explore-map-mode-button'));

    await waitFor(() => {
      expect(mockResolveSearchCoordinate).toHaveBeenCalledWith('London');
      expect(focusRegion).toHaveBeenCalledWith(
        expect.objectContaining({
          latitude: 51.5072,
          longitude: -0.1276,
        }),
      );
    });
  });

  it('handles marker, selected-card, map press, pan, and region callbacks', () => {
    const animateToRegion = jest.fn();
    const setSelectedParkingId = jest.fn();
    const handleRegionChangeComplete = jest.fn();
    mockUseExploreMapState.mockReturnValueOnce(
      makeExploreMapState({
        mapRef: { current: { animateToRegion, pointForCoordinate: jest.fn() } },
        markerPoints: {
          '1': { x: 100, y: 100 },
        },
        selectedParking: BASE_ITEMS[0],
        selectedParkingId: '1',
        setSelectedParkingId,
        handleRegionChangeComplete,
      }),
    );

    renderExplore();

    fireEvent.press(screen.getByTestId('explore-marker-1'));
    expect(setSelectedParkingId).toHaveBeenCalledWith('1');
    expect(animateToRegion).toHaveBeenCalledWith(
      expect.objectContaining({ latitude: 37.7761 }),
      250,
    );

    fireEvent.press(screen.getByTestId('explore-selected-parking-card'));
    expect(mockPush).toHaveBeenCalledWith(
      expect.objectContaining({
        pathname: '/parking/[id]',
      }),
    );

    fireEvent(screen.getByTestId('explore-map-view'), 'press');
    expect(setSelectedParkingId).toHaveBeenCalledWith(null);

    fireEvent(screen.getByTestId('explore-map-view'), 'regionChangeComplete', {
      latitude: 37,
      longitude: -122,
      latitudeDelta: 0.02,
      longitudeDelta: 0.02,
    });
    expect(handleRegionChangeComplete).toHaveBeenCalledWith(
      expect.objectContaining({ latitude: 37 }),
    );

    fireEvent(screen.getByTestId('explore-map-view'), 'panDrag');
    expect(mockUseExploreMapState).toHaveBeenLastCalledWith(
      null,
      expect.objectContaining({
        autoCenterEnabled: false,
      }),
    );
  });

  it('shows retry states and list loading-more feedback', () => {
    const retryLoadParkingSpots = jest.fn();
    mockUseExploreMapState.mockReturnValue(
      makeExploreMapState({
        errorMessage: 'Network unavailable',
        retryLoadParkingSpots,
      }),
    );

    const { unmount } = renderExplore();

    expect(screen.getByTestId('explore-map-error-state')).toBeTruthy();
    fireEvent.press(screen.getByTestId('explore-map-error-retry-button'));
    expect(retryLoadParkingSpots).toHaveBeenCalledTimes(1);
    unmount();

    mockUseExploreMapState.mockReturnValue(
      makeExploreMapState({
        errorMessage: 'Network unavailable',
        isLoadingMoreSpots: true,
        retryLoadParkingSpots,
      }),
    );
    renderExplore();
    fireEvent.press(screen.getByTestId('explore-list-mode-button'));

    expect(screen.getByTestId('explore-list-error-state')).toBeTruthy();
    expect(screen.getByTestId('explore-list-loading-more')).toBeTruthy();
    fireEvent.press(screen.getByTestId('explore-list-error-retry-button'));
    expect(retryLoadParkingSpots).toHaveBeenCalledTimes(2);
  });

  it('renders the list-mode vehicle menu and selected option styles', () => {
    renderExplore();

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    fireEvent.press(screen.getByTestId('explore-vehicle-type-button'));

    expect(screen.getByTestId('explore-vehicle-type-menu')).toBeTruthy();
    fireEvent.press(screen.getByTestId('explore-vehicle-type-option-van'));

    expect(within(screen.getByTestId('explore-vehicle-type-button')).getByText('Van')).toBeTruthy();
  });

  it('uses portrait tablet overlay and list loading styles', () => {
    mockUseDevice.mockReturnValue({
      isLandscape: false,
      isLargeTablet: true,
      isTablet: true,
      longestSide: 1112,
      screenHeight: 1112,
      screenWidth: 834,
      shortestSide: 834,
    });
    mockUseLocation.mockReturnValue({
      location: {
        latitude: 37.7749,
        longitude: -122.4194,
        accuracy: 10,
      },
      permissionStatus: 'granted',
      hasCheckedPermission: true,
      isLoading: false,
      error: null,
      requestPermission: jest.fn(),
    });
    mockUseExploreMapState.mockReturnValue(
      makeExploreMapState({
        hasMoreParkingSpots: true,
        isLoadingMoreSpots: true,
        markerPoints: {
          '1': { x: 100, y: 100 },
        },
        selectedParking: BASE_ITEMS[0],
        selectedParkingId: '1',
        userPoint: { x: 200, y: 240 },
      }),
    );

    renderExplore();

    expect(screen.getByTestId('explore-selected-parking-card')).toBeTruthy();

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    fireEvent.press(screen.getByTestId('explore-vehicle-type-button'));

    expect(StyleSheet.flatten(screen.getByTestId('explore-vehicle-type-menu').props.style)).toEqual(
      expect.objectContaining({
        width: 188,
      }),
    );
    expect(StyleSheet.flatten(screen.getByText('Loading more spots...').props.style)).toEqual(
      expect.objectContaining({
        fontSize: 14,
      }),
    );
  });

  it('includes a cover photo id in detail navigation params', () => {
    mockUseExploreMapState.mockReturnValue(
      makeExploreMapState({
        parkingSpots: [
          {
            ...BASE_ITEMS[0],
            coverPhotoId: 'cover-photo-1',
          },
        ],
      }),
    );

    renderExplore();

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    fireEvent.press(screen.getByTestId('explore-list-card-1'));

    expect(mockPush).toHaveBeenCalledWith(
      expect.objectContaining({
        params: expect.objectContaining({
          coverPhotoId: 'cover-photo-1',
        }),
      }),
    );
  });

  it('does not load another page before list scroll reaches the end', () => {
    const loadMoreParkingSpots = jest.fn();
    mockUseExploreMapState.mockReturnValue(
      makeExploreMapState({
        hasMoreParkingSpots: true,
        loadMoreParkingSpots,
      }),
    );

    renderExplore();

    fireEvent.press(screen.getByTestId('explore-list-mode-button'));
    fireEvent.scroll(screen.getByTestId('explore-list-scroll'), {
      nativeEvent: {
        contentOffset: { y: 10 },
        contentSize: { height: 1000, width: 390 },
        layoutMeasurement: { height: 200, width: 390 },
      },
    });

    expect(loadMoreParkingSpots).not.toHaveBeenCalled();
  });
});
