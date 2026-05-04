import { Feather, MaterialCommunityIcons } from '@expo/vector-icons';
import type { ReactNode } from 'react';
import { ActivityIndicator, Modal, Pressable, Text, View } from 'react-native';

import { useDevice } from '@/hooks/use-device';
import { useParklyTheme } from '@/hooks/use-parkly-theme';

export const MANAGE_DANGER = '#ff1212';

type ManageSpotHeaderProps = {
  onBack: () => void;
  title: string;
};

export function ManageSpotHeader({ onBack, title }: ManageSpotHeaderProps) {
  const { theme } = useParklyTheme();

  return (
    <View
      className="items-center justify-center border-b"
      style={{
        backgroundColor: theme.background,
        borderBottomColor: theme.surfaceBorder,
        height: 64,
        paddingHorizontal: 16,
      }}
    >
      <Pressable
        accessibilityRole="button"
        accessibilityLabel="Go back"
        className="absolute left-2 size-10 items-center justify-center rounded-full"
        style={({ pressed }) => ({ opacity: pressed ? 0.72 : 1 })}
        onPress={onBack}
      >
        <Feather name="arrow-left" size={21} color={theme.textPrimary} />
      </Pressable>
      <Text
        className="font-bold"
        style={{
          color: theme.textPrimary,
          fontSize: 18,
          letterSpacing: -0.45,
          lineHeight: 28,
        }}
      >
        {title}
      </Text>
      <View className="absolute right-2 size-10" />
    </View>
  );
}

type ManagePrimaryButtonProps = {
  icon?: keyof typeof Feather.glyphMap;
  isLoading?: boolean;
  label: string;
  onPress: () => void;
  testID?: string;
};

export function ManagePrimaryButton({
  icon,
  isLoading = false,
  label,
  onPress,
  testID,
}: ManagePrimaryButtonProps) {
  const { theme } = useParklyTheme();

  return (
    <Pressable
      testID={testID}
      accessibilityRole="button"
      accessibilityLabel={label}
      disabled={isLoading}
      style={({ pressed }) => ({ opacity: pressed || isLoading ? 0.72 : 1 })}
      onPress={onPress}
    >
      <View
        className="flex-row items-center justify-center rounded-full"
        style={{
          backgroundColor: theme.accent,
          gap: 8,
          minHeight: 60,
          shadowColor: theme.accent,
          shadowOpacity: 0.3,
          shadowRadius: 10,
        }}
      >
        {isLoading ? (
          <ActivityIndicator color={theme.accentText} />
        ) : (
          <>
            {icon ? <Feather name={icon} size={18} color={theme.accentText} /> : null}
            <Text
              className="font-bold"
              style={{
                color: theme.accentText,
                fontSize: 18,
                lineHeight: 28,
              }}
            >
              {label}
            </Text>
          </>
        )}
      </View>
    </Pressable>
  );
}

type ManageBottomBarProps = {
  children: ReactNode;
};

export function ManageBottomBar({ children }: ManageBottomBarProps) {
  const { theme } = useParklyTheme();

  return (
    <View
      className="absolute bottom-0 left-0 right-0 border-t px-4 pb-8 pt-4"
      style={{
        backgroundColor: theme.background,
        borderTopColor: theme.surfaceBorder,
      }}
    >
      {children}
    </View>
  );
}

type ManageSwitchProps = {
  label: string;
  onValueChange: (value: boolean) => void;
  subtitle?: string;
  value: boolean;
};

export function ManageSwitch({ label, onValueChange, subtitle, value }: ManageSwitchProps) {
  const { theme } = useParklyTheme();

  return (
    <View className="flex-row items-center justify-between" style={{ gap: 16 }}>
      <View className="min-w-0 flex-1">
        <Text
          className="font-bold"
          style={{ color: theme.textPrimary, fontSize: 16, lineHeight: 20 }}
        >
          {label}
        </Text>
        {subtitle ? (
          <Text
            className="mt-1"
            style={{ color: theme.textSecondary, fontSize: 12, lineHeight: 18 }}
          >
            {subtitle}
          </Text>
        ) : null}
      </View>
      <Pressable
        accessibilityRole="switch"
        accessibilityState={{ checked: value }}
        accessibilityLabel={label}
        style={({ pressed }) => ({ opacity: pressed ? 0.72 : 1 })}
        onPress={() => onValueChange(!value)}
      >
        <View
          style={{
            backgroundColor: value ? theme.accent : theme.floatingSurfaceStrong,
            borderRadius: 999,
            height: 28,
            justifyContent: 'center',
            paddingHorizontal: 2,
            width: 48,
          }}
        >
          <View
            style={{
              alignSelf: value ? 'flex-end' : 'flex-start',
              backgroundColor: theme.textPrimary,
              borderRadius: 999,
              height: 24,
              width: 24,
            }}
          />
        </View>
      </Pressable>
    </View>
  );
}

