import { Image } from 'expo-image';
import { Text, View } from 'react-native';

import { ParklyTheme } from '@/constants/theme';

type ChatAvatarProps = {
  avatarUrl?: string | null;
  backgroundColor: string;
  initials: string;
  size: number;
};

export function ChatAvatar({ avatarUrl, backgroundColor, initials, size }: ChatAvatarProps) {
  return (
    <View
      className="items-center justify-center overflow-hidden rounded-full"
      style={{
        width: size,
        height: size,
        borderRadius: size / 2,
        backgroundColor,
      }}
    >
      {avatarUrl ? (
        <Image
          key={avatarUrl}
          source={{ uri: avatarUrl }}
          contentFit="cover"
          cachePolicy="none"
          style={{
            width: size,
            height: size,
            borderRadius: size / 2,
          }}
        />
      ) : (
        <Text
          className="font-bold"
          style={{
            color: ParklyTheme.accentText,
            fontSize: Math.max(10, Math.round(size * 0.38)),
            lineHeight: Math.max(12, Math.round(size * 0.44)),
          }}
        >
          {initials}
        </Text>
      )}
    </View>
  );
}
