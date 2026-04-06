import { Feather } from '@expo/vector-icons';
import { useTheme } from '@react-navigation/native';
import { StatusBar } from 'expo-status-bar';
import { useMemo, useState } from 'react';
import { Keyboard, Pressable, ScrollView, Text, TextInput, View } from 'react-native';
import MapView, { type Region } from 'react-native-maps';
import { SafeAreaView } from 'react-native-safe-area-context';

import { ExploreActionButtons } from '@/components/explore/explore-action-buttons';
import { ExploreLoadingIndicator } from '@/components/explore/explore-loading-indicator';
import { ExploreParkingListCard } from '@/components/explore/explore-parking-list-card';
import { ExploreSelectedParkingCard } from '@/components/explore/explore-selected-parking-card';
import { ExploreTopControls } from '@/components/explore/explore-top-controls';
import { PriceMarkerBubble } from '@/components/explore/price-marker-bubble';
import { config } from '@/config/env';
import { INITIAL_REGION } from '@/constants/explore';
import { ParklyTheme } from '@/constants/theme';
import { useDevice } from '@/hooks/use-device';
import { useExploreMapState } from '@/hooks/use-explore-map-state';
import type { ExploreParkingItem } from '@/services/parking';
import {
  buildExploreListItems,
  getPriceButtonLabel,
  getVehicleTypeButtonLabel,
  type PriceSort,
  regionFromParking,
  VEHICLE_TYPES,
  type VehicleType,
} from '@/utils/explore';

type ExploreMode = 'map' | 'list';

const isHttpMode = config.EXPO_PUBLIC_PARKING_MODE === 'http';

export default function ExploreScreen() {
  const { dark } = useTheme();
  const { screenWidth } = useDevice();
  const previewCardWidth = Math.min(screenWidth - 72, 290);

  const [mode, setMode] = useState<ExploreMode>('map');
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedPriceSort, setSelectedPriceSort] = useState<PriceSort>('none');
  const [selectedVehicleTypes, setSelectedVehicleTypes] = useState<VehicleType[]>([]);
  const [isVehicleTypeMenuOpen, setIsVehicleTypeMenuOpen] = useState(false);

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
  } = useExploreMapState();

  const listItems = useMemo(
    () => buildExploreListItems(parkingSpots, searchQuery, selectedPriceSort),
    [parkingSpots, searchQuery, selectedPriceSort],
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
          <MapView
            ref={mapRef}
            style={{ flex: 1 }}
            initialRegion={INITIAL_REGION}
            showsCompass={false}
            toolbarEnabled={false}
            rotateEnabled={false}
            pitchEnabled={false}
            userInterfaceStyle={dark ? 'dark' : 'light'}
            onMapReady={scheduleProjectedPointsUpdate}
            onRegionChange={scheduleProjectedPointsUpdate}
            onRegionChangeComplete={onRegionChangeComplete}
            onLayout={scheduleProjectedPointsUpdate}
            onPress={handleMapPress}
          />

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

            {!!userPoint && (
              <View
                className="absolute size-12 items-center justify-center rounded-full bg-[#3B82F6]/95"
                style={{
                  left: userPoint.x - 24,
                  top: userPoint.y - 24,
                }}
              >
                <View className="size-4 rounded-full bg-white/85" />
              </View>
            )}
          </View>

          {!!selectedParking && (
            <ExploreSelectedParkingCard
              testID="explore-selected-parking-card"
              spot={selectedParking}
              width={previewCardWidth}
            />
          )}

          <ExploreTopControls
            isVehicleTypeMenuOpen={isVehicleTypeMenuOpen}
            selectedVehicleTypes={selectedVehicleTypes}
            onToggleVehicleTypeMenu={toggleVehicleTypeMenu}
            onToggleVehicleType={toggleVehicleType}
          />

          {isLoadingSpots && <ExploreLoadingIndicator />}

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
              className="ml-3 flex-1 py-3 text-[15px]"
              style={{ color: ParklyTheme.textPrimary }}
              placeholder="Search by name or address"
              placeholderTextColor={ParklyTheme.textSecondary}
              autoCapitalize="none"
              autoCorrect={false}
              returnKeyType="search"
              onSubmitEditing={() => Keyboard.dismiss()}
            />
            <View className="ml-2">
              <Feather name="sliders" size={18} color={ParklyTheme.textSecondary} />
            </View>
          </View>

          <View className="mt-3 flex-row">
            {!isHttpMode && (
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

          {!isHttpMode && isVehicleTypeMenuOpen && (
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
