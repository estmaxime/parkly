import { Feather, MaterialCommunityIcons } from '@expo/vector-icons';
import { ActivityIndicator, Pressable, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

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
  const { theme } = useParklyTheme();

  return (
    <>
      <View
        pointerEvents="box-none"
        style={{
          bottom: isTablet ? 32 : 24,
          left: isTablet ? 24 : 24,
          position: 'absolute',
        }}
      >
        <Pressable
          testID="explore-recenter-button"
          onPress={onRecenterPress}
          style={({ pressed }) => ({
            opacity: pressed ? 0.78 : 1,
          })}
        >
          <View
            className="items-center justify-center rounded-full"
            style={{
              backgroundColor: theme.recenterButtonBackground,
              elevation: 7,
              height: isTablet ? 56 : 48,
              shadowColor: '#000000',
              shadowOffset: { width: 0, height: 10 },
              shadowOpacity: 0.25,
              shadowRadius: 14,
              width: isTablet ? 56 : 48,
            }}
          >
            <MaterialCommunityIcons
              name="crosshairs-gps"
              size={22}
              color={theme.recenterButtonIcon}
            />
          </View>
        </Pressable>
      </View>

      {hasMoreSpots && onLoadMorePress ? (
        <View
          pointerEvents="box-none"
          style={{
            alignSelf: 'center',
            bottom: isTablet ? 36 : 32,
            left: '50%',
            position: 'absolute',
            transform: [{ translateX: isTablet ? -86 : -76 }],
          }}
        >
          <Pressable
            testID="explore-map-load-more-button"
            accessibilityRole="button"
            accessibilityLabel="Load more parking spots"
            disabled={isLoadingMoreSpots}
            onPress={onLoadMorePress}
            style={({ pressed }) => ({
              opacity: pressed || isLoadingMoreSpots ? 0.72 : 1,
            })}
          >
            <View
              className="flex-row items-center rounded-full"
              style={{
                backgroundColor: theme.floatingSurfaceStrong,
                elevation: 7,
                minHeight: isTablet ? 48 : 42,
                minWidth: isTablet ? 172 : 152,
                paddingHorizontal: isTablet ? 18 : 16,
                shadowColor: '#000000',
                shadowOffset: { width: 0, height: 10 },
                shadowOpacity: 0.22,
                shadowRadius: 12,
              }}
            >
              {isLoadingMoreSpots ? (
                <ActivityIndicator size="small" color={theme.accent} />
              ) : (
                <Feather name="plus-circle" size={isTablet ? 18 : 16} color={theme.accent} />
              )}

              <Text
                className="ml-2 font-bold"
                style={{
                  color: theme.textPrimary,
                  fontSize: isTablet ? 14 : 13,
                }}
              >
                {isLoadingMoreSpots ? 'Loading...' : 'Load more'}
              </Text>
            </View>
          </Pressable>
        </View>
      ) : null}

      <View
        pointerEvents="box-none"
        style={{
          bottom: isTablet ? 32 : 28,
          position: 'absolute',
          right: isTablet ? 24 : 16,
        }}
      >
        <Pressable
          testID="explore-list-mode-button"
          onPress={onListPress}
          style={({ pressed }) => ({
            opacity: pressed ? 0.78 : 1,
          })}
        >
          <View
            className="flex-row items-center rounded-full"
            style={{
              backgroundColor: theme.accent,
              elevation: 7,
              minHeight: isTablet ? 56 : 48,
              paddingHorizontal: isTablet ? 24 : 20,
              shadowColor: '#000000',
              shadowOffset: { width: 0, height: 10 },
              shadowOpacity: 0.22,
              shadowRadius: 12,
            }}
          >
            <Feather name="list" size={isTablet ? 22 : 20} color={theme.accentText} />

            <Text
              className="ml-2 font-bold"
              style={{
                color: theme.accentText,
                fontSize: isTablet ? 17 : 16,
              }}
            >
              List
            </Text>
          </View>
        </Pressable>
      </View>
    </>
  );
}
