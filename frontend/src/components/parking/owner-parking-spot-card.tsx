import { Feather, MaterialCommunityIcons } from '@expo/vector-icons';
import { Image as RNImage, Pressable, Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { OwnerParkingSpot } from '@/services/parking';
import { formatPrice } from '@/utils/explore';

import { ParkingCoverPhotoImage } from './parking-cover-photo-image';

type OwnerParkingSpotCardProps = {
  isTablet?: boolean;
  onManagePress?: (spot: OwnerParkingSpot) => void;
  resolvedPhotoUrl?: string;
  spot: OwnerParkingSpot;
  testID?: string;
  width?: number;
};

export function OwnerParkingSpotCard({
  isTablet = false,
  onManagePress,
  resolvedPhotoUrl,
  spot,
  testID,
  width,
}: OwnerParkingSpotCardProps) {
  const { theme } = useParklyTheme();
  const thumbnailSize = isTablet ? 112 : 92;
  const hasRating = spot.ratingCount > 0;
  const thumbnailBackground =
    theme.navigationMode === 'dark' ? theme.accentText : theme.floatingSurfaceStrong;

  return (
    <View
      testID={testID}
      className="mb-4 overflow-hidden rounded-[12px] border"
      style={{
        backgroundColor: theme.surface,
        borderColor: theme.surfaceBorder,
        width,
      }}
    >
      <View
        className="flex-row items-start"
        style={{
          padding: isTablet ? 14 : 12,
        }}
      >
        <View
          className="items-center justify-center overflow-hidden rounded-[8px] border"
          style={{
            backgroundColor: thumbnailBackground,
            borderColor: theme.textSecondary,
            height: thumbnailSize,
            width: thumbnailSize,
          }}
        >
          {spot.localImage ? (
            <RNImage
              source={spot.localImage}
              style={{ height: thumbnailSize, width: thumbnailSize }}
              resizeMode="cover"
            />
          ) : (resolvedPhotoUrl ?? spot.coverPhotoId) ? (
            <ParkingCoverPhotoImage
              photoId={resolvedPhotoUrl ?? spot.coverPhotoId}
              style={{ height: thumbnailSize, width: thumbnailSize }}
            />
          ) : (
            <Feather name="image" size={isTablet ? 27 : 24} color={theme.textSecondary} />
          )}
        </View>

        <View className="min-w-0 flex-1" style={{ marginLeft: isTablet ? 14 : 12 }}>
          <Text
            numberOfLines={1}
            className="font-bold"
            style={{
              color: theme.textPrimary,
              fontSize: isTablet ? 18 : 16,
              lineHeight: isTablet ? 25 : 24,
            }}
          >
            {spot.title}
          </Text>

          <Text
            numberOfLines={1}
            className="mt-0.5"
            style={{
              color: theme.textSecondary,
              fontSize: isTablet ? 13 : 12,
              lineHeight: isTablet ? 18 : 16,
            }}
          >
            {spot.addressShort}
          </Text>

          <View className="mt-1 flex-row items-center">
            <Text
              className="font-bold"
              style={{
                color: theme.textPrimary,
                fontSize: isTablet ? 15 : 14,
                lineHeight: isTablet ? 22 : 20,
              }}
            >
              {formatPrice(spot.priceFrom)}
              <Text
                className="font-normal"
                style={{
                  color: theme.textSecondary,
                  fontSize: isTablet ? 14 : 13,
                }}
              >
                /hr
              </Text>
            </Text>

            <View className="ml-3 flex-row items-center">
              <MaterialCommunityIcons name="star" size={13} color={theme.accent} />
              <Text
                className="ml-1 font-bold"
                style={{
                  color: theme.textPrimary,
                  fontSize: isTablet ? 13 : 12,
                  lineHeight: isTablet ? 18 : 16,
                }}
              >
                {hasRating ? spot.ratingAvg.toFixed(1) : 'New'}
              </Text>
              {hasRating ? (
                <Text
                  className="ml-1"
                  style={{
                    color: theme.textSecondary,
                    fontSize: isTablet ? 13 : 12,
                    lineHeight: isTablet ? 18 : 16,
                  }}
                >
                  ({spot.ratingCount})
                </Text>
              ) : null}
            </View>
          </View>
        </View>
      </View>

      <View className="items-end" style={{ paddingBottom: 12, paddingHorizontal: 12 }}>
        <Pressable
          testID={testID ? `${testID}-manage-button` : undefined}
          accessibilityRole="button"
          accessibilityLabel={`Manage ${spot.title}`}
          style={({ pressed }) => ({ opacity: pressed ? 0.72 : 1 })}
          onPress={() => onManagePress?.(spot)}
        >
          <View
            style={{
              alignItems: 'center',
              backgroundColor: theme.floatingSurfaceStrong,
              borderColor: theme.accent,
              borderRadius: 8,
              borderWidth: 1,
              justifyContent: 'center',
              paddingHorizontal: 17,
              paddingVertical: 7,
            }}
          >
            <Text
              style={{
                color: theme.accent,
                fontSize: isTablet ? 13 : 12,
                fontWeight: 'bold',
                lineHeight: isTablet ? 18 : 16,
              }}
            >
              Manage
            </Text>
          </View>
        </Pressable>
      </View>
    </View>
  );
}
