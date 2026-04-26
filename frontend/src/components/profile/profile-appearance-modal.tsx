import { useState } from 'react';
import { Pressable, ScrollView, Text, View } from 'react-native';

import { ProfileAppearanceOptionCard } from '@/components/profile/profile-appearance-option-card';
import { type AppearancePreference, PARKLY_APPEARANCE_OPTIONS } from '@/constants/theme';
import { useDevice } from '@/hooks/use-device';
import { useParklyTheme } from '@/hooks/use-parkly-theme';

type ProfileAppearanceModalProps = {
  initialPreference: AppearancePreference;
  onApply: (preference: AppearancePreference) => void;
  onClose: () => void;
};

export function ProfileAppearanceModal({
  initialPreference,
  onApply,
  onClose,
}: ProfileAppearanceModalProps) {
  const { theme } = useParklyTheme();
  const { isTablet, screenWidth } = useDevice();
  const [draftPreference, setDraftPreference] = useState(initialPreference);
  const maxWidth = Math.min(screenWidth - (isTablet ? 64 : 0), 760);

  return (
    <View
      testID="profile-appearance-modal"
      className={`absolute inset-0${isTablet ? ' items-center justify-center px-8' : ' justify-end'}`}
      style={{ backgroundColor: theme.overlayScrim }}
    >
      <Pressable
        testID="profile-appearance-modal-backdrop"
        className="absolute inset-0"
        onPress={onClose}
      />

      <View
        className={`w-full border ${isTablet ? 'overflow-hidden rounded-[24px]' : 'rounded-t-[24px] border-b-0'}`}
        style={{
          backgroundColor: theme.background,
          borderColor: theme.surfaceBorder,
          maxHeight: isTablet ? '82%' : undefined,
          maxWidth: isTablet ? maxWidth : undefined,
        }}
      >
        {!isTablet ? (
          <View className="items-center pb-2 pt-3">
            <View
              className="rounded-full"
              style={{
                width: 48,
                height: 6,
                backgroundColor: theme.sheetHandle,
              }}
            />
          </View>
        ) : null}

        <ScrollView
          bounces={false}
          showsVerticalScrollIndicator={false}
          contentContainerStyle={{ paddingBottom: isTablet ? 28 : 32 }}
        >
          <View
            style={{
              paddingBottom: 16,
              paddingHorizontal: isTablet ? 32 : 24,
              paddingTop: isTablet ? 28 : 8,
            }}
          >
            <Text
              className="font-bold"
              style={{
                color: theme.textPrimary,
                fontSize: isTablet ? 28 : 24,
                lineHeight: isTablet ? 34 : 30,
              }}
            >
              Appearance
            </Text>
            <Text
              className="mt-1"
              style={{
                color: theme.textSecondary,
                fontSize: isTablet ? 15 : 14,
                lineHeight: isTablet ? 22 : 20,
              }}
            >
              Choose your preferred viewing experience.
            </Text>
          </View>

          <View style={{ paddingHorizontal: isTablet ? 32 : 24 }}>
            <View className="flex-row flex-wrap justify-between">
              {PARKLY_APPEARANCE_OPTIONS.map((option) => (
                <ProfileAppearanceOptionCard
                  key={option.value}
                  value={option.value}
                  label={option.label}
                  description={option.description}
                  isTablet={isTablet}
                  selected={draftPreference === option.value}
                  theme={theme}
                  onPress={() => setDraftPreference(option.value)}
                />
              ))}
            </View>
          </View>

          <View style={{ paddingHorizontal: isTablet ? 32 : 24, paddingTop: 8 }}>
            <Pressable
              testID="profile-appearance-apply-button"
              accessibilityRole="button"
              onPress={() => onApply(draftPreference)}
              className="items-center justify-center rounded-[8px]"
              style={{
                backgroundColor: theme.accent,
                height: isTablet ? 56 : 54,
                shadowColor: theme.accent,
                shadowOffset: { width: 0, height: 10 },
                shadowOpacity: 0.2,
                shadowRadius: 15,
                elevation: 6,
              }}
            >
              <Text
                className="font-bold"
                style={{
                  color: theme.accentText,
                  fontSize: isTablet ? 19 : 18,
                  letterSpacing: 0.45,
                }}
              >
                Apply Changes
              </Text>
            </Pressable>
          </View>
        </ScrollView>
      </View>
    </View>
  );
}
