import { Feather } from '@expo/vector-icons';
import type { NativeSyntheticEvent, TextInputSubmitEditingEventData } from 'react-native';
import { Pressable, Text, TextInput, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { getVehicleTypeButtonLabel, VEHICLE_TYPES, type VehicleType } from '@/utils/explore';

export type { VehicleType };

type ExploreTopControlsProps = {
  isVehicleTypeMenuOpen: boolean;
  isTablet?: boolean;
  onSearchFocus: () => void;
  onSearchQueryChange: (value: string) => void;
  onSearchSubmit: (submittedQuery?: string) => void;
  onToggleVehicleTypeMenu: () => void;
  onToggleVehicleType: (vehicleType: VehicleType) => void;
  searchQuery: string;
  selectedVehicleType: VehicleType | null;
};

export function ExploreTopControls({
  isVehicleTypeMenuOpen,
  isTablet = false,
  onSearchFocus,
  onSearchQueryChange,
  onSearchSubmit,
  onToggleVehicleTypeMenu,
  onToggleVehicleType,
  searchQuery,
  selectedVehicleType,
}: ExploreTopControlsProps) {
  const { theme } = useParklyTheme();
  const buttonLabel = getVehicleTypeButtonLabel(selectedVehicleType);

  const handleSearchSubmit = (event: NativeSyntheticEvent<TextInputSubmitEditingEventData>) => {
    onSearchSubmit(event.nativeEvent.text);
  };

  return (
    <View>
      <View
        className="flex-row items-center rounded-full border px-4"
        style={{
          minHeight: isTablet ? 56 : 48,
          shadowColor: '#000000',
          shadowOffset: { width: 0, height: 8 },
          shadowOpacity: 0.2,
          shadowRadius: 14,
          elevation: 6,
          backgroundColor: `${theme.floatingSurface}E6`,
          borderColor: theme.floatingSurfaceBorder,
        }}
      >
        <Feather name="search" size={20} color={theme.textSecondary} />
        <TextInput
          testID="explore-header-search-input"
          className="ml-3 flex-1"
          style={{
            color: theme.textPrimary,
            fontSize: isTablet ? 16 : 15,
            lineHeight: isTablet ? 22 : 20,
          }}
          value={searchQuery}
          onFocus={onSearchFocus}
          onChangeText={onSearchQueryChange}
          onSubmitEditing={handleSearchSubmit}
          placeholder="Search by name, address, or city"
          placeholderTextColor={theme.textSecondary}
          autoCapitalize="none"
          autoCorrect={false}
          returnKeyType="search"
        />
      </View>

      <View className="mt-4 self-start">
        <Pressable
          testID="explore-vehicle-type-button"
          onPress={onToggleVehicleTypeMenu}
          style={({ pressed }) => ({
            opacity: pressed ? 0.78 : 1,
          })}
        >
          <View
            className="flex-row items-center justify-between rounded-full px-[18px]"
            style={{
              backgroundColor: theme.floatingSurfaceStrong,
              minHeight: isTablet ? 42 : 36,
              minWidth: isTablet ? 188 : 170,
            }}
          >
            <Text
              className="font-medium"
              style={{
                color: theme.textPrimary,
                fontSize: isTablet ? 15 : 14,
              }}
            >
              {buttonLabel}
            </Text>
            <Feather
              name={isVehicleTypeMenuOpen ? 'chevron-up' : 'chevron-down'}
              size={14}
              color={theme.textPrimary}
              style={{ marginLeft: 6 }}
            />
          </View>
        </Pressable>

        {isVehicleTypeMenuOpen && (
          <View
            testID="explore-vehicle-type-menu"
            className="mt-2 overflow-hidden rounded-xl border"
            style={{
              shadowColor: '#000000',
              shadowOffset: { width: 0, height: 10 },
              shadowOpacity: 0.25,
              shadowRadius: 16,
              elevation: 8,
              borderColor: theme.floatingSurfaceBorder,
              backgroundColor: `${theme.floatingSurfaceStrong}F2`,
              minWidth: isTablet ? 188 : 170,
            }}
          >
            {VEHICLE_TYPES.map((vehicleType, index) => (
              <Pressable
                key={vehicleType}
                testID={`explore-vehicle-type-option-${vehicleType.toLowerCase()}`}
                className="justify-center px-4"
                onPress={() => onToggleVehicleType(vehicleType)}
                style={{
                  minHeight: isTablet ? 48 : 44,
                  borderBottomWidth: index === VEHICLE_TYPES.length - 1 ? 0 : 1,
                  borderBottomColor: theme.floatingSurfaceBorder,
                  backgroundColor:
                    selectedVehicleType === vehicleType
                      ? theme.menuSelectedBackground
                      : 'transparent',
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
    </View>
  );
}
