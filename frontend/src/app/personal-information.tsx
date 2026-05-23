import { Feather, MaterialCommunityIcons } from '@expo/vector-icons';
import { Image } from 'expo-image';
import * as ImagePicker from 'expo-image-picker';
import { useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useEffect, useState } from 'react';
import {
  ActivityIndicator,
  Keyboard,
  KeyboardAvoidingView,
  Platform,
  Pressable,
  ScrollView,
  Text,
  TextInput,
  View,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { buildFallbackProfile } from '@/constants/profile';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import {
  getUserProfile,
  type ProfileUser,
  updateUserProfileAvatar,
  updateUserProfileName,
} from '@/services/profile';
import { useAppDispatch, useAppSelector } from '@/store/hooks';
import { updateCurrentUser } from '@/store/slices/auth-slice';
import { buildPendingAvatar, type PendingAvatar } from '@/utils/avatar-image';
import { normalizeError } from '@/utils/error';

export default function PersonalInformationScreen() {
  const router = useRouter();
  const dispatch = useAppDispatch();
  const { theme } = useParklyTheme();
  const authUser = useAppSelector((state) => state.auth.user);

  const [profile, setProfile] = useState<ProfileUser | null>(null);
  const [isLoadingProfile, setIsLoadingProfile] = useState(true);
  const [isSaving, setIsSaving] = useState(false);
  const [isPickingAvatar, setIsPickingAvatar] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [nameDraft, setNameDraft] = useState({ firstname: '', lastname: '' });
  const [pendingAvatar, setPendingAvatar] = useState<PendingAvatar | null>(null);

  const fallbackProfile = authUser ? buildFallbackProfile(authUser) : null;
  const resolvedProfile = profile ?? fallbackProfile;
  const avatarPreviewUri = pendingAvatar?.uri ?? resolvedProfile?.avatarUrl;

  useEffect(() => {
    let cancelled = false;

    async function loadProfile(): Promise<void> {
      if (!authUser?.id) {
        setIsLoadingProfile(false);
        setError('Sign in again to edit your personal information.');
        return;
      }

      setIsLoadingProfile(true);
      setError(null);
      setNameDraft({
        firstname: authUser.firstname,
        lastname: authUser.lastname,
      });

      try {
        const nextProfile = await getUserProfile(authUser.id);
        if (cancelled) {
          return;
        }

        setProfile(nextProfile);
        setNameDraft({
          firstname: nextProfile.firstname,
          lastname: nextProfile.lastname,
        });
      } catch (nextError) {
        if (!cancelled) {
          setError(normalizeError(nextError).message);
        }
      } finally {
        if (!cancelled) {
          setIsLoadingProfile(false);
        }
      }
    }

    void loadProfile();

    return () => {
      cancelled = true;
    };
  }, [authUser?.firstname, authUser?.id, authUser?.lastname]);

  const handleSave = async (): Promise<void> => {
    /* istanbul ignore next -- the Save control is disabled before a profile can be resolved. */
    if (!resolvedProfile) {
      return;
    }

    const firstname = nameDraft.firstname.trim();
    const lastname = nameDraft.lastname.trim();

    if (firstname.length < 2) {
      setError('First name must be at least 2 characters');
      return;
    }

    if (lastname.length < 2) {
      setError('Last name must be at least 2 characters');
      return;
    }

    setIsSaving(true);
    setError(null);

    try {
      let updatedProfile = await updateUserProfileName(
        resolvedProfile.id,
        { firstname, lastname },
        resolvedProfile,
      );

      if (pendingAvatar) {
        updatedProfile = await updateUserProfileAvatar(resolvedProfile.id, pendingAvatar);
      }

      setProfile(updatedProfile);
      setPendingAvatar(null);
      dispatch(
        updateCurrentUser({
          firstname: updatedProfile.firstname,
          lastname: updatedProfile.lastname,
          avatarUrl: updatedProfile.avatarUrl,
        }),
      );
      router.back();
    } catch (nextError) {
      setError(normalizeError(nextError).message);
    } finally {
      setIsSaving(false);
    }
  };

  const handleChangePhoto = async (): Promise<void> => {
    /* istanbul ignore next -- photo controls are disabled when no profile exists or a picker is active. */
    if (!resolvedProfile || isPickingAvatar) {
      return;
    }

    setError(null);
    setIsPickingAvatar(true);

    try {
      const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
      if (!permission.granted) {
        setError('Photo library access is required to change your profile image.');
        return;
      }

      const result = await ImagePicker.launchImageLibraryAsync({
        allowsEditing: true,
        aspect: [1, 1],
        mediaTypes: ['images'],
        quality: 0.86,
      });

      if (result.canceled) {
        return;
      }

      const selectedAsset = result.assets[0];
      if (!selectedAsset?.uri) {
        setError('Selected photo could not be read.');
        return;
      }

      setPendingAvatar(buildPendingAvatar(selectedAsset));
    } catch (nextError) {
      setError(normalizeError(nextError).message);
    } finally {
      setIsPickingAvatar(false);
    }
  };

  if (!resolvedProfile && !isLoadingProfile) {
    return (
      <SafeAreaView
        testID="personal-information-screen"
        className="flex-1 items-center justify-center px-6"
        style={{ backgroundColor: theme.background }}
        edges={['top']}
      >
        <StatusBar style={theme.statusBarStyle} />
        <Text
          className="text-center text-[18px] font-semibold"
          style={{ color: theme.textPrimary }}
        >
          Personal information unavailable
        </Text>
        <Text className="mt-3 text-center text-[14px]" style={{ color: theme.textSecondary }}>
          Sign in again to access your profile details.
        </Text>
      </SafeAreaView>
    );
  }

  const initials = `${resolvedProfile?.firstname.slice(0, 1) ?? ''}${resolvedProfile?.lastname.slice(0, 1) ?? ''}`;

  return (
    <SafeAreaView
      testID="personal-information-screen"
      className="flex-1"
      style={{ backgroundColor: theme.background }}
      edges={['top']}
    >
      <StatusBar style={theme.statusBarStyle} />

      <KeyboardAvoidingView
        className="flex-1"
        behavior={Platform.OS === 'ios' ? 'padding' : undefined}
      >
        <View
          className="flex-row items-center justify-between px-4 py-4"
          style={{ backgroundColor: theme.background }}
        >
          <Pressable
            testID="personal-information-back-button"
            accessibilityRole="button"
            onPress={() => router.back()}
            className="size-10 items-center justify-center rounded-full"
          >
            <Feather name="arrow-left" size={20} color={theme.textPrimary} />
          </Pressable>

          <Text className="text-[18px] font-bold" style={{ color: theme.textPrimary }}>
            Personal Information
          </Text>

          <Pressable
            testID="personal-information-save-button"
            accessibilityRole="button"
            disabled={isSaving || isPickingAvatar || isLoadingProfile || !resolvedProfile}
            onPress={() => void handleSave()}
            className="min-w-[48px] items-end"
            style={{ opacity: isSaving || isPickingAvatar || isLoadingProfile ? 0.6 : 1 }}
          >
            {isSaving ? (
              <ActivityIndicator size="small" color={theme.accent} />
            ) : (
              <Text className="text-[16px] font-bold" style={{ color: theme.accent }}>
                Save
              </Text>
            )}
          </Pressable>
        </View>

        <ScrollView
          showsVerticalScrollIndicator={false}
          keyboardShouldPersistTaps="handled"
          contentContainerStyle={{ paddingBottom: 40 }}
        >
          <View className="items-center px-5 pt-4">
            <View className="relative">
              <View
                className="items-center justify-center rounded-full border-[4px] p-2"
                style={{
                  width: 128,
                  height: 128,
                  borderColor: theme.surfaceBorder,
                  backgroundColor: theme.surface,
                }}
              >
                <View
                  className="items-center justify-center rounded-full"
                  style={{
                    width: 112,
                    height: 112,
                    backgroundColor: theme.floatingSurface,
                  }}
                >
                  {avatarPreviewUri ? (
                    <Image
                      testID="personal-information-avatar-image"
                      source={{ uri: avatarPreviewUri }}
                      contentFit="cover"
                      style={{
                        width: 112,
                        height: 112,
                        borderRadius: 56,
                      }}
                    />
                  ) : (
                    <Text
                      testID="personal-information-avatar-initials"
                      className="text-[42px] font-extrabold"
                      style={{ color: theme.textPrimary, letterSpacing: 0 }}
                    >
                      {initials}
                    </Text>
                  )}
                </View>
              </View>

              <Pressable
                testID="personal-information-change-photo-button"
                accessibilityRole="button"
                disabled={isPickingAvatar || isLoadingProfile || !resolvedProfile}
                onPress={() => void handleChangePhoto()}
                className="absolute bottom-0 right-1 size-9 items-center justify-center rounded-full"
                style={{
                  backgroundColor: theme.accent,
                  opacity: isPickingAvatar || isLoadingProfile ? 0.65 : 1,
                }}
              >
                {isPickingAvatar ? (
                  <ActivityIndicator size="small" color={theme.accentText} />
                ) : (
                  <MaterialCommunityIcons
                    name="camera-outline"
                    size={18}
                    color={theme.accentText}
                  />
                )}
              </Pressable>
            </View>

            <Pressable
              accessibilityRole="button"
              disabled={isPickingAvatar || isLoadingProfile || !resolvedProfile}
              onPress={() => void handleChangePhoto()}
              className="mt-5"
            >
              <Text className="text-[14px] font-bold" style={{ color: theme.accent }}>
                {isPickingAvatar ? 'Choosing...' : 'Change photo'}
              </Text>
            </Pressable>
          </View>

          <View className="px-5 pt-8">
            <View className="mb-5">
              <Text
                className="mb-2 ml-1 text-[14px] font-medium"
                style={{ color: theme.textSecondary }}
              >
                First Name
              </Text>
              <TextInput
                testID="personal-information-firstname-input"
                value={nameDraft.firstname}
                onChangeText={(firstname) => setNameDraft((prev) => ({ ...prev, firstname }))}
                placeholder="First name"
                placeholderTextColor={theme.textMuted}
                returnKeyType="done"
                onSubmitEditing={Keyboard.dismiss}
                className="rounded-2xl border px-4 py-4 text-[16px]"
                style={{
                  color: theme.textPrimary,
                  borderColor: theme.surfaceBorder,
                  backgroundColor: theme.inputBackground,
                }}
              />
            </View>

            <View className="mb-5">
              <Text
                className="mb-2 ml-1 text-[14px] font-medium"
                style={{ color: theme.textSecondary }}
              >
                Last Name
              </Text>
              <TextInput
                testID="personal-information-lastname-input"
                value={nameDraft.lastname}
                onChangeText={(lastname) => setNameDraft((prev) => ({ ...prev, lastname }))}
                placeholder="Last name"
                placeholderTextColor={theme.textMuted}
                returnKeyType="done"
                onSubmitEditing={Keyboard.dismiss}
                className="rounded-2xl border px-4 py-4 text-[16px]"
                style={{
                  color: theme.textPrimary,
                  borderColor: theme.surfaceBorder,
                  backgroundColor: theme.inputBackground,
                }}
              />
            </View>

            <View className="mb-5">
              <Text
                className="mb-2 ml-1 text-[14px] font-medium"
                style={{ color: theme.textSecondary }}
              >
                Email Address
              </Text>
              <View
                className="flex-row items-center rounded-2xl border px-4 py-4"
                style={{
                  borderColor: theme.surfaceBorder,
                  backgroundColor: theme.inputBackground,
                  opacity: 0.82,
                }}
              >
                <Text className="flex-1 text-[16px]" style={{ color: theme.textSecondary }}>
                  {resolvedProfile?.email ?? ''}
                </Text>
                <MaterialCommunityIcons name="lock-outline" size={18} color={theme.textSecondary} />
              </View>
            </View>

            {error ? (
              <View className="mb-5">
                <InlineErrorBanner
                  testID="personal-information-error-message"
                  title="Personal information unavailable"
                  message={error}
                />
              </View>
            ) : null}

            <Text
              className="px-4 text-center text-[12px]"
              style={{ color: theme.textSecondary, lineHeight: 19.5, opacity: 0.9 }}
            >
              Your personal information is securely stored and only shared with hosts when a booking
              is confirmed.
            </Text>
          </View>
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}