type DeleteListingModalProps = {
  isDeleting: boolean;
  onCancel: () => void;
  onConfirm: () => void;
  visible: boolean;
};

export function DeleteListingModal({
  isDeleting,
  onCancel,
  onConfirm,
  visible,
}: DeleteListingModalProps) {
  const { theme } = useParklyTheme();
  const { isTablet } = useDevice();

  return (
    <Modal animationType="fade" transparent visible={visible} onRequestClose={onCancel}>
      <View
        className="flex-1 items-center justify-center px-4"
        style={{ backgroundColor: 'rgba(0,0,0,0.45)' }}
      >
        <View
          className="items-center"
          style={{
            backgroundColor: theme.dangerBackground,
            borderColor: theme.dangerBorder,
            borderRadius: 32,
            borderWidth: 1,
            maxWidth: isTablet ? 380 : 340,
            padding: 24,
            shadowColor: '#000',
            shadowOpacity: 0.25,
            shadowRadius: 24,
            width: '100%',
          }}
        >
          <View
            className="items-center justify-center rounded-full"
            style={{
              backgroundColor: 'rgba(255,18,18,0.08)',
              borderColor: 'rgba(255,18,18,0.25)',
              borderWidth: 1,
              height: 80,
              width: 80,
            }}
          >
            <MaterialCommunityIcons name="trash-can" size={34} color={MANAGE_DANGER} />
          </View>
          <Text
            className="mt-6 text-center font-bold"
            style={{
              color: theme.textPrimary,
              fontSize: 24,
              letterSpacing: -0.6,
              lineHeight: 30,
            }}
          >
            Delete this listing?
          </Text>
          <Text
            className="mt-3 text-center font-medium"
            style={{ color: theme.textSecondary, fontSize: 14, lineHeight: 22 }}
          >
            {"This action can't be undone and will remove the spot permanently."}
          </Text>
          <View className="mt-8 w-full" style={{ gap: 12 }}>
            <Pressable
              testID="delete-listing-confirm-button"
              accessibilityRole="button"
              accessibilityLabel="Delete listing"
              disabled={isDeleting}
              style={({ pressed }) => ({ opacity: pressed || isDeleting ? 0.72 : 1 })}
              onPress={onConfirm}
            >
              <View
                className="items-center justify-center rounded-full"
                style={{
                  backgroundColor: MANAGE_DANGER,
                  height: 52,
                  shadowColor: MANAGE_DANGER,
                  shadowOpacity: 0.25,
                  shadowRadius: 10,
                }}
              >
                {isDeleting ? (
                  <ActivityIndicator color="#ffffff" />
                ) : (
                  <Text
                    className="font-bold"
                    style={{ color: '#ffffff', fontSize: 16, letterSpacing: 0.4, lineHeight: 24 }}
                  >
                    Delete
                  </Text>
                )}
              </View>
            </Pressable>
            <Pressable
              testID="delete-listing-cancel-button"
              accessibilityRole="button"
              accessibilityLabel="Cancel delete listing"
              disabled={isDeleting}
              style={({ pressed }) => ({ opacity: pressed || isDeleting ? 0.72 : 1 })}
              onPress={onCancel}
            >
              <View
                testID="delete-listing-cancel-button-surface"
                className="h-[52px] items-center justify-center rounded-full"
                style={{
                  backgroundColor: theme.inputBackground,
                  borderColor: theme.surfaceBorder,
                  borderWidth: 1,
                }}
              >
                <Text
                  className="font-medium"
                  style={{ color: theme.textPrimary, fontSize: 16, lineHeight: 24 }}
                >
                  Cancel
                </Text>
              </View>
            </Pressable>
          </View>
        </View>
      </View>
    </Modal>
  );
}
