import { Feather, MaterialCommunityIcons } from '@expo/vector-icons';
import { Pressable, Text } from 'react-native';

import { ParklyTheme } from '@/constants/theme';

type ExploreActionButtonsProps = {
  onListPress: () => void;
  onRecenterPress: () => void;
};

export function ExploreActionButtons({ onListPress, onRecenterPress }: ExploreActionButtonsProps) {
  return (
    <>
      <Pressable
        testID="explore-recenter-button"
        className="absolute bottom-6 left-6 size-12 items-center justify-center rounded-full bg-[#183627]/90"
        style={{
          shadowColor: '#000000',
          shadowOffset: { width: 0, height: 10 },
          shadowOpacity: 0.25,
          shadowRadius: 14,
          elevation: 7,
        }}
        onPress={onRecenterPress}
      >
        <MaterialCommunityIcons name="crosshairs-gps" size={22} color="#E5E7EB" />
      </Pressable>

      <Pressable
        testID="explore-list-mode-button"
        className="absolute bottom-7 right-4 h-12 flex-row items-center rounded-full bg-parkly-accent px-[20px]"
        style={{
          shadowColor: '#000000',
          shadowOffset: { width: 0, height: 10 },
          shadowOpacity: 0.22,
          shadowRadius: 12,
          elevation: 7,
        }}
        onPress={onListPress}
      >
        <Feather name="list" size={20} color={ParklyTheme.accentText} />
        <Text className="ml-2 text-[16px] font-bold text-parkly-accent-text">List</Text>
      </Pressable>
    </>
  );
}
