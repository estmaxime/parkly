import { Feather } from '@expo/vector-icons';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type {
  NativeScrollEvent,
  NativeSyntheticEvent,
  TextInputSubmitEditingEventData,
} from 'react-native';
import {
  ActivityIndicator,
  Keyboard,
  Pressable,
  ScrollView,
  Text,
  TextInput,
  View,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { ClusterMarkerBubble } from '@/components/explore/cluster-marker-bubble';
import { ExploreActionButtons } from '@/components/explore/explore-action-buttons';
import { ExploreLoadingIndicator } from '@/components/explore/explore-loading-indicator';
import { ExploreMapView } from '@/components/explore/explore-map-view';
import { ExploreParkingListCard } from '@/components/explore/explore-parking-list-card';
import { ExploreSelectedParkingCard } from '@/components/explore/explore-selected-parking-card';
import { ExploreTopControls } from '@/components/explore/explore-top-controls';
import { PriceMarkerBubble } from '@/components/explore/price-marker-bubble';
import {
  type ExploreMode,
  getExploreRegionDelta,
  getExploreSearchRadiusMeters,
  INITIAL_REGION,
} from '@/constants/explore';
import { useDevice } from '@/hooks/use-device';
import { useExploreMapState } from '@/hooks/use-explore-map-state';
import { useLocation } from '@/hooks/use-location';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { resolveSearchCoordinate } from '@/services/geocoding';
import type { ExploreParkingItem } from '@/services/parking';
import type { MapRegion } from '@/types/map';
import {
  buildExploreListItems,
  getPriceButtonLabel,
  getVehicleTypeButtonLabel,
  type PriceSort,
  regionFromCoordinate,
  regionFromParking,
  regionFromParkingItems,
  toParkingVehicleSize,
  VEHICLE_TYPES,
  type VehicleType,
} from '@/utils/explore';
import {
  buildExploreMapClusters,
  type ExploreMapClusterNode,
  regionFromMapCluster,
} from '@/utils/explore-clusters';
import { isNearScrollEnd } from '@/utils/scroll';

export default function ExploreScreen() {
  const router = useRouter();
  const params = useLocalSearchParams<{
    mode?: string | string[];
    openParkingId?: string | string[];
    query?: string | string[];
  }>();
  const { theme } = useParklyTheme();
  const { isLandscape, isTablet, screenWidth } = useDevice();
  const { location, permissionStatus, hasCheckedPermission, requestPermission } = useLocation({
    autoRequestPermission: true,
  });
  const mapRegionDelta = getExploreRegionDelta(isTablet);
  const searchRadiusMeters = getExploreSearchRadiusMeters(isTablet);

  const layout = useMemo(() => {
    const horizontalInset = isTablet ? 24 : 16;
    const availableWidth = screenWidth - horizontalInset * 2;
    const listContentMaxWidth = isTablet ? Math.min(availableWidth, 1120) : undefined;
    const resolvedListWidth = listContentMaxWidth ?? availableWidth;
    const isTwoColumnList = isTablet && resolvedListWidth >= 900;
    const listGap = isTwoColumnList ? 16 : 0;

    return {
      horizontalInset,
      isTwoColumnList,
      listCardWidth: isTwoColumnList ? Math.floor((resolvedListWidth - listGap) / 2) : undefined,
      listContentMaxWidth,
      loadingTopOffset: isTablet ? 144 : 120,
      mapControlsMaxWidth: isTablet ? Math.min(availableWidth, isLandscape ? 480 : 560) : undefined,
      previewCardWidth: isTablet
        ? Math.min(availableWidth, isLandscape ? 420 : 460)
        : Math.min(screenWidth - 72, 290),
      titleFontSize: isTablet ? 36 : 30,
    };
  }, [isLandscape, isTablet, screenWidth]);

  const initialMapRegion = useMemo(
    () =>
      location
        ? regionFromCoordinate(location, mapRegionDelta)
        : {
            ...INITIAL_REGION,
            latitudeDelta: mapRegionDelta,
            longitudeDelta: mapRegionDelta,
          },
    [location, mapRegionDelta],
  );

  const [mode, setMode] = useState<ExploreMode>('map');
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedPriceSort, setSelectedPriceSort] = useState<PriceSort>('none');
  const [selectedVehicleType, setSelectedVehicleType] = useState<VehicleType | null>(null);
  const [isVehicleTypeMenuOpen, setIsVehicleTypeMenuOpen] = useState(false);
  const [hasInteractedWithMap, setHasInteractedWithMap] = useState(false);
  const activeSearchQueryRef = useRef<string | null>(null);
  const handledOpenParkingIdRef = useRef<string | null>(null);
  const selectedVehicleSizes = useMemo(
    () => (selectedVehicleType ? [toParkingVehicleSize(selectedVehicleType)] : []),
    [selectedVehicleType],
  );

  const {
    mapRef,
    parkingSpots,
    currentRegion,
    selectedParking,
    selectedParkingId,
    setSelectedParkingId,
    isLoadingSpots,
    errorMessage,
    isLoadingMoreSpots,
    hasMoreParkingSpots,
    loadMoreParkingSpots,
    markerPoints,
    userPoint,
    focusRegion,
    handleMapLayout,
    handleRegionChange,
    scheduleProjectedPointsUpdate,
    handleRegionChangeComplete,
    recenterMap,
    retryLoadParkingSpots,
  } = useExploreMapState(location, {
    autoCenterEnabled: !hasInteractedWithMap,
    hasResolvedInitialLocation: hasCheckedPermission,
    initialRegion: initialMapRegion,
    mapRegionDelta,
    searchRadiusMeters,
    vehicleTypes: selectedVehicleSizes,
  });

  const listItems = useMemo(
    () =>
      buildExploreListItems(parkingSpots, searchQuery, selectedPriceSort, location ?? undefined),
    [location, parkingSpots, searchQuery, selectedPriceSort],
  );
  const mapNodes = useMemo(
    () => buildExploreMapClusters(parkingSpots, markerPoints, selectedParkingId),
    [markerPoints, parkingSpots, selectedParkingId],
  );

  const vehicleTypeLabel = getVehicleTypeButtonLabel(selectedVehicleType);
  const priceButtonLabel = getPriceButtonLabel(selectedPriceSort);
  const priceSortIconName =
    selectedPriceSort === 'lowToHigh'
      ? 'arrow-up'
      : selectedPriceSort === 'highToLow'
        ? 'arrow-down'
        : 'dollar-sign';
  const canShowNativeUserLocation = permissionStatus === 'granted';

  useEffect(() => {
    const requestedMode = Array.isArray(params.mode) ? params.mode[0] : params.mode;

    if (requestedMode === 'list' || requestedMode === 'map') {
      setMode(requestedMode);
    }
  }, [params.mode]);

  useEffect(() => {
    const requestedQuery = Array.isArray(params.query) ? params.query[0] : params.query;

    if (typeof requestedQuery === 'string') {
      setSearchQuery(requestedQuery);
    }
  }, [params.query]);

  const switchToListMode = () => {
    setIsVehicleTypeMenuOpen(false);
    setMode('list');
  };

  const handleSearchFocus = useCallback(() => {
    setHasInteractedWithMap(true);
  }, []);

  const handleSearchSubmit = useCallback(
    async (submittedQuery: string) => {
      const query = submittedQuery.trim();

      if (!query) {
        Keyboard.dismiss();
        return;
      }

      if (activeSearchQueryRef.current === query) {
        Keyboard.dismiss();
        return;
      }

      activeSearchQueryRef.current = query;
      setHasInteractedWithMap(true);

      try {
        const targetCoordinate = await resolveSearchCoordinate(query);
        if (!targetCoordinate) {
          return;
        }

        const targetRegion = regionFromCoordinate(targetCoordinate, mapRegionDelta);
        focusRegion(targetRegion);
      } catch {
        // A failed geocode should not block the search filter or keyboard dismissal.
      } finally {
        activeSearchQueryRef.current = null;
        Keyboard.dismiss();
      }
    },
    [focusRegion, mapRegionDelta],
  );

  const handleSearchInputSubmit = (
    event: NativeSyntheticEvent<TextInputSubmitEditingEventData>,
  ) => {
    void handleSearchSubmit(event.nativeEvent.text);
  };

  const switchToMapMode = useCallback(async () => {
    setIsVehicleTypeMenuOpen(false);

    const trimmedQuery = searchQuery.trim();
    if (trimmedQuery) {
      const matchingSpots = listItems.map((item) => item.spot);
      const targetRegion = regionFromParkingItems(matchingSpots, mapRegionDelta);

      if (targetRegion) {
        focusRegion(targetRegion, false);
      } else {
        await handleSearchSubmit(trimmedQuery);
      }
    }

    setMode('map');
  }, [focusRegion, handleSearchSubmit, listItems, mapRegionDelta, searchQuery]);

  const handleMarkerPress = (spot: ExploreParkingItem) => {
    setSelectedParkingId(spot.id);
    mapRef.current?.animateToRegion(regionFromParking(spot, mapRegionDelta), 250);
  };

  const handleClusterPress = useCallback(
    (cluster: ExploreMapClusterNode) => {
      const region = regionFromMapCluster(cluster, currentRegion);
      /* istanbul ignore next -- clusters rendered by this screen always contain at least one spot. */
      if (!region) {
        return;
      }

      setHasInteractedWithMap(true);
      setSelectedParkingId(null);
      focusRegion(region);
    },
    [currentRegion, focusRegion, setSelectedParkingId],
  );

  const handleMapPress = () => {
    setSelectedParkingId(null);
  };

  const onRegionChangeComplete = (region: MapRegion) => {
    handleRegionChangeComplete(region);
  };

  const handleRecenterPress = useCallback(async () => {
    if (location) {
      recenterMap();
      return;
    }

    const currentLocation = await requestPermission();
    if (!currentLocation) {
      return;
    }

    const targetRegion = regionFromCoordinate(currentLocation, mapRegionDelta);
    setSelectedParkingId(null);
    mapRef.current?.animateToRegion(targetRegion, 350);
    handleRegionChangeComplete(targetRegion);
  }, [
    handleRegionChangeComplete,
    location,
    mapRef,
    mapRegionDelta,
    recenterMap,
    requestPermission,
    setSelectedParkingId,
  ]);

  const toggleVehicleType = (vehicleType: VehicleType) => {
    setSelectedVehicleType((prev) => (prev === vehicleType ? null : vehicleType));
  };

  const toggleVehicleTypeMenu = () => {
    setIsVehicleTypeMenuOpen((prev) => !prev);
  };

  const handlePriceSortPress = () => {
    setIsVehicleTypeMenuOpen(false);
    setSelectedPriceSort((prev) => {
      if (prev === 'none') {
        return 'lowToHigh';
      }

      if (prev === 'lowToHigh') {
        return 'highToLow';
      }

      return 'none';
    });
  };

  const openParkingDetails = useCallback(
    (spot: ExploreParkingItem) => {
      router.push({
        pathname: '/parking/[id]',
        params: {
          id: spot.id,
          title: spot.title,
          addressShort: spot.addressShort,
          ...(spot.coverPhotoId ? { coverPhotoId: spot.coverPhotoId } : {}),
          latitude: String(spot.latitude),
          longitude: String(spot.longitude),
          priceFrom: String(spot.priceFrom),
          ratingAvg: String(spot.ratingAvg),
          ratingCount: String(spot.ratingCount),
          distanceMeters: String(spot.distanceMeters),
        },
      });
    },
    [router],
  );

  useEffect(() => {
    const requestedParkingId = Array.isArray(params.openParkingId)
      ? params.openParkingId[0]
      : params.openParkingId;

    if (!requestedParkingId || handledOpenParkingIdRef.current === requestedParkingId) {
      return;
    }

    const requestedParking = parkingSpots.find((spot) => spot.id === requestedParkingId);

    if (!requestedParking) {
      return;
    }

    setMode('list');
    handledOpenParkingIdRef.current = requestedParkingId;
    openParkingDetails(requestedParking);
  }, [openParkingDetails, params.openParkingId, parkingSpots]);

  const handleExploreListScroll = useCallback(
    (event: NativeSyntheticEvent<NativeScrollEvent>) => {
      if (isNearScrollEnd(event.nativeEvent)) {
        loadMoreParkingSpots();
      }
    },
    [loadMoreParkingSpots],
  );

  return (
    <SafeAreaView
      testID="explore-screen"
      className="flex-1"
      style={{ backgroundColor: theme.exploreBackground }}
      edges={['top']}
    >
      <StatusBar style={theme.statusBarStyle} />

      {mode === 'map' ? (
        <View
          testID="explore-map-mode"
          className="relative flex-1 overflow-hidden"
          style={{ backgroundColor: theme.exploreMapBackground }}
        >
          {hasCheckedPermission ? (
            <ExploreMapView
              ref={mapRef}
              testID="explore-map-view"
              style={{ flex: 1 }}
              initialRegion={currentRegion}
              showsCompass={false}
              showsUserLocation={canShowNativeUserLocation}
              followsUserLocation={canShowNativeUserLocation && !hasInteractedWithMap}
              tintColor={theme.mapUserDot}
              userLocationAnnotationTitle="Your location"
              toolbarEnabled={false}
              rotateEnabled={false}
              pitchEnabled={false}
              userInterfaceStyle={theme.mapStyle}
              onMapReady={scheduleProjectedPointsUpdate}
              onRegionChange={handleRegionChange}
              onRegionChangeComplete={onRegionChangeComplete}
              onLayout={handleMapLayout}
              onPanDrag={() => setHasInteractedWithMap(true)}
              onPress={handleMapPress}
            />
          ) : (
            <View testID="explore-map-initializing" className="flex-1" />
          )}

          <View className="absolute inset-0" pointerEvents="box-none">
            {mapNodes.map((node) => {
              if (node.kind === 'cluster') {
                return (
                  <Pressable
                    key={node.id}
                    testID={`explore-${node.id}`}
                    accessibilityLabel={`${node.spots.length} parking spots`}
                    accessibilityRole="button"
                    className="absolute"
                    hitSlop={8}
                    style={{
                      left: node.point.x,
                      top: node.point.y,
                      transform: [{ translateX: -24 }, { translateY: -24 }],
                    }}
                    onPress={() => handleClusterPress(node)}
                  >
                    <ClusterMarkerBubble count={node.spots.length} />
                  </Pressable>
                );
              }

              const isActive = selectedParkingId === node.spot.id;
              return (
                <Pressable
                  key={node.id}
                  testID={`explore-marker-${node.spot.id}`}
                  accessibilityLabel={`${node.spot.title} parking marker`}
                  accessibilityRole="button"
                  className="absolute"
                  hitSlop={8}
                  style={{
                    left: node.point.x,
                    top: node.point.y,
                    transform: [
                      { translateX: isActive ? -39 : -30 },
                      { translateY: isActive ? -58 : -47 },
                    ],
                  }}
                  onPress={() => handleMarkerPress(node.spot)}
                >
                  <PriceMarkerBubble price={node.spot.priceFrom} active={isActive} />
                </Pressable>
              );
            })}

            {userPoint ? (
              <View
                testID="explore-user-marker"
                className="absolute size-12 items-center justify-center rounded-full"
                pointerEvents="none"
                style={{
                  backgroundColor: theme.mapUserDot,
                  left: userPoint.x,
                  top: userPoint.y,
                  transform: [{ translateX: -24 }, { translateY: -24 }],
                }}
              >
                <View
                  className="size-4 rounded-full"
                  style={{ backgroundColor: theme.mapUserDotInner }}
                />
              </View>
            ) : null}
          </View>

          {!!selectedParking && (
            <ExploreSelectedParkingCard
              onPress={() => openParkingDetails(selectedParking)}
              testID="explore-selected-parking-card"
              containerStyle={{
                left: '50%',
                marginLeft: -(layout.previewCardWidth / 2),
                top: isTablet ? undefined : 330,
                bottom: isTablet ? 108 : undefined,
              }}
              isTablet={isTablet}
              spot={selectedParking}
              width={layout.previewCardWidth}
            />
          )}

          <View
            className="absolute left-0 right-0"
            pointerEvents="box-none"
            style={{
              paddingHorizontal: layout.horizontalInset,
              paddingTop: isTablet ? 18 : 12,
              top: 0,
            }}
          >
            <View
              style={{
                alignSelf: 'center',
                maxWidth: layout.mapControlsMaxWidth,
                width: '100%',
              }}
            >
              <ExploreTopControls
                isTablet={isTablet}
                searchQuery={searchQuery}
                onSearchFocus={handleSearchFocus}
                onSearchQueryChange={setSearchQuery}
                onSearchSubmit={handleSearchSubmit}
                isVehicleTypeMenuOpen={isVehicleTypeMenuOpen}
                selectedVehicleType={selectedVehicleType}
                onToggleVehicleTypeMenu={toggleVehicleTypeMenu}
                onToggleVehicleType={toggleVehicleType}
              />
            </View>
          </View>

          {!hasCheckedPermission ? (
            <ExploreLoadingIndicator
              label="Finding your location..."
              topOffset={layout.loadingTopOffset}
            />
          ) : isLoadingSpots ? (
            <ExploreLoadingIndicator topOffset={layout.loadingTopOffset} />
          ) : null}

          {!!errorMessage && !isLoadingSpots && (
            <View
              testID="explore-map-error-state"
              className="absolute rounded-[24px] border px-4 py-4"
              style={{
                backgroundColor: theme.dangerBackground,
                borderColor: theme.dangerBorder,
                left: layout.horizontalInset,
                right: layout.horizontalInset,
                top: layout.loadingTopOffset,
              }}
            >
              <Text className="text-[15px] font-semibold" style={{ color: theme.textPrimary }}>
                Unable to load parking spots
              </Text>
              <Text className="mt-1 text-[13px] leading-5" style={{ color: theme.textSecondary }}>
                {errorMessage}
              </Text>
              <Pressable
                testID="explore-map-error-retry-button"
                className="mt-3 self-start rounded-full px-4 py-2"
                style={{ backgroundColor: theme.accent }}
                onPress={retryLoadParkingSpots}
              >
                <Text className="text-[13px] font-semibold" style={{ color: theme.accentText }}>
                  Try again
                </Text>
              </Pressable>
            </View>
          )}

          <ExploreActionButtons
            hasMoreSpots={hasMoreParkingSpots}
            isLoadingMoreSpots={isLoadingMoreSpots}
            isTablet={isTablet}
            onListPress={switchToListMode}
            onLoadMorePress={loadMoreParkingSpots}
            onRecenterPress={() => {
              void handleRecenterPress();
            }}
          />
        </View>
      ) : (
        <View
          testID="explore-list-mode"
          className="flex-1"
          style={{
            paddingBottom: isTablet ? 12 : 8,
            paddingHorizontal: layout.horizontalInset,
            paddingTop: isTablet ? 20 : 8,
          }}
        >
          <View
            testID="explore-list-content"
            style={{
              alignSelf: 'center',
              flex: 1,
              maxWidth: layout.listContentMaxWidth,
              width: '100%',
            }}
          >
            <View className="flex-row items-center justify-between">
              <Text
                testID="explore-title"
                className="font-semibold"
                style={{ color: theme.textPrimary, fontSize: layout.titleFontSize }}
              >
                Explore
              </Text>

              <Pressable
                testID="explore-map-mode-button"
                className="flex-row items-center rounded-full"
                style={{
                  backgroundColor: theme.accent,
                  minHeight: isTablet ? 44 : 40,
                  paddingHorizontal: isTablet ? 18 : 16,
                }}
                onPress={switchToMapMode}
              >
                <Feather name="map" size={isTablet ? 17 : 16} color={theme.accentText} />
                <Text
                  className="ml-2 font-semibold"
                  style={{
                    color: theme.accentText,
                    fontSize: isTablet ? 15 : 14,
                  }}
                >
                  Map
                </Text>
              </Pressable>
            </View>

            <View style={{ marginTop: isTablet ? 20 : 16 }}>
              <View
                style={{
                  alignItems: layout.isTwoColumnList ? 'center' : undefined,
                  flexDirection: layout.isTwoColumnList ? 'row' : 'column',
                }}
              >
                <View
                  className="flex-row items-center rounded-full border px-4"
                  style={{
                    backgroundColor: theme.inputBackground,
                    borderColor: theme.inputBorder,
                    flex: layout.isTwoColumnList ? 1 : undefined,
                    minHeight: isTablet ? 56 : 50,
                  }}
                >
                  <Feather name="search" size={20} color={theme.textSecondary} />
                  <TextInput
                    testID="explore-search-input"
                    value={searchQuery}
                    onChangeText={setSearchQuery}
                    onFocus={handleSearchFocus}
                    onSubmitEditing={handleSearchInputSubmit}
                    className="ml-3 flex-1 py-3"
                    style={{
                      color: theme.textPrimary,
                      fontSize: isTablet ? 16 : 15,
                      lineHeight: isTablet ? 22 : 20,
                    }}
                    placeholder="Search by name, address, or city"
                    placeholderTextColor={theme.textSecondary}
                    autoCapitalize="none"
                    autoCorrect={false}
                    returnKeyType="search"
                  />
                  <View className="ml-2">
                    <Feather name="sliders" size={18} color={theme.textSecondary} />
                  </View>
                </View>

                <View
                  className="flex-row"
                  style={{
                    marginLeft: layout.isTwoColumnList ? 12 : 0,
                    marginTop: layout.isTwoColumnList ? 0 : 12,
                  }}
                >
                  <Pressable
                    testID="explore-vehicle-type-button"
                    className="flex-row items-center rounded-full px-4"
                    style={{
                      backgroundColor: theme.floatingSurfaceStrong,
                      minHeight: isTablet ? 42 : 36,
                    }}
                    onPress={toggleVehicleTypeMenu}
                  >
                    <Text
                      className="font-medium"
                      style={{
                        color: theme.textPrimary,
                        fontSize: isTablet ? 15 : 14,
                      }}
                    >
                      {vehicleTypeLabel}
                    </Text>
                    <Feather
                      name={isVehicleTypeMenuOpen ? 'chevron-up' : 'chevron-down'}
                      size={14}
                      color={theme.textPrimary}
                      style={{ marginLeft: 6 }}
                    />
                  </Pressable>

                  <Pressable
                    testID="explore-price-filter-button"
                    className="flex-row items-center rounded-full px-4"
                    style={{
                      backgroundColor: theme.floatingSurfaceStrong,
                      marginLeft: 8,
                      minHeight: isTablet ? 42 : 36,
                    }}
                    onPress={handlePriceSortPress}
                  >
                    <Text
                      testID="explore-price-sort-label"
                      className="font-medium"
                      style={{
                        color: theme.textPrimary,
                        fontSize: isTablet ? 15 : 14,
                      }}
                    >
                      {priceButtonLabel}
                    </Text>
                    <Feather
                      name={priceSortIconName}
                      size={14}
                      color={theme.textPrimary}
                      style={{ marginLeft: 6 }}
                    />
                  </Pressable>
                </View>
              </View>

              {isVehicleTypeMenuOpen && (
                <View
                  testID="explore-vehicle-type-menu"
                  className="mt-3 overflow-hidden rounded-xl border"
                  style={{
                    backgroundColor: theme.floatingSurfaceStrong,
                    borderColor: theme.floatingSurfaceBorder,
                    width: isTablet ? 188 : 170,
                  }}
                >
                  {VEHICLE_TYPES.map((vehicleType, index) => (
                    <Pressable
                      key={vehicleType}
                      testID={`explore-vehicle-type-option-${vehicleType.toLowerCase()}`}
                      className="justify-center px-4"
                      onPress={() => toggleVehicleType(vehicleType)}
                      style={{
                        backgroundColor:
                          selectedVehicleType === vehicleType
                            ? theme.menuSelectedBackground
                            : 'transparent',
                        borderBottomColor: theme.floatingSurfaceBorder,
                        borderBottomWidth: index === VEHICLE_TYPES.length - 1 ? 0 : 1,
                        minHeight: isTablet ? 48 : 44,
                      }}
                    >
                      <Text
                        className="font-medium"
                        style={{
                          color: theme.textPrimary,
                          fontSize: isTablet ? 17 : 16,
                        }}
                      >
                        {vehicleType}
                      </Text>
                    </Pressable>
                  ))}
                </View>
              )}
            </View>

            {!!errorMessage && !isLoadingSpots && (
              <View
                testID="explore-list-error-state"
                className="mt-4 rounded-2xl border px-5 py-4"
                style={{
                  backgroundColor: theme.dangerBackground,
                  borderColor: theme.dangerBorder,
                }}
              >
                <Text className="text-[15px] font-semibold" style={{ color: theme.textPrimary }}>
                  Unable to load parking spots
                </Text>
                <Text className="mt-1 text-[13px] leading-5" style={{ color: theme.textSecondary }}>
                  {errorMessage}
                </Text>
                <Pressable
                  testID="explore-list-error-retry-button"
                  className="mt-3 self-start rounded-full px-4 py-2"
                  style={{ backgroundColor: theme.accent }}
                  onPress={retryLoadParkingSpots}
                >
                  <Text className="text-[13px] font-semibold" style={{ color: theme.accentText }}>
                    Try again
                  </Text>
                </Pressable>
              </View>
            )}

            <ScrollView
              testID="explore-list-scroll"
              className="mt-4 flex-1"
              showsVerticalScrollIndicator={false}
              contentContainerStyle={{ paddingBottom: isTablet ? 36 : 28 }}
              scrollEventThrottle={16}
              onScroll={handleExploreListScroll}
            >
              <View
                testID="explore-list-results"
                style={
                  layout.isTwoColumnList
                    ? {
                        flexDirection: 'row',
                        flexWrap: 'wrap',
                        justifyContent: 'space-between',
                      }
                    : undefined
                }
              >
                {listItems.map((item) => (
                  <ExploreParkingListCard
                    key={item.spot.id}
                    onPress={() => openParkingDetails(item.spot)}
                    testID={`explore-list-card-${item.spot.id}`}
                    distanceMiles={item.distanceMiles}
                    isTablet={isTablet}
                    spot={item.spot}
                    width={layout.listCardWidth}
                  />
                ))}
              </View>

              {!isLoadingSpots && !errorMessage && listItems.length === 0 && (
                <View
                  testID="explore-empty-state"
                  className="rounded-2xl border px-5 py-7"
                  style={{
                    backgroundColor: theme.inputBackground,
                    borderColor: theme.inputBorder,
                  }}
                >
                  <Text className="text-center text-[15px]" style={{ color: theme.textSecondary }}>
                    No parking spots match the current filters.
                  </Text>
                </View>
              )}

              {isLoadingMoreSpots ? (
                <View
                  testID="explore-list-loading-more"
                  className="mt-4 flex-row items-center justify-center"
                >
                  <ActivityIndicator size="small" color={theme.accent} />
                  <Text
                    className="ml-2 font-medium"
                    style={{ color: theme.textSecondary, fontSize: isTablet ? 14 : 13 }}
                  >
                    Loading more spots...
                  </Text>
                </View>
              ) : null}
            </ScrollView>
          </View>

          {isLoadingSpots && <ExploreLoadingIndicator topOffset={layout.loadingTopOffset} />}
        </View>
      )}
    </SafeAreaView>
  );
}
