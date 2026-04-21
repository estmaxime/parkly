import { Feather } from '@expo/vector-icons';
import { useTheme } from '@react-navigation/native';
import { useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useMemo, useRef, useState } from 'react';
import type { NativeSyntheticEvent, TextInputSubmitEditingEventData } from 'react-native';
import { Keyboard, Pressable, ScrollView, Text, TextInput, View } from 'react-native';
import MapView, { type Region } from 'react-native-maps';
import { SafeAreaView } from 'react-native-safe-area-context';

import { ExploreActionButtons } from '@/components/explore/explore-action-buttons';
import { ExploreLoadingIndicator } from '@/components/explore/explore-loading-indicator';
import { ExploreParkingListCard } from '@/components/explore/explore-parking-list-card';
import { ExploreSelectedParkingCard } from '@/components/explore/explore-selected-parking-card';
import { ExploreTopControls } from '@/components/explore/explore-top-controls';
import { PriceMarkerBubble } from '@/components/explore/price-marker-bubble';
import { type ExploreMode, INITIAL_REGION, isHttpParkingMode } from '@/constants/explore';
import { ParklyTheme } from '@/constants/theme';
import { useDevice } from '@/hooks/use-device';
import { useExploreMapState } from '@/hooks/use-explore-map-state';
import { useLocation } from '@/hooks/use-location';
import { resolveSearchCoordinate } from '@/services/geocoding';
import type { ExploreParkingItem } from '@/services/parking';
import {
  buildExploreListItems,
  getPriceButtonLabel,
  getVehicleTypeButtonLabel,
  type PriceSort,
  regionFromCoordinate,
  regionFromParking,
  VEHICLE_TYPES,
  type VehicleType,
} from '@/utils/explore';

