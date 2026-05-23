import { Feather, MaterialCommunityIcons } from '@expo/vector-icons';
import { type Href, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useEffect, useRef, useState } from 'react';
import { ActivityIndicator, Pressable, ScrollView, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { ProfileAdminHero } from '@/components/profile/profile-admin-hero';
import { ProfileAppearanceModal } from '@/components/profile/profile-appearance-modal';
import { ProfileErrorBanner } from '@/components/profile/profile-error-banner';
import { ProfileHero } from '@/components/profile/profile-hero';
import { ProfileOwnerModeCard } from '@/components/profile/profile-owner-mode-card';
import { ProfileOwnerModeModal } from '@/components/profile/profile-owner-mode-modal';
import { ProfileSettingRow } from '@/components/profile/profile-setting-row';
import {
  buildFallbackProfile,
  getProfileDisplayName,
  getProfileMemberSinceLabel,
  getProfileRoleChipLabel,
} from '@/constants/profile';
import type { AppearancePreference } from '@/constants/theme';
import { useDevice } from '@/hooks/use-device';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { getUserProfile, type ProfileUser, updateUserProfileRole } from '@/services/profile';
import { useAppDispatch, useAppSelector } from '@/store/hooks';
import { setProfileModePreference, signOut, updateCurrentUser } from '@/store/slices/auth-slice';
import { setAppearancePreference } from '@/store/slices/theme-slice';
import { normalizeError } from '@/utils/error';

export default function ProfileScreen() {
  const router = useRouter();
  const dispatch = useAppDispatch();
  const { appearancePreference, theme } = useParklyTheme();
  const { isTablet, screenWidth } = useDevice();
  const authStatus = useAppSelector((state) => state.auth.status);
  const authError = useAppSelector((state) => state.auth.error);
  const authUser = useAppSelector((state) => state.auth.user);
  const profileModePreference = useAppSelector((state) =>
    authUser?.id ? (state.auth.profileModePreferences[authUser.id] ?? 'driver') : 'driver',
  );

  const [profile, setProfile] = useState<ProfileUser | null>(null);
  const [profileError, setProfileError] = useState<string | null>(null);
  const [isLoadingProfile, setIsLoadingProfile] = useState(true);
  const [isOwnerModeModalVisible, setIsOwnerModeModalVisible] = useState(false);
  const [isUpdatingOwnerMode, setIsUpdatingOwnerMode] = useState(false);
  const [isAppearanceModalVisible, setIsAppearanceModalVisible] = useState(false);
  const retryCounterRef = useRef(0);

  const fallbackProfile = authUser ? buildFallbackProfile(authUser) : null;
  const resolvedProfile = profile ?? fallbackProfile;
  const isAdminProfile = authUser?.role === 'admin';
  const canUseOwnerMode = !isAdminProfile;
  const isOwnerModeEnabled = canUseOwnerMode && profileModePreference === 'owner';
  const memberSinceLabel = resolvedProfile
    ? getProfileMemberSinceLabel(resolvedProfile.createdAt)
    : null;
  const displayName = resolvedProfile ? getProfileDisplayName(resolvedProfile) : '';
  const roleChipLabel = isAdminProfile ? 'Admin' : getProfileRoleChipLabel(isOwnerModeEnabled);
  const isSigningOut = authStatus === 'loading';
  const usesTwoColumnLayout = isTablet && screenWidth >= 960;
  const contentMaxWidth = isTablet ? Math.min(screenWidth - 48, 1100) : undefined;
  const adminContentMaxWidth = isTablet ? Math.min(screenWidth - 48, 480) : undefined;

  useEffect(() => {
    let cancelled = false;

    async function loadProfile(): Promise<void> {
      if (!authUser?.id) {
        setProfile(null);
        setProfileError('Sign in again to view your profile.');
        setIsLoadingProfile(false);
        return;
      }

      setIsLoadingProfile(true);
      setProfileError(null);

      try {
        const nextProfile = await getUserProfile(authUser.id);
        /* istanbul ignore next -- retained for profile load unmount races. */
        if (cancelled) {
          return;
        }

        setProfile(nextProfile);
        dispatch(
          updateCurrentUser({
            avatarUrl: nextProfile.avatarUrl,
            email: nextProfile.email,
            firstname: nextProfile.firstname,
            lastname: nextProfile.lastname,
            role: nextProfile.role,
          }),
        );
      } catch (error) {
        /* istanbul ignore next -- retained for profile load unmount races. */
        if (!cancelled) {
          setProfileError(normalizeError(error).message);
        }
      } finally {
        /* istanbul ignore next -- retained for profile load unmount races. */
        if (!cancelled) {
          setIsLoadingProfile(false);
        }
      }
    }

    void loadProfile();

    return () => {
      cancelled = true;
    };
  }, [authUser?.id, dispatch]);

  useEffect(() => {
    if (!authUser?.id) {
      return;
    }

    setProfile((currentProfile) => {
      if (!currentProfile || currentProfile.id !== authUser.id) {
        return currentProfile;
      }

      if (
        currentProfile.firstname === authUser.firstname &&
        currentProfile.lastname === authUser.lastname &&
        currentProfile.avatarUrl === (authUser.avatarUrl ?? currentProfile.avatarUrl) &&
        currentProfile.role === authUser.role
      ) {
        return currentProfile;
      }

      return {
        ...currentProfile,
        avatarUrl: authUser.avatarUrl ?? currentProfile.avatarUrl,
        firstname: authUser.firstname,
        lastname: authUser.lastname,
        role: authUser.role,
      };
    });
  }, [authUser?.avatarUrl, authUser?.firstname, authUser?.id, authUser?.lastname, authUser?.role]);

  const handleRetryProfileLoad = async (): Promise<void> => {
    /* istanbul ignore next -- the retry action is only rendered for authenticated profiles. */
    if (!authUser?.id) {
      return;
    }

    const requestId = ++retryCounterRef.current;

    setIsLoadingProfile(true);
    setProfileError(null);

    try {
      const nextProfile = await getUserProfile(authUser.id);
      /* istanbul ignore next -- retained for overlapping manual retry races. */
      if (requestId !== retryCounterRef.current) {
        return;
      }
      setProfile(nextProfile);
      dispatch(
        updateCurrentUser({
          avatarUrl: nextProfile.avatarUrl,
          email: nextProfile.email,
          firstname: nextProfile.firstname,
          lastname: nextProfile.lastname,
          role: nextProfile.role,
        }),
      );
    } catch (error) {
      /* istanbul ignore next -- retained for overlapping manual retry races. */
      if (requestId !== retryCounterRef.current) {
        return;
      }
      setProfileError(normalizeError(error).message);
    } finally {
      /* istanbul ignore next -- retained for overlapping manual retry races. */
      if (requestId === retryCounterRef.current) {
        setIsLoadingProfile(false);
      }
    }
  };

  const openPersonalInformationScreen = () => {
    /* istanbul ignore next -- account rows are not rendered until a profile is resolved. */
    if (!resolvedProfile) {
      return;
    }

    router.push('/personal-information' as Href);
  };

  const openNotificationSettingsScreen = () => {
    /* istanbul ignore next -- account rows are not rendered until a profile is resolved. */
    if (!resolvedProfile) {
      return;
    }

    router.push('/notification-settings' as Href);
  };

  const handleSignOut = async (): Promise<void> => {
    await dispatch(signOut());
  };

  const applyProfileMode = async (mode: 'driver' | 'owner'): Promise<void> => {
    /* istanbul ignore next -- owner-mode controls are disabled before these guards can fail. */
    if (!authUser?.id || !resolvedProfile || isUpdatingOwnerMode) {
      return;
    }

    setIsUpdatingOwnerMode(true);
    setProfileError(null);

    try {
      const updatedProfile = await updateUserProfileRole(
        authUser.id,
        { role: mode === 'owner' ? 'parking_owner' : 'normal_user' },
        resolvedProfile,
      );

      setProfile(updatedProfile);
      dispatch(
        updateCurrentUser({
          avatarUrl: updatedProfile.avatarUrl,
          email: updatedProfile.email,
          firstname: updatedProfile.firstname,
          lastname: updatedProfile.lastname,
          role: updatedProfile.role,
        }),
      );
      dispatch(
        setProfileModePreference({
          userId: authUser.id,
          mode,
        }),
      );
    } catch (error) {
      setProfileError(normalizeError(error).message);
    } finally {
      setIsUpdatingOwnerMode(false);
    }
  };

  const handleOwnerModeChange = (nextValue: boolean) => {
    /* istanbul ignore next -- owner-mode switch is disabled or hidden before these guards can fail. */
    if (!authUser?.id || !canUseOwnerMode || isUpdatingOwnerMode) {
      return;
    }

    if (nextValue) {
      setIsOwnerModeModalVisible(true);
      return;
    }

    void applyProfileMode('driver');
  };

  const handleEnableOwnerMode = () => {
    /* istanbul ignore next -- the modal can only be confirmed while owner mode is available. */
    if (!authUser?.id || !canUseOwnerMode || isUpdatingOwnerMode) {
      setIsOwnerModeModalVisible(false);
      return;
    }

    setIsOwnerModeModalVisible(false);
    void applyProfileMode('owner');
  };

  const handleApplyAppearancePreference = (nextPreference: AppearancePreference) => {
    dispatch(setAppearancePreference(nextPreference));
    setIsAppearanceModalVisible(false);
  };

  const settingsSections = (
    <>
      <View style={{ marginBottom: isTablet ? 32 : 24 }}>
        <Text
          className="mb-2 font-bold uppercase tracking-[0.6px]"
          style={{
            color: theme.textSecondary,
            fontSize: isTablet ? 13 : 12,
          }}
        >
          Account Settings
        </Text>

        <View
          className="overflow-hidden rounded-[12px] border"
          style={{
            backgroundColor: theme.surface,
            borderColor: theme.surfaceBorder,
          }}
        >
          <ProfileSettingRow
            testID="profile-personal-info-button"
            title="Personal Information"
            isTablet={isTablet}
            onPress={openPersonalInformationScreen}
            icon={<Feather name="user" size={isTablet ? 19 : 18} color={theme.textSecondary} />}
          />
        </View>
      </View>

      <View style={{ marginBottom: isTablet ? 32 : 24 }}>
        <Text
          className="mb-2 font-bold uppercase tracking-[0.6px]"
          style={{
            color: theme.textSecondary,
            fontSize: isTablet ? 13 : 12,
          }}
        >
          Preferences
        </Text>

        <View
          className="overflow-hidden rounded-[12px] border"
          style={{
            backgroundColor: theme.surface,
            borderColor: theme.surfaceBorder,
          }}
        >
          <ProfileSettingRow
            testID="profile-notifications-button"
            title="Notifications"
            isTablet={isTablet}
            onPress={openNotificationSettingsScreen}
            icon={<Feather name="bell" size={isTablet ? 19 : 18} color={theme.textSecondary} />}
          />
          <ProfileSettingRow
            testID="profile-appearance-button"
            title="Appearance"
            isTablet={isTablet}
            onPress={() => setIsAppearanceModalVisible(true)}
            showTopBorder
            icon={
              <MaterialCommunityIcons
                name="palette-outline"
                size={isTablet ? 20 : 19}
                color={theme.textSecondary}
              />
            }
          />
        </View>
      </View>
    </>
  );

  const signOutButton = (
    <Pressable
      testID="profile-logout-button"
      accessibilityRole="button"
      onPress={() => void handleSignOut()}
      disabled={isSigningOut}
      className="flex-row items-center justify-center rounded-[12px] px-4"
      style={{
        backgroundColor: theme.dangerBackground,
        borderWidth: 1,
        borderColor: theme.dangerBorder,
        height: isAdminProfile ? (isTablet ? 60 : 58) : isTablet ? 56 : 52,
        opacity: isSigningOut ? 0.65 : 1,
      }}
    >
      {isSigningOut ? (
        <ActivityIndicator size="small" color={theme.dangerText} />
      ) : (
        <>
          <Feather
            name="log-out"
            size={isAdminProfile ? (isTablet ? 14 : 12) : isTablet ? 17 : 16}
            color={theme.dangerText}
          />
          <Text
            className="ml-2 font-bold"
            style={{
              color: theme.dangerText,
              fontSize: isTablet ? 17 : 16,
            }}
          >
            Log Out
          </Text>
        </>
      )}
    </Pressable>
  );

  if (isLoadingProfile && !resolvedProfile && !profileError) {
    return (
      <SafeAreaView
        testID="profile-screen"
        className="flex-1 items-center justify-center"
        style={{ backgroundColor: theme.background }}
        edges={['top']}
      >
        <StatusBar style={theme.statusBarStyle} />
        <ActivityIndicator testID="profile-loading-indicator" size="large" color={theme.accent} />
        <Text className="mt-4 text-[14px]" style={{ color: theme.textSecondary }}>
          Loading your profile...
        </Text>
      </SafeAreaView>
    );
  }

  if (!resolvedProfile) {
    return (
      <SafeAreaView
        testID="profile-screen"
        className="flex-1 items-center justify-center px-6"
        style={{ backgroundColor: theme.background }}
        edges={['top']}
      >
        <StatusBar style={theme.statusBarStyle} />
        <Text
          className="text-center text-[18px] font-semibold"
          style={{ color: theme.textPrimary }}
        >
          Profile unavailable
        </Text>
        <Text className="mt-3 text-center text-[14px]" style={{ color: theme.textSecondary }}>
          Sign in again to access your account settings.
        </Text>
      </SafeAreaView>
    );
  }

  if (isAdminProfile) {
    return (
      <SafeAreaView
        testID="profile-screen"
        className="flex-1"
        style={{ backgroundColor: theme.background }}
        edges={['top']}
      >
        <StatusBar style={theme.statusBarStyle} />

        <View className="flex-1">
          <ScrollView
            showsVerticalScrollIndicator={false}
            contentContainerStyle={{
              paddingBottom: isTablet ? 64 : 96,
            }}
          >
            <View
              style={{
                alignSelf: 'center',
                maxWidth: adminContentMaxWidth,
                paddingHorizontal: isTablet ? 24 : 16,
                width: '100%',
              }}
            >
              <View className="items-center" style={{ paddingBottom: 4, paddingTop: 8 }}>
                <Text
                  className="font-bold"
                  style={{
                    color: theme.textPrimary,
                    fontSize: isTablet ? 24 : 18,
                    lineHeight: isTablet ? 30 : 28,
                  }}
                >
                  Profile
                </Text>
              </View>

              <ProfileAdminHero
                profile={resolvedProfile}
                displayName={displayName}
                isTablet={isTablet}
                memberSinceLabel={memberSinceLabel as string}
              />

              {profileError ? (
                <ProfileErrorBanner
                  isTablet={isTablet}
                  message={profileError}
                  onRetry={() => void handleRetryProfileLoad()}
                />
              ) : null}

              {settingsSections}

              {!!authError ? (
                <ProfileErrorBanner
                  isTablet={isTablet}
                  title="Sign out failed"
                  message={authError.message}
                />
              ) : null}

              {signOutButton}
            </View>
          </ScrollView>

          {isAppearanceModalVisible ? (
            <ProfileAppearanceModal
              initialPreference={appearancePreference}
              onClose={() => setIsAppearanceModalVisible(false)}
              onApply={handleApplyAppearancePreference}
            />
          ) : null}
        </View>
      </SafeAreaView>
    );
  }

  return (
    <SafeAreaView
      testID="profile-screen"
      className="flex-1"
      style={{ backgroundColor: theme.background }}
      edges={['top']}
    >
      <StatusBar style={theme.statusBarStyle} />

      <View className="flex-1">
        <ScrollView
          showsVerticalScrollIndicator={false}
          contentContainerStyle={{
            paddingBottom: isTablet ? 56 : 40,
          }}
        >
          <View
            style={{
              alignSelf: 'center',
              maxWidth: contentMaxWidth,
              paddingHorizontal: isTablet ? 24 : 16,
              width: '100%',
            }}
          >
            <View
              className="items-center"
              style={{ paddingBottom: isTablet ? 12 : 8, paddingTop: 6 }}
            >
              <Text
                className="font-bold"
                style={{
                  color: theme.textPrimary,
                  fontSize: isTablet ? 24 : 18,
                  lineHeight: isTablet ? 30 : 24,
                }}
              >
                Profile
              </Text>
            </View>

            <View
              testID={usesTwoColumnLayout ? 'profile-tablet-columns' : 'profile-single-column'}
              style={{
                flexDirection: usesTwoColumnLayout ? 'row' : 'column',
              }}
            >
              <View
                style={{
                  flex: usesTwoColumnLayout ? 0.92 : undefined,
                  marginRight: usesTwoColumnLayout ? 24 : 0,
                  maxWidth: usesTwoColumnLayout ? 420 : undefined,
                }}
              >
                <ProfileHero
                  profile={resolvedProfile}
                  displayName={displayName}
                  isTablet={isTablet}
                  memberSinceLabel={memberSinceLabel as string}
                  roleChipLabel={roleChipLabel}
                />

                {profileError ? (
                  <ProfileErrorBanner
                    isTablet={isTablet}
                    message={profileError}
                    onRetry={() => void handleRetryProfileLoad()}
                  />
                ) : null}

                <ProfileOwnerModeCard
                  canUseOwnerMode={canUseOwnerMode}
                  isTablet={isTablet}
                  isOwnerModeEnabled={isOwnerModeEnabled}
                  isUpdating={isUpdatingOwnerMode}
                  onValueChange={handleOwnerModeChange}
                />

                {usesTwoColumnLayout ? (
                  <>
                    {!!authError ? (
                      <ProfileErrorBanner
                        isTablet={isTablet}
                        title="Sign out failed"
                        message={authError.message}
                      />
                    ) : null}

                    {signOutButton}
                  </>
                ) : null}
              </View>

              <View style={{ flex: usesTwoColumnLayout ? 1.08 : undefined }}>
                {settingsSections}

                {!usesTwoColumnLayout && !!authError ? (
                  <ProfileErrorBanner
                    isTablet={isTablet}
                    title="Sign out failed"
                    message={authError.message}
                  />
                ) : null}

                {!usesTwoColumnLayout ? signOutButton : null}
              </View>
            </View>
          </View>
        </ScrollView>

        {isAppearanceModalVisible ? (
          <ProfileAppearanceModal
            initialPreference={appearancePreference}
            onClose={() => setIsAppearanceModalVisible(false)}
            onApply={handleApplyAppearancePreference}
          />
        ) : null}

        {isOwnerModeModalVisible ? (
          <ProfileOwnerModeModal
            onClose={() => setIsOwnerModeModalVisible(false)}
            onConfirm={handleEnableOwnerMode}
          />
        ) : null}
      </View>
    </SafeAreaView>
  );
}
