import { Image } from 'expo-image';
import { Text, View } from 'react-native';

export function ParkingDetailOwnerAvatar({
  avatarUrl,
  initials,
}: {
  avatarUrl: string | null;
  initials: string;
}) {
  if (avatarUrl) {
    return (
      <Image
        source={avatarUrl}
        contentFit="cover"
        style={{
          width: 48,
          height: 48,
          borderRadius: 999,
          borderWidth: 2,
          borderColor: '#112118',
        }}
      />
    );
  }

  return (
    <View
      className="size-12 items-center justify-center rounded-full"
      style={{ backgroundColor: '#284635' }}
    >
      <Text className="text-[14px] font-bold tracking-[0.3px] text-white">{initials}</Text>
    </View>
  );
}
