import { Image } from 'expo-image';
import { Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { ProfileUser } from '@/services/profile';

type ProfileHeroProps = {
  displayName: string;
  isTablet?: boolean;
  memberSinceLabel: string;
  profile: ProfileUser;
  roleChipLabel: string;
};

export function ProfileHero({
  displayName,
  isTablet = false,
  memberSinceLabel,
  profile,
  roleChipLabel,
}: ProfileHeroProps) {
  const { theme } = useParklyTheme();
  const avatarFrameSize = isTablet ? 128 : 112;
  const avatarSize = isTablet ? 112 : 96;
  const initials =
    `${profile.firstname.slice(0, 1)}${profile.lastname.slice(0, 1)}`.trim() ||
    displayName.slice(0, 1);

  return (
    <View className="items-center" style={{ paddingBottom: isTablet ? 36 : 32, paddingTop: 6 }}>
      <View
        className="items-center justify-center rounded-full border-[4px] p-1"
        style={{
          width: avatarFrameSize,
          height: avatarFrameSize,
          borderColor: theme.surfaceBorder,
          backgroundColor: theme.surface,
        }}
      >
        {profile.avatarUrl ? (
          <Image
            source={{ uri: profile.avatarUrl }}
            contentFit="cover"
            style={{
              width: avatarSize,
              height: avatarSize,
              borderRadius: avatarSize / 2,
            }}
          />
        ) : (
          <View
            className="items-center justify-center rounded-full"
            style={{
              width: avatarSize,
              height: avatarSize,
              backgroundColor: theme.floatingSurface,
            }}
          >
            <Text
              className="font-extrabold"
              style={{
                color: theme.textPrimary,
                fontSize: isTablet ? 36 : 32,
                letterSpacing: -1,
              }}
            >
              {initials.toUpperCase()}
            </Text>
          </View>
        )}
      </View>

      <Text
        testID="profile-name"
        className="mt-7 font-bold"
        style={{
          color: theme.textPrimary,
          fontSize: isTablet ? 28 : 24,
          lineHeight: isTablet ? 34 : 30,
        }}
      >
        {displayName}
      </Text>

      <View className="mt-2 flex-row items-center">
        <View
          testID="profile-role-chip"
          className="rounded-full"
          style={{ backgroundColor: theme.accentSoft }}
        >
          <Text
            className="font-bold uppercase tracking-[0.6px]"
            style={{
              color: theme.accent,
              fontSize: isTablet ? 13 : 12,
              paddingHorizontal: isTablet ? 18 : 16,
              paddingVertical: isTablet ? 8 : 6,
            }}
          >
            {roleChipLabel}
          </Text>
        </View>
        <Text
          className="ml-2"
          style={{
            color: theme.textSecondary,
            fontSize: isTablet ? 15 : 14,
          }}
        >
          {memberSinceLabel}
        </Text>
      </View>
    </View>
  );
}
