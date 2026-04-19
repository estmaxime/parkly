import { Feather, MaterialCommunityIcons } from '@expo/vector-icons';
import { Pressable, Text } from 'react-native';

import { ParklyTheme } from '@/constants/theme';

type ExploreActionButtonsProps = {
  isTablet?: boolean;
  onListPress: () => void;
  onRecenterPress: () => void;
};

export function ExploreActionButtons({
  isTablet = false,
  onListPress,
  onRecenterPress,
}: ExploreActionButtonsProps) {
  return (
    <>
      <Pressable
        testID="explore-recenter-button"
        className="absolute items-center justify-center rounded-full"
        style={{
          bottom: isTablet ? 32 : 24,
          left: isTablet ? 24 : 24,
          backgroundColor: ParklyTheme.recenterButtonBackground,
          width: isTablet ? 56 : 48,
          height: isTablet ? 56 : 48,
          shadowColor: '#000000',
          shadowOffset: { width: 0, height: 10 },
          shadowOpacity: 0.25,
          shadowRadius: 14,
          elevation: 7,
        }}
        onPress={onRecenterPress}
      >
        <MaterialCommunityIcons
          name="crosshairs-gps"
          size={22}
          color={ParklyTheme.recenterButtonIcon}
        />
      </Pressable>

      <Pressable
        testID="explore-list-mode-button"
        className="absolute flex-row items-center rounded-full"
        style={{
          bottom: isTablet ? 32 : 28,
          right: isTablet ? 24 : 16,
          backgroundColor: ParklyTheme.accent,
          minHeight: isTablet ? 56 : 48,
          paddingHorizontal: isTablet ? 24 : 20,
          shadowColor: '#000000',
          shadowOffset: { width: 0, height: 10 },
          shadowOpacity: 0.22,
          shadowRadius: 12,
          elevation: 7,
        }}
        onPress={onListPress}
      >
        <Feather name="list" size={isTablet ? 22 : 20} color={ParklyTheme.accentText} />
        <Text
          className="ml-2 font-bold"
          style={{
            color: ParklyTheme.accentText,
            fontSize: isTablet ? 17 : 16,
          }}
        >
          List
        </Text>
      </Pressable>
    </>
  );
}
