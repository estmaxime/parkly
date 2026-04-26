import { Feather } from '@expo/vector-icons';
import { Image } from 'expo-image';
import { Pressable, Text, View } from 'react-native';

import ownerModeHeroImage from '@/assets/images/owner-mode-hero.png';
import { useDevice } from '@/hooks/use-device';
import { useParklyTheme } from '@/hooks/use-parkly-theme';

type ProfileOwnerModeModalProps = {
  onClose: () => void;
  onConfirm: () => void;
};

const OWNER_MODE_BENEFITS = [
  {
    description: 'No upfront costs to create your listing.',
    icon: 'check',
    title: 'List for free',
  },
  {
    description: 'Complete control over hourly or daily rates.',
    icon: 'dollar-sign',
    title: 'Set your own prices',
  },
  {
    description: 'Get paid directly to your bank account safely.',
    icon: 'lock',
    title: 'Secure payouts',
  },
] as const;

export function ProfileOwnerModeModal({ onClose, onConfirm }: ProfileOwnerModeModalProps) {
  const { theme } = useParklyTheme();
  const { isTablet, screenWidth } = useDevice();
  const maxWidth = Math.min(screenWidth - (isTablet ? 80 : 32), isTablet ? 680 : 358);

  return (
    <View
      testID="profile-owner-mode-modal"
      className={`absolute inset-0 items-center justify-center${isTablet ? ' px-10' : ' px-4'}`}
      style={{ backgroundColor: theme.overlayScrim }}
    >
      <Pressable
        testID="profile-owner-mode-modal-backdrop"
        className="absolute inset-0"
        onPress={onClose}
      />

      <View
        className="w-full overflow-hidden rounded-[12px] border"
        style={{
          maxWidth,
          backgroundColor: theme.surface,
          borderColor: theme.surfaceBorder,
          shadowColor: '#000000',
          shadowOffset: { width: 0, height: 20 },
          shadowOpacity: 0.4,
          shadowRadius: 24,
          elevation: 12,
        }}
      >
        <View className="relative w-full overflow-hidden" style={{ height: isTablet ? 280 : 236 }}>
          <Image
            source={ownerModeHeroImage}
            contentFit="cover"
            style={{ width: '100%', height: '100%' }}
          />

          <Pressable
            testID="profile-owner-mode-modal-close-button"
            accessibilityRole="button"
            onPress={onClose}
            className="absolute right-4 top-4 items-center justify-center rounded-full"
            style={{
              width: 32,
              height: 32,
              backgroundColor: 'rgba(10, 15, 10, 0.72)',
            }}
          >
            <Feather name="x" size={18} color={theme.textPrimary} />
          </Pressable>
        </View>

        <View
          style={{
            paddingBottom: isTablet ? 28 : 24,
            paddingHorizontal: isTablet ? 32 : 24,
            paddingTop: isTablet ? 28 : 20,
          }}
        >
          <View className="items-center">
            <Text
              className="text-center font-bold"
              style={{
                color: theme.textPrimary,
                fontSize: isTablet ? 28 : 24,
                letterSpacing: -0.6,
                lineHeight: isTablet ? 34 : 30,
              }}
            >
              Earn with your space
            </Text>
            <Text
              className="mt-2 text-center"
              style={{
                color: theme.textSecondary,
                fontSize: isTablet ? 15 : 14,
                lineHeight: isTablet ? 22 : 20,
              }}
            >
              Join thousands of hosts earning passive income by renting out their unused spots.
            </Text>
          </View>

          <View className="mt-6">
            {OWNER_MODE_BENEFITS.map((benefit) => (
              <View key={benefit.title} className="mb-4 flex-row">
                <View className="mr-3 pt-0.5">
                  <View
                    className="items-center justify-center rounded-full"
                    style={{
                      width: isTablet ? 28 : 24,
                      height: isTablet ? 28 : 24,
                      backgroundColor: theme.accentSoft,
                    }}
                  >
                    <Feather name={benefit.icon} size={isTablet ? 14 : 13} color={theme.accent} />
                  </View>
                </View>

                <View className="flex-1">
                  <Text
                    className="font-bold"
                    style={{
                      color: theme.textPrimary,
                      fontSize: isTablet ? 17 : 16,
                      lineHeight: isTablet ? 24 : 22,
                    }}
                  >
                    {benefit.title}
                  </Text>
                  <Text
                    className="mt-1"
                    style={{
                      color: theme.textSecondary,
                      fontSize: isTablet ? 13 : 12,
                      lineHeight: isTablet ? 20 : 19.5,
                    }}
                  >
                    {benefit.description}
                  </Text>
                </View>
              </View>
            ))}
          </View>

          <View className="pt-2">
            <Pressable
              testID="profile-owner-mode-modal-confirm-button"
              accessibilityRole="button"
              onPress={onConfirm}
              className="flex-row items-center justify-center rounded-[8px]"
              style={{
                backgroundColor: theme.accent,
                height: isTablet ? 56 : 48,
                shadowColor: theme.accent,
                shadowOffset: { width: 0, height: 0 },
                shadowOpacity: 0.28,
                shadowRadius: 15,
                elevation: 4,
              }}
            >
              <Text
                className="font-bold"
                style={{
                  color: theme.accentText,
                  fontSize: isTablet ? 17 : 16,
                  letterSpacing: 0.4,
                }}
              >
                Enable Owner Mode
              </Text>
              <Feather
                name="arrow-right"
                size={16}
                color={theme.accentText}
                style={{ marginLeft: 8 }}
              />
            </Pressable>

            <Pressable
              testID="profile-owner-mode-modal-dismiss-button"
              accessibilityRole="button"
              onPress={onClose}
              className="mt-3 h-10 items-center justify-center rounded-[8px]"
            >
              <Text className="text-[14px] font-semibold" style={{ color: theme.textSecondary }}>
                Not now
              </Text>
            </Pressable>
          </View>
        </View>
      </View>
    </View>
  );
}
