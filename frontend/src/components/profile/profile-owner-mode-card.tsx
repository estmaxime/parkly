import { MaterialCommunityIcons } from '@expo/vector-icons';
import { Switch, Text, TouchableOpacity, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

type ProfileOwnerModeCardProps = {
  canUseOwnerMode: boolean;
  isTablet?: boolean;
  isOwnerModeEnabled: boolean;
  isUpdating?: boolean;
  onValueChange: (value: boolean) => void;
};

export function ProfileOwnerModeCard({
  canUseOwnerMode,
  isTablet = false,
  isOwnerModeEnabled,
  isUpdating = false,
  onValueChange,
}: ProfileOwnerModeCardProps) {
  const { theme } = useParklyTheme();

  return (
    <View
      className="rounded-[12px] border"
      style={{
        backgroundColor: theme.surface,
        borderColor: theme.surfaceBorder,
        marginBottom: isTablet ? 32 : 28,
        paddingHorizontal: isTablet ? 24 : 20,
        paddingVertical: isTablet ? 24 : 21,
        shadowColor: '#000000',
        shadowOffset: { width: 0, height: 10 },
        shadowOpacity: 0.12,
        shadowRadius: 14,
        elevation: 6,
      }}
    >
      <View className="flex-row items-center justify-between">
        <View
          testID="profile-owner-mode-content"
          className="mr-4 flex-row items-center"
          style={{ flex: 1, minWidth: 0 }}
        >
          <View
            className="mr-3 items-center justify-center rounded-full"
            style={{
              width: isTablet ? 48 : 40,
              height: isTablet ? 48 : 40,
              backgroundColor: canUseOwnerMode ? theme.floatingSurface : theme.inputBackground,
            }}
          >
            <MaterialCommunityIcons
              name={isOwnerModeEnabled ? 'steering' : 'garage-open-variant'}
              size={isTablet ? 20 : 18}
              color={canUseOwnerMode ? theme.accent : theme.textMuted}
            />
          </View>
          <View className="flex-1" style={{ minWidth: 0 }}>
            <Text
              className="font-bold"
              style={{
                color: theme.textPrimary,
                fontSize: isTablet ? 18 : 16,
                lineHeight: isTablet ? 24 : 22,
              }}
            >
              {isOwnerModeEnabled ? 'Driver Mode' : 'Owner Mode'}
            </Text>
            <Text
              className="mt-0.5"
              style={{
                color: theme.textSecondary,
                fontSize: isTablet ? 13 : 12,
                lineHeight: isTablet ? 18 : 16,
              }}
            >
              {canUseOwnerMode
                ? isOwnerModeEnabled
                  ? 'Browse and book parking spots'
                  : 'Manage your listed spots'
                : 'List a spot first to unlock owner tools'}
            </Text>
          </View>
        </View>

        <TouchableOpacity
          testID="profile-owner-mode-switch-hitbox"
          accessibilityRole="button"
          accessibilityState={{ disabled: !canUseOwnerMode || isUpdating }}
          activeOpacity={0.82}
          disabled={!canUseOwnerMode || isUpdating}
          hitSlop={8}
          onPress={() => onValueChange(!isOwnerModeEnabled)}
        >
          <View pointerEvents="none">
            <Switch
              testID="profile-owner-mode-switch"
              disabled={!canUseOwnerMode || isUpdating}
              value={canUseOwnerMode ? isOwnerModeEnabled : false}
              onValueChange={onValueChange}
              trackColor={{
                false: theme.switchTrackOff,
                true: theme.switchTrackOn,
              }}
              thumbColor={theme.textPrimary}
            />
          </View>
        </TouchableOpacity>
      </View>
    </View>
  );
}
