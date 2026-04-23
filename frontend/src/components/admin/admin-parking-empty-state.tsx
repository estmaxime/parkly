import { MaterialCommunityIcons } from '@expo/vector-icons';
import { Text, View } from 'react-native';

type AdminParkingEmptyStateProps = {
  isSearching: boolean;
};

export function AdminParkingEmptyState({ isSearching }: AdminParkingEmptyStateProps) {
  return (
    <View testID="admin-parkings-empty" className="flex-1 items-center justify-center px-6 pb-24">
      <View
        className="mb-6 size-24 items-center justify-center rounded-full"
        style={{ backgroundColor: 'rgba(255,255,255,0.02)' }}
      >
        <MaterialCommunityIcons name="parking" size={32} color="rgba(56,255,20,0.08)" />
      </View>
      <Text className="text-center text-[20px] font-bold text-parkly-text-primary">
        {isSearching ? 'No parking spots found' : 'No parking spots yet'}
      </Text>
      <Text
        className="mt-2 max-w-[280px] text-center text-[14px] text-parkly-text-secondary"
        style={{ lineHeight: 20 }}
      >
        {isSearching
          ? 'Try another search term to find a parking listing.'
          : 'When you add parking listings, they will appear here.'}
      </Text>
    </View>
  );
}
