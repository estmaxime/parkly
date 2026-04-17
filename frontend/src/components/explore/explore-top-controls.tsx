import { Feather } from '@expo/vector-icons';
import type {
  NativeSyntheticEvent,
  TextInputEndEditingEventData,
  TextInputSubmitEditingEventData,
} from 'react-native';
import { Pressable, Text, TextInput, View } from 'react-native';

import { ParklyTheme } from '@/constants/theme';
import { getVehicleTypeButtonLabel, VEHICLE_TYPES, type VehicleType } from '@/utils/explore';

export type { VehicleType };

type ExploreTopControlsProps = {
  searchQuery: string;
  onSearchFocus: () => void;
  onSearchQueryChange: (value: string) => void;
  onSearchSubmit: (submittedQuery?: string) => void;
  isVehicleTypeMenuOpen: boolean;
  selectedVehicleTypes: VehicleType[];
  onToggleVehicleTypeMenu: () => void;
  onToggleVehicleType: (vehicleType: VehicleType) => void;
};

export function ExploreTopControls({
  searchQuery,
  onSearchFocus,
  onSearchQueryChange,
  onSearchSubmit,
  isVehicleTypeMenuOpen,
  selectedVehicleTypes,
  onToggleVehicleTypeMenu,
  onToggleVehicleType,
}: ExploreTopControlsProps) {
  const buttonLabel = getVehicleTypeButtonLabel(selectedVehicleTypes);
  const handleSearchSubmit = (
    event:
      | NativeSyntheticEvent<TextInputSubmitEditingEventData>
      | NativeSyntheticEvent<TextInputEndEditingEventData>,
  ) => {
    onSearchSubmit(event.nativeEvent.text);
  };

  return (
    <View className="absolute left-0 right-0 top-0 px-4 pb-4 pt-3">
      <View
        className="h-12 flex-row items-center rounded-full border px-4"
        style={{
          shadowColor: '#000000',
          shadowOffset: { width: 0, height: 8 },
          shadowOpacity: 0.2,
          shadowRadius: 14,
          elevation: 6,
          backgroundColor: `${ParklyTheme.floatingSurface}E6`,
          borderColor: `${ParklyTheme.textPrimary}1A`,
        }}
      >
        <Feather name="search" size={20} color={ParklyTheme.textSecondary} />
        <TextInput
          testID="explore-header-search-input"
          className="ml-3 flex-1 text-[15px] text-white"
          style={{ color: ParklyTheme.textPrimary }}
          value={searchQuery}
          onFocus={onSearchFocus}
          onChangeText={onSearchQueryChange}
          onSubmitEditing={handleSearchSubmit}
          onEndEditing={handleSearchSubmit}
          placeholder="Search by name, address, or city"
          placeholderTextColor={ParklyTheme.textSecondary}
          autoCapitalize="none"
          autoCorrect={false}
          returnKeyType="search"
        />
      </View>

      <View className="mt-4 self-start">
        <Pressable
          testID="explore-vehicle-type-button"
          className="h-9 w-[170px] flex-row items-center justify-between rounded-full px-[18px]"
          style={{ backgroundColor: ParklyTheme.floatingSurfaceStrong }}
          onPress={onToggleVehicleTypeMenu}
        >
          <Text className="text-[14px] font-medium text-white">{buttonLabel}</Text>
          <Feather
            name={isVehicleTypeMenuOpen ? 'chevron-up' : 'chevron-down'}
            size={14}
            color={ParklyTheme.textPrimary}
            style={{ marginLeft: 6 }}
          />
        </Pressable>

        {isVehicleTypeMenuOpen && (
          <View
            testID="explore-vehicle-type-menu"
            className="mt-2 w-[170px] overflow-hidden rounded-xl border"
            style={{
              shadowColor: '#000000',
              shadowOffset: { width: 0, height: 10 },
              shadowOpacity: 0.25,
              shadowRadius: 16,
              elevation: 8,
              borderColor: ParklyTheme.floatingSurfaceBorder,
              backgroundColor: `${ParklyTheme.floatingSurfaceStrong}F2`,
            }}
          >
            {VEHICLE_TYPES.map((vehicleType, index) => (
              <Pressable
                key={vehicleType}
                testID={`explore-vehicle-type-option-${vehicleType.toLowerCase()}`}
                className="h-12 justify-center px-4"
                onPress={() => onToggleVehicleType(vehicleType)}
                style={{
                  borderBottomWidth: index === VEHICLE_TYPES.length - 1 ? 0 : 1,
                  borderBottomColor: ParklyTheme.floatingSurfaceBorder,
                  backgroundColor: selectedVehicleTypes.includes(vehicleType)
                    ? '#082614'
                    : 'transparent',
                }}
              >
                <Text className="text-[18px] text-white">{vehicleType}</Text>
              </Pressable>
            ))}
          </View>
        )}
      </View>
    </View>
  );
}
