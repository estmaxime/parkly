import { Feather, MaterialCommunityIcons } from '@expo/vector-icons';
import { Pressable, Text, View } from 'react-native';

import {
  type AppearancePreference,
  getParklyTheme,
  type ParklyThemePalette,
} from '@/constants/theme';

type ProfileAppearanceOptionCardProps = {
  description: string;
  isTablet?: boolean;
  label: string;
  onPress: () => void;
  selected: boolean;
  theme: ParklyThemePalette;
  value: AppearancePreference;
};

function ThemePreview({ value }: { value: AppearancePreference }) {
  const previewTheme = getParklyTheme(value);
  const isContrast = value === 'highContrastDark' || value === 'highContrastLight';
  const isLight = value === 'light';

  if (isContrast) {
    return (
      <View
        className="h-28 overflow-hidden border-b"
        style={{
          backgroundColor: '#050805',
          borderBottomColor: previewTheme.accent,
          borderBottomWidth: 2,
        }}
      >
        <View className="px-3 pt-3">
          <View className="h-[6px] w-[54%]" style={{ backgroundColor: '#FFFFFF' }} />
          <View className="mt-2 h-[6px] w-[72%]" style={{ backgroundColor: '#FFFFFF' }} />
          <View
            className="absolute right-3 top-3 rounded-full border"
            style={{
              width: 24,
              height: 24,
              borderColor: '#9CA3AF',
            }}
          />
        </View>

        <View className="flex-1 justify-end px-3 pb-4">
          <View
            className="items-center justify-center border"
            style={{
              height: 24,
              borderColor: previewTheme.accent,
            }}
          >
            <Text
              className="text-[6px] font-bold uppercase"
              style={{ color: previewTheme.accent, letterSpacing: 1 }}
            >
              BTN
            </Text>
          </View>
        </View>
      </View>
    );
  }

  return (
    <View
      className="h-28 items-center justify-center overflow-hidden border-b"
      style={{
        backgroundColor: isLight ? '#F5F5F4' : '#091509',
        borderBottomColor: isLight ? '#E5E7EB' : '#16311D',
      }}
    >
      <View
        className="rounded-[8px] p-3"
        style={{
          width: '78%',
          height: '66%',
          backgroundColor: isLight ? '#FAFAF9' : '#132618',
          borderWidth: 1,
          borderColor: isLight ? '#E5E7EB' : '#0E1A10',
        }}
      >
        <View
          className="h-2 rounded-full"
          style={{
            width: '48%',
            backgroundColor: isLight ? '#133F17' : 'rgba(255,255,255,0.14)',
          }}
        />
        <View
          className="mt-auto rounded-[4px]"
          style={{
            width: '64%',
            height: 26,
            backgroundColor: isLight ? '#174E1D' : '#1B4F1A',
          }}
        />
      </View>
    </View>
  );
}

export function ProfileAppearanceOptionCard({
  description,
  isTablet = false,
  label,
  onPress,
  selected,
  theme,
  value,
}: ProfileAppearanceOptionCardProps) {
  const isContrast = value === 'highContrastDark' || value === 'highContrastLight';
  const title = isContrast ? 'High Contrast' : label;

  return (
    <Pressable
      testID={`profile-appearance-option-${value}`}
      onPress={onPress}
      className="mb-4 overflow-hidden rounded-[12px]"
      style={{
        width: '47.5%',
        backgroundColor: theme.surface,
        borderWidth: selected ? 3 : 1,
        borderColor: selected ? theme.accent : theme.surfaceBorder,
      }}
    >
      <View>
        <ThemePreview value={value} />

        <View
          className="absolute right-3 top-3 items-center justify-center rounded-full"
          style={{
            width: 24,
            height: 24,
            backgroundColor: selected ? theme.accent : theme.surface,
            borderWidth: 2,
            borderColor: selected ? theme.accent : theme.textSecondary,
          }}
        >
          {selected ? <Feather name="check" size={14} color={theme.accentText} /> : null}
        </View>
      </View>

      <View
        style={{
          paddingBottom: isTablet ? 18 : 16,
          paddingHorizontal: isTablet ? 14 : 12,
          paddingTop: isTablet ? 14 : 12,
        }}
      >
        <View className="flex-row items-start justify-between">
          <View className="mr-2 flex-1">
            <Text
              className="font-bold"
              style={{
                color: theme.textPrimary,
                fontSize: isTablet ? 15 : 14,
                lineHeight: isTablet ? 20 : 18,
              }}
            >
              {title}
            </Text>
            {isContrast ? (
              <Text
                className="font-bold"
                style={{
                  color: theme.textPrimary,
                  fontSize: isTablet ? 15 : 14,
                  lineHeight: isTablet ? 20 : 18,
                }}
              >
                {value === 'highContrastDark' ? 'Dark' : 'Light'}
              </Text>
            ) : null}
          </View>

          {isContrast ? (
            <MaterialCommunityIcons name="circle-half-full" size={20} color={theme.textSecondary} />
          ) : null}
        </View>

        <Text
          className="mt-1"
          style={{
            color: theme.textSecondary,
            fontSize: isTablet ? 13 : 12,
            lineHeight: isTablet ? 18 : 16,
          }}
        >
          {description}
        </Text>
      </View>
    </Pressable>
  );
}
