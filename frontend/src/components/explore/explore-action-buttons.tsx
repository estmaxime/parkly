import { Feather, MaterialCommunityIcons } from '@expo/vector-icons';
import { ActivityIndicator, Pressable, Text } from 'react-native';

import { ParklyTheme } from '@/constants/theme';

type ExploreActionButtonsProps = {
  hasMoreSpots?: boolean;
  isLoadingMoreSpots?: boolean;
  isTablet?: boolean;
  onListPress: () => void;
  onLoadMorePress?: () => void;
  onRecenterPress: () => void;
};

export function ExploreActionButtons({
  hasMoreSpots = false,
  isLoadingMoreSpots = false,
  isTablet = false,
  onListPress,
  onLoadMorePress,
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

      {hasMoreSpots && onLoadMorePress ? (
        <Pressable
          testID="explore-map-load-more-button"
          accessibilityRole="button"
          accessibilityLabel="Load more parking spots"
          className="absolute flex-row items-center rounded-full"
          disabled={isLoadingMoreSpots}
          style={({ pressed }) => ({
            alignSelf: 'center',
            bottom: isTablet ? 36 : 32,
            left: '50%',
            transform: [{ translateX: isTablet ? -86 : -76 }],
            backgroundColor: ParklyTheme.floatingSurfaceStrong,
            minHeight: isTablet ? 48 : 42,
            minWidth: isTablet ? 172 : 152,
            opacity: pressed || isLoadingMoreSpots ? 0.72 : 1,
            paddingHorizontal: isTablet ? 18 : 16,
            shadowColor: '#000000',
            shadowOffset: { width: 0, height: 10 },
            shadowOpacity: 0.22,
            shadowRadius: 12,
            elevation: 7,
          })}
          onPress={onLoadMorePress}
        >
          {isLoadingMoreSpots ? (
            <ActivityIndicator size="small" color={ParklyTheme.accent} />
          ) : (
            <Feather name="plus-circle" size={isTablet ? 18 : 16} color={ParklyTheme.accent} />
          )}
          <Text
            className="ml-2 font-bold"
            style={{
              color: ParklyTheme.textPrimary,
              fontSize: isTablet ? 14 : 13,
            }}
          >
            {isLoadingMoreSpots ? 'Loading...' : 'Load more'}
          </Text>
        </Pressable>
      ) : null}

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
