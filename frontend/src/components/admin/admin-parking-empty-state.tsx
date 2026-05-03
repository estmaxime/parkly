import { MaterialCommunityIcons } from '@expo/vector-icons';
import { Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

type AdminParkingEmptyStateProps = {
  isSearching: boolean;
};

export function AdminParkingEmptyState({ isSearching }: AdminParkingEmptyStateProps) {
  const { theme } = useParklyTheme();

  return (
    <View testID="admin-parkings-empty" className="flex-1 items-center justify-center px-6 pb-24">
      <View
        className="mb-6 size-24 items-center justify-center rounded-full border"
        style={{
          backgroundColor: theme.surface,
          borderColor: theme.surfaceBorder,
        }}
      >
        <MaterialCommunityIcons name="parking" size={32} color={theme.accent} />
      </View>

      <Text
        className="text-center font-bold"
        style={{ color: theme.textPrimary, fontSize: 20, lineHeight: 28 }}
      >
        {isSearching ? 'No parking spots found' : 'No parking spots yet'}
      </Text>

      <Text
        className="mt-2 max-w-[280px] text-center"
        style={{ color: theme.textSecondary, fontSize: 14, lineHeight: 20 }}
      >
        {isSearching
          ? 'Try another search term to find a parking listing.'
          : 'When you add parking listings, they will appear here.'}
      </Text>
    </View>
  );
}
