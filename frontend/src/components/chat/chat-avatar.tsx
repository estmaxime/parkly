import { Text, View } from 'react-native';

import { ParklyTheme } from '@/constants/theme';

type ChatAvatarProps = {
  backgroundColor: string;
  initials: string;
  size: number;
};

export function ChatAvatar({ backgroundColor, initials, size }: ChatAvatarProps) {
  return (
    <View
      className="items-center justify-center rounded-full"
      style={{
        backgroundColor,
        height: size,
        width: size,
      }}
    >
      <Text
        className="font-bold tracking-[0.2px]"
        style={{
          color: ParklyTheme.accentText,
          fontSize: Math.max(12, size * 0.32),
        }}
      >
        {initials}
      </Text>
    </View>
  );
}