export default function ExploreScreen() {
  const { dark } = useTheme();
  const router = useRouter();
  const { screenWidth } = useDevice();
  const previewCardWidth = Math.min(screenWidth - 72, 290);
  const { location, hasCheckedPermission } = useLocation({ autoRequestPermission: true });

  const [mode, setMode] = useState<ExploreMode>('map');
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedPriceSort, setSelectedPriceSort] = useState<PriceSort>('none');
  const [selectedVehicleTypes, setSelectedVehicleTypes] = useState<VehicleType[]>([]);
  const [isVehicleTypeMenuOpen, setIsVehicleTypeMenuOpen] = useState(false);
  const [hasInteractedWithMap, setHasInteractedWithMap] = useState(false);
  const activeSearchQueryRef = useRef<string | null>(null);

  const {
    mapRef,
    parkingSpots,
    selectedParking,
    selectedParkingId,
    setSelectedParkingId,
    isLoadingSpots,
    markerPoints,
    userPoint,
    scheduleProjectedPointsUpdate,
    handleRegionChangeComplete,
    recenterMap,
  } = useExploreMapState(location, {
    autoCenterEnabled: !hasInteractedWithMap,
    hasResolvedInitialLocation: hasCheckedPermission,
  });
  const initialMapRegion = location ? regionFromCoordinate(location) : INITIAL_REGION;

  const listItems = useMemo(
    () =>
      buildExploreListItems(parkingSpots, searchQuery, selectedPriceSort, location ?? undefined),
    [location, parkingSpots, searchQuery, selectedPriceSort],
  );

  const vehicleTypeLabel = getVehicleTypeButtonLabel(selectedVehicleTypes);
  const priceButtonLabel = getPriceButtonLabel(selectedPriceSort);
  const priceSortIconName =
    selectedPriceSort === 'lowToHigh'
      ? 'arrow-up'
      : selectedPriceSort === 'highToLow'
        ? 'arrow-down'
        : 'dollar-sign';

  const switchToListMode = () => {
    setIsVehicleTypeMenuOpen(false);
    setMode('list');
  };

  const switchToMapMode = () => {
    setIsVehicleTypeMenuOpen(false);
    setMode('map');
  };

  const handleSearchFocus = useCallback(() => {
    setHasInteractedWithMap(true);
  }, []);

  const handleSearchSubmit = useCallback(
    async (submittedQuery?: string) => {
      const query = (submittedQuery ?? searchQuery).trim();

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

        const targetRegion = regionFromCoordinate(targetCoordinate);
        setSelectedParkingId(null);
        mapRef.current?.animateToRegion(targetRegion, 350);
        handleRegionChangeComplete(targetRegion);
      } catch {
        // A failed geocode should not block the search filter or keyboard dismissal.
      } finally {
        activeSearchQueryRef.current = null;
        Keyboard.dismiss();
      }
    },
    [handleRegionChangeComplete, mapRef, searchQuery, setSelectedParkingId],
  );

  const handleSearchInputSubmit = (
    event: NativeSyntheticEvent<TextInputSubmitEditingEventData>,
  ) => {
    void handleSearchSubmit(event.nativeEvent.text);
  };

  const handleMarkerPress = (spot: ExploreParkingItem) => {
    setSelectedParkingId(spot.id);
    mapRef.current?.animateToRegion(regionFromParking(spot), 250);
  };

  const handleMapPress = () => {
    setSelectedParkingId(null);
  };

  const onRegionChangeComplete = (region: Region) => {
    handleRegionChangeComplete(region);
  };

  const toggleVehicleType = (vehicleType: VehicleType) => {
    setSelectedVehicleTypes((prev) => {
      if (prev.includes(vehicleType)) {
        return prev.filter((type) => type !== vehicleType);
      }

      return [...prev, vehicleType];
    });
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

  return (
    <SafeAreaView
      testID="explore-screen"
      className="flex-1"
      style={{ backgroundColor: ParklyTheme.exploreBackground }}
      edges={['top']}
    >
      <StatusBar style="light" />

      {mode === 'map' ? (
        <View
          testID="explore-map-mode"
          className="relative flex-1 overflow-hidden"
          style={{ backgroundColor: ParklyTheme.exploreMapBackground }}
        >
          {hasCheckedPermission ? (
            <MapView
              ref={mapRef}
              testID="explore-map-view"
              style={{ flex: 1 }}
              initialRegion={initialMapRegion}
              showsCompass={false}
              toolbarEnabled={false}
              rotateEnabled={false}
              pitchEnabled={false}
              userInterfaceStyle={dark ? 'dark' : 'light'}
              onMapReady={scheduleProjectedPointsUpdate}
              onRegionChange={scheduleProjectedPointsUpdate}
              onRegionChangeComplete={onRegionChangeComplete}
              onLayout={scheduleProjectedPointsUpdate}
              onPanDrag={() => setHasInteractedWithMap(true)}
              onPress={handleMapPress}
            />
          ) : (
            <View testID="explore-map-initializing" className="flex-1" />
          )}

          <View className="absolute inset-0" pointerEvents="box-none">
            {parkingSpots.map((spot) => {
              const point = markerPoints[spot.id];
              if (!point) {
                return null;
              }

              const isActive = selectedParkingId === spot.id;
              return (
                <Pressable
                  key={spot.id}
                  testID={`explore-marker-${spot.id}`}
                  className="absolute"
                  style={{
                    left: point.x,
                    top: point.y,
                    transform: [
                      { translateX: isActive ? -39 : -30 },
                      { translateY: isActive ? -58 : -47 },
                    ],
                  }}
                  onPress={() => handleMarkerPress(spot)}
                >
                  <PriceMarkerBubble price={spot.priceFrom} active={isActive} />
                </Pressable>
              );
            })}

            {location && (
              <View
                className="absolute size-12 items-center justify-center rounded-full bg-[#3B82F6]/95"
                style={{
                  left: userPoint?.x ? userPoint.x - 24 : 0,
                  top: userPoint?.y ? userPoint.y - 24 : 0,
                }}
              >
                <View className="size-4 rounded-full bg-white/85" />
              </View>
            )}
          </View>

          {!!selectedParking && (
            <ExploreSelectedParkingCard
              onPress={() => openParkingDetails(selectedParking)}
              testID="explore-selected-parking-card"
              spot={selectedParking}
              width={previewCardWidth}
            />
          )}

          <ExploreTopControls
            searchQuery={searchQuery}
            onSearchFocus={handleSearchFocus}
            onSearchQueryChange={setSearchQuery}
            onSearchSubmit={handleSearchSubmit}
            isVehicleTypeMenuOpen={isVehicleTypeMenuOpen}
            selectedVehicleTypes={selectedVehicleTypes}
            onToggleVehicleTypeMenu={toggleVehicleTypeMenu}
            onToggleVehicleType={toggleVehicleType}
          />

          {!hasCheckedPermission ? (
            <ExploreLoadingIndicator label="Finding your location..." />
          ) : isLoadingSpots ? (
            <ExploreLoadingIndicator />
          ) : null}

          <ExploreActionButtons onListPress={switchToListMode} onRecenterPress={recenterMap} />
        </View>
      ) : (
        <View testID="explore-list-mode" className="flex-1 px-4 pb-2 pt-2">
          <View className="flex-row items-center justify-between">
            <Text
              testID="explore-title"
              className="text-[30px] font-semibold text-parkly-text-primary"
            >
              Explore
            </Text>

            <Pressable
              testID="explore-map-mode-button"
              className="h-10 flex-row items-center rounded-full px-4"
              style={{ backgroundColor: ParklyTheme.accent }}
              onPress={switchToMapMode}
            >
              <Feather name="map" size={16} color={ParklyTheme.accentText} />
              <Text
                className="ml-2 text-[14px] font-semibold"
                style={{ color: ParklyTheme.accentText }}
              >
                Map
              </Text>
            </Pressable>
          </View>

          <View
            className="mt-4 flex-row items-center rounded-full border px-4"
            style={{
              backgroundColor: ParklyTheme.inputBackground,
              borderColor: ParklyTheme.inputBorder,
              minHeight: 50,
            }}
          >
            <Feather name="search" size={20} color={ParklyTheme.textSecondary} />
            <TextInput
              testID="explore-search-input"
              value={searchQuery}
              onChangeText={setSearchQuery}
              onFocus={handleSearchFocus}
              onSubmitEditing={handleSearchInputSubmit}
              className="ml-3 flex-1 py-3 text-[15px]"
              style={{ color: ParklyTheme.textPrimary }}
              placeholder="Search by name, address, or city"
              placeholderTextColor={ParklyTheme.textSecondary}
              autoCapitalize="none"
              autoCorrect={false}
              returnKeyType="search"
            />
            <View className="ml-2">
              <Feather name="sliders" size={18} color={ParklyTheme.textSecondary} />
            </View>
          </View>

          <View className="mt-3 flex-row">
            {!isHttpParkingMode && (
              <Pressable
                testID="explore-vehicle-type-button"
                className="h-9 flex-row items-center rounded-full px-4"
                style={{ backgroundColor: ParklyTheme.floatingSurfaceStrong }}
                onPress={toggleVehicleTypeMenu}
              >
                <Text className="text-[14px] font-medium text-parkly-text-primary">
                  {vehicleTypeLabel}
                </Text>
                <Feather
                  name={isVehicleTypeMenuOpen ? 'chevron-up' : 'chevron-down'}
                  size={14}
                  color={ParklyTheme.textPrimary}
                  style={{ marginLeft: 6 }}
                />
              </Pressable>
            )}

            <Pressable
              testID="explore-price-filter-button"
              className="ml-2 h-9 flex-row items-center rounded-full px-4"
              style={{ backgroundColor: ParklyTheme.floatingSurfaceStrong }}
              onPress={handlePriceSortPress}
            >
              <Text
                testID="explore-price-sort-label"
                className="text-[14px] font-medium text-parkly-text-primary"
              >
                {priceButtonLabel}
              </Text>
              <Feather
                name={priceSortIconName}
                size={14}
                color={ParklyTheme.textPrimary}
                style={{ marginLeft: 6 }}
              />
            </Pressable>
          </View>

          {!isHttpParkingMode && isVehicleTypeMenuOpen && (
            <View
              testID="explore-vehicle-type-menu"
              className="mt-2 w-[170px] overflow-hidden rounded-xl border"
              style={{
                borderColor: ParklyTheme.floatingSurfaceBorder,
                backgroundColor: `${ParklyTheme.floatingSurfaceStrong}F2`,
              }}
            >
              {VEHICLE_TYPES.map((vehicleType, index) => (
                <Pressable
                  key={vehicleType}
                  testID={`explore-vehicle-type-option-${vehicleType.toLowerCase()}`}
                  className="h-12 justify-center px-4"
                  onPress={() => toggleVehicleType(vehicleType)}
                  style={{
                    borderBottomWidth: index === VEHICLE_TYPES.length - 1 ? 0 : 1,
                    borderBottomColor: ParklyTheme.floatingSurfaceBorder,
                    backgroundColor: selectedVehicleTypes.includes(vehicleType)
                      ? '#082614'
                      : 'transparent',
                  }}
                >
                  <Text className="text-[18px] text-parkly-text-primary">{vehicleType}</Text>
                </Pressable>
              ))}
            </View>
          )}

          <ScrollView
            testID="explore-list-scroll"
            className="mt-4 flex-1"
            showsVerticalScrollIndicator={false}
            contentContainerStyle={{ paddingBottom: 28 }}
          >
            {listItems.map((item) => (
              <ExploreParkingListCard
                key={item.spot.id}
                onPress={() => openParkingDetails(item.spot)}
                testID={`explore-list-card-${item.spot.id}`}
                distanceMiles={item.distanceMiles}
                spot={item.spot}
              />
            ))}

            {!isLoadingSpots && listItems.length === 0 && (
              <View
                testID="explore-empty-state"
                className="rounded-2xl border px-5 py-7"
                style={{
                  borderColor: ParklyTheme.inputBorder,
                  backgroundColor: ParklyTheme.inputBackground,
                }}
              >
                <Text className="text-center text-[15px] text-parkly-text-secondary">
                  No parking spots match the current filters.
                </Text>
              </View>
            )}
          </ScrollView>

          {isLoadingSpots && <ExploreLoadingIndicator />}
        </View>
      )}
    </SafeAreaView>
  );
}
