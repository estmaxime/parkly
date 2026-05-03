import { Feather } from '@expo/vector-icons';
import { useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useState } from 'react';
import { ActivityIndicator, Linking, Pressable, ScrollView, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { useParklyTheme } from '@/hooks/use-parkly-theme';

export default function NotificationSettingsScreen() {
  const router = useRouter();
  const { theme } = useParklyTheme();
  const [error, setError] = useState<string | null>(null);
  const [isOpeningSettings, setIsOpeningSettings] = useState(false);

  const handleOpenSettings = async (): Promise<void> => {
    setIsOpeningSettings(true);
    setError(null);

    try {
      await Linking.openSettings();
    } catch {
      setError('Unable to open device settings right now.');
    } finally {
      setIsOpeningSettings(false);
    }
  };

  return (
    <SafeAreaView
      testID="notification-settings-screen"
      className="flex-1"
      style={{ backgroundColor: theme.background }}
      edges={['top']}
    >
      <StatusBar style={theme.statusBarStyle} />

      <View
        className="flex-row items-center justify-between px-4 py-4"
        style={{ backgroundColor: theme.background }}
      >
        <Pressable
          testID="notification-settings-back-button"
          accessibilityRole="button"
          onPress={() => router.back()}
          className="size-10 items-center justify-center rounded-full"
        >
          <Feather name="arrow-left" size={20} color={theme.textPrimary} />
        </Pressable>

        <View className="flex-1 items-center px-3">
          <Text
            className="text-center text-[18px] font-bold"
            style={{ color: theme.textPrimary, letterSpacing: -0.45 }}
          >
            Notification Settings
          </Text>
        </View>

        <View className="size-10" />
      </View>

      <ScrollView
        showsVerticalScrollIndicator={false}
        contentContainerStyle={{
          paddingBottom: 32,
          paddingHorizontal: 16,
          paddingTop: 248,
        }}
      >
        <View
          testID="notification-settings-warning-card"
          className="rounded-[12px] border px-[20px] pb-[20px] pt-[18px]"
          style={{
            backgroundColor: theme.warningBackground,
            borderColor: theme.warningBorder,
          }}
        >
          <View className="flex-row items-start">
            <Feather name="alert-triangle" size={20} color={theme.warningIcon} />

            <View className="ml-3 flex-1">
              <Text
                className="text-[16px] font-bold"
                style={{ color: theme.textPrimary, lineHeight: 20 }}
              >
                System Notifications Disabled
              </Text>

              <Text
                className="mt-1 text-[14px]"
                style={{ color: theme.textPrimary, lineHeight: 21 }}
              >
                Enable push notifications in your device settings to receive important updates about
                your bookings.
              </Text>
            </View>
          </View>

          <Pressable
            testID="notification-settings-open-settings-button"
            accessibilityRole="button"
            disabled={isOpeningSettings}
            onPress={() => void handleOpenSettings()}
            className="mt-4 h-9 items-center justify-center rounded-[8px]"
            style={{
              backgroundColor: theme.accent,
              opacity: isOpeningSettings ? 0.72 : 1,
            }}
          >
            {isOpeningSettings ? (
              <ActivityIndicator size="small" color={theme.accentText} />
            ) : (
              <Text className="text-[14px] font-bold" style={{ color: theme.accentText }}>
                Open Settings
              </Text>
            )}
          </Pressable>

          {error ? (
            <View className="mt-4">
              <InlineErrorBanner
                testID="notification-settings-error-message"
                title="Settings unavailable"
                message={error}
              />
            </View>
          ) : null}
        </View>
      </ScrollView>
    </SafeAreaView>
  );
}
