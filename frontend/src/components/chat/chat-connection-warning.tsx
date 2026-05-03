import { MaterialCommunityIcons } from '@expo/vector-icons';
import { Text, View } from 'react-native';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

type ChatConnectionState = 'connected' | 'connecting' | 'disconnected';

type ChatConnectionWarningProps = {
  connectionState: ChatConnectionState;
  hasPendingChanges?: boolean;
  testID?: string;
};

function getWarningCopy(connectionState: ChatConnectionState, hasPendingChanges: boolean) {
  if (connectionState === 'disconnected') {
    return {
      title: 'No connection',
      message: 'You can keep writing. Messages will send when you are back online.',
    };
  }

  if (connectionState === 'connecting') {
    return {
      title: 'Connecting to chat',
      message: 'New messages may take a moment to sync.',
    };
  }

  if (hasPendingChanges) {
    return {
      title: 'Syncing changes',
      message: 'Queued chat changes will finish sending in the background.',
    };
  }

  return null;
}

export function ChatConnectionWarning({
  connectionState,
  hasPendingChanges = false,
  testID = 'chat-connection-warning',
}: ChatConnectionWarningProps) {
  const { theme } = useParklyTheme();
  const copy = getWarningCopy(connectionState, hasPendingChanges);

  if (!copy) {
    return null;
  }

  return (
    <View
      testID={testID}
      className="rounded-[12px] border px-4 py-3"
      style={{
        backgroundColor: theme.warningBackground,
        borderColor: theme.warningBorder,
      }}
    >
      <View className="flex-row items-start">
        <MaterialCommunityIcons name="wifi-off" size={18} color={theme.warningIcon} />

        <View className="ml-3 flex-1">
          <Text className="text-[13px] font-bold leading-4" style={{ color: theme.textPrimary }}>
            {copy.title}
          </Text>
          <Text className="mt-1 text-[12px] leading-4" style={{ color: theme.textSecondary }}>
            {copy.message}
          </Text>
        </View>
      </View>
    </View>
  );
}
