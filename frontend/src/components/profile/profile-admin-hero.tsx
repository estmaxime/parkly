import { Image } from 'expo-image';
import { Text, View } from 'react-native';

import adminAvatarImage from '@/assets/images/profile-admin-avatar.jpg';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { ProfileUser } from '@/services/profile';

type ProfileAdminHeroProps = {
  displayName: string;
  isTablet?: boolean;
  memberSinceLabel: string;
  profile: ProfileUser;
};

export function ProfileAdminHero({
  displayName,
  isTablet = false,
  memberSinceLabel,
  profile,
}: ProfileAdminHeroProps) {
  const { theme } = useParklyTheme();
  const avatarFrameSize = isTablet ? 128 : 112;
  const avatarSize = isTablet ? 112 : 96;
  const avatarSource = profile.avatarUrl ? { uri: profile.avatarUrl } : adminAvatarImage;

  return (
    <View
      testID="profile-admin-hero"
      className="items-center"
      style={{
        paddingBottom: isTablet ? 52 : 48,
        paddingTop: isTablet ? 40 : 34,
      }}
    >
      <View
        className="items-center justify-center rounded-full border-[4px] p-1"
        style={{
          width: avatarFrameSize,
          height: avatarFrameSize,
          borderColor: theme.surfaceBorder,
          backgroundColor: theme.surface,
        }}
      >
        <Image
          key={profile.avatarUrl ?? 'default-avatar'}
          source={avatarSource}
          contentFit="cover"
          cachePolicy="none"
          style={{
            width: avatarSize,
            height: avatarSize,
            borderRadius: avatarSize / 2,
          }}
        />
      </View>

      <Text
        testID="profile-name"
        className="font-bold"
        style={{
          color: theme.textPrimary,
          fontSize: isTablet ? 28 : 24,
          lineHeight: isTablet ? 34 : 32,
          marginTop: isTablet ? 28 : 26,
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
              lineHeight: 16,
              paddingHorizontal: isTablet ? 18 : 13,
              paddingVertical: isTablet ? 8 : 5,
            }}
          >
            Admin
          </Text>
        </View>
        <Text
          className="ml-2"
          style={{
            color: theme.textSecondary,
            fontSize: isTablet ? 15 : 14,
            lineHeight: isTablet ? 22 : 20,
          }}
        >
          {memberSinceLabel}
        </Text>
      </View>
    </View>
  );
}
