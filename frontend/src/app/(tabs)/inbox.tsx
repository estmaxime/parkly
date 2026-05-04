import { MaterialCommunityIcons } from '@expo/vector-icons';
import { useFocusEffect } from '@react-navigation/native';
import { Image } from 'expo-image';
import { type Href, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useMemo, useState } from 'react';
import { FlatList, Pressable, Text, TextInput, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { ChatConnectionWarning } from '@/components/chat/chat-connection-warning';
import { ScreenErrorState } from '@/components/ui/screen-error-state';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import type { ChatThread } from '@/services/chat';
import { getChatRepository } from '@/services/chat';
import { formatInboxTimestamp, getInitials } from '@/utils/chat';
import { normalizeError } from '@/utils/error';

type InboxFilter = 'all' | 'unread';

const FILTERS: { label: string; value: InboxFilter }[] = [
  { label: 'All', value: 'all' },
  { label: 'Unread', value: 'unread' },
];

export default function InboxScreen() {
  const router = useRouter();
  const { theme } = useParklyTheme();
  const chatRepository = useMemo(() => getChatRepository(), []);
  const [activeFilter, setActiveFilter] = useState<InboxFilter>('all');
  const [searchQuery, setSearchQuery] = useState('');
  const [threads, setThreads] = useState<ChatThread[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [connectionState, setConnectionState] = useState<
    'connected' | 'connecting' | 'disconnected'
  >('connected');

  const loadThreads = useCallback(async () => {
    try {
      setIsLoading(true);
      setErrorMessage(null);
      const nextThreads = await chatRepository.listThreads();
      setThreads(nextThreads);
    } catch (error) {
      setErrorMessage(normalizeError(error).message);
    } finally {
      setIsLoading(false);
    }
  }, [chatRepository]);

  useFocusEffect(
    useCallback(() => {
      void loadThreads();
      return chatRepository.subscribe((event) => {
        if (event.type === 'presence_changed') {
          setThreads((currentThreads) =>
            currentThreads.map((thread) =>
              event.userId && event.isOnline != null && thread.participant.id === event.userId
                ? {
                    ...thread,
                    participant: {
                      ...thread.participant,
                      isOnline: event.isOnline,
                    },
                  }
                : thread,
            ),
          );
          return;
        }

        if (event.type === 'connection_changed') {
          setConnectionState(event.state);
          if (event.state === 'connected') {
            void loadThreads();
          }
          return;
        }

        if (event.type === 'threads_changed') {
          void loadThreads();
        }
      });
    }, [chatRepository, loadThreads]),
  );

  const normalizedQuery = searchQuery.trim().toLowerCase();
  const filteredThreads = useMemo(
    () =>
      threads.filter((thread) => {
        const latestMessage = thread.messages[thread.messages.length - 1];
        const latestPreview = latestMessage?.content ?? '';
        const matchesFilter = activeFilter === 'all' || thread.unreadCount > 0;
        const matchesSearch =
          normalizedQuery.length === 0 ||
          thread.participant.name.toLowerCase().includes(normalizedQuery) ||
          latestPreview.toLowerCase().includes(normalizedQuery) ||
          thread.location.toLowerCase().includes(normalizedQuery);

        return matchesFilter && matchesSearch;
      }),
    [activeFilter, normalizedQuery, threads],
  );

  const emptyState = isLoading ? (
    <View className="flex-1 items-center justify-center gap-3 px-6">
      <Text className="text-[18px] font-semibold leading-6" style={{ color: theme.textPrimary }}>
        Loading conversations...
      </Text>
      <Text
        className="max-w-[280px] text-center text-[14px] leading-5"
        style={{ color: theme.textSecondary }}
      >
        Fetching your latest conversations.
      </Text>
    </View>
  ) : errorMessage ? (
    <ScreenErrorState
      testID="inbox-error-state"
      title={connectionState === 'disconnected' ? 'No connection' : 'Unable to load inbox'}
      message={
        connectionState === 'disconnected'
          ? 'Your inbox will load when chat reconnects. Cached chats stay available after they have loaded once.'
          : errorMessage
      }
      actionLabel="Try again"
      actionTestID="inbox-retry-button"
      onAction={() => void loadThreads()}
    />
  ) : (
    <View className="flex-1 items-center justify-center gap-3 px-6">
      <Text className="text-[18px] font-semibold leading-6" style={{ color: theme.textPrimary }}>
        No chats found
      </Text>
      <Text
        className="max-w-[280px] text-center text-[14px] leading-5"
        style={{ color: theme.textSecondary }}
      >
        Try a different search term or switch back to all conversations.
      </Text>
    </View>
  );

  return (
    <SafeAreaView
      testID="inbox-screen"
      className="flex-1"
      style={{ backgroundColor: theme.background }}
      edges={['top']}
    >
      <StatusBar style={theme.statusBarStyle} />
      <FlatList
        data={filteredThreads}
        keyExtractor={(item) => item.conversation.id}
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={{
          flexGrow: 1,
          paddingBottom: 28,
        }}
        ItemSeparatorComponent={() => <View className="h-7" />}
        renderItem={({ item }) => {
          const latestMessage = item.messages[item.messages.length - 1];
          const preview = latestMessage?.content ?? 'No messages yet';
          const timestamp = latestMessage
            ? formatInboxTimestamp(latestMessage.sentAt)
            : formatInboxTimestamp(item.conversation.updatedAt);
          const isUnread = item.unreadCount > 0;

          return (
            <Pressable
              testID={`inbox-thread-${item.conversation.id}`}
              onPress={() => router.push(`/chat/${item.conversation.id}` as Href)}
              className="flex-row gap-4 px-4 active:opacity-85"
            >
              <View className="relative">
                <View
                  className="h-12 w-12 items-center justify-center overflow-hidden rounded-full"
                  style={{ backgroundColor: item.participant.avatarColor }}
                >
                  {item.participant.avatarUrl ? (
                    <Image
                      key={item.participant.avatarUrl}
                      source={{ uri: item.participant.avatarUrl }}
                      contentFit="cover"
                      cachePolicy="none"
                      style={{
                        width: 48,
                        height: 48,
                        borderRadius: 24,
                      }}
                    />
                  ) : (
                    <Text
                      className="text-[17px] font-bold tracking-[0.2px]"
                      style={{ color: theme.accentText }}
                    >
                      {getInitials(item.participant.name)}
                    </Text>
                  )}
                </View>
                {item.participant.isOnline ? (
                  <View
                    className="absolute -bottom-[1px] -right-[1px] h-3 w-3 rounded-full border-2"
                    style={{ backgroundColor: theme.accent, borderColor: theme.background }}
                  />
                ) : null}
              </View>

              <View className="flex-1 gap-1">
                <View className="flex-row items-center justify-between gap-3">
                  <Text
                    numberOfLines={1}
                    className="flex-1 text-[16px] font-bold leading-6"
                    style={{ color: theme.textPrimary }}
                  >
                    {item.participant.name}
                  </Text>
                  <Text
                    className="text-[12px] font-medium leading-4"
                    style={{ color: isUnread ? theme.accent : theme.textSecondary }}
                  >
                    {timestamp}
                  </Text>
                </View>

                <View className="flex-row items-center gap-3">
                  <Text
                    numberOfLines={1}
                    className="flex-1 text-[14px] leading-5"
                    style={{
                      color: isUnread ? theme.textPrimary : theme.textSecondary,
                      fontWeight: isUnread ? '500' : '400',
                    }}
                  >
                    {preview}
                  </Text>

                  {isUnread ? (
                    <View
                      className="min-w-5 rounded-full px-[6px] py-[5px]"
                      style={{ backgroundColor: theme.accent }}
                    >
                      <Text
                        className="text-center text-[10px] font-bold leading-[10px]"
                        style={{ color: theme.accentText }}
                      >
                        {item.unreadCount}
                      </Text>
                    </View>
                  ) : null}
                </View>

                {item.location ? (
                  <View className="flex-row items-center gap-1">
                    <MaterialCommunityIcons
                      name="map-marker-outline"
                      size={12}
                      color={theme.textSecondary}
                    />
                    <Text
                      numberOfLines={1}
                      className="flex-1 text-[12px] leading-4"
                      style={{ color: theme.textSecondary }}
                    >
                      {item.location}
                    </Text>
                  </View>
                ) : null}
              </View>
            </Pressable>
          );
        }}
        ListHeaderComponent={
          <View className="pb-7">
            <View className="items-center px-4 pb-[13px] pt-3">
              <Text
                className="text-[18px] font-bold leading-7"
                style={{ color: theme.textPrimary }}
              >
                Inbox
              </Text>
            </View>

            <View className="gap-[14px] px-4">
              <View
                className="min-h-[42px] flex-row items-center gap-[10px] rounded-[8px] px-3"
                style={{ backgroundColor: theme.surface }}
              >
                <MaterialCommunityIcons name="magnify" size={20} color={theme.textSecondary} />
                <TextInput
                  value={searchQuery}
                  onChangeText={setSearchQuery}
                  placeholder="Search chats"
                  placeholderTextColor={theme.textSecondary}
                  selectionColor={theme.accent}
                  className="flex-1 py-[10px] text-[16px]"
                  style={{ color: theme.textPrimary }}
                />
              </View>

              <View className="flex-row gap-2">
                {FILTERS.map((filter) => {
                  const isActive = activeFilter === filter.value;

                  return (
                    <Pressable
                      key={filter.value}
                      onPress={() => setActiveFilter(filter.value)}
                      className="min-h-[34px] items-center justify-center rounded-full px-4 active:opacity-85"
                      style={{
                        backgroundColor: isActive ? theme.accent : theme.surface,
                      }}
                    >
                      <Text
                        className="text-[14px] leading-5"
                        style={{
                          color: isActive ? theme.accentText : theme.textPrimary,
                          fontWeight: isActive ? '700' : '500',
                        }}
                      >
                        {filter.label}
                      </Text>
                    </Pressable>
                  );
                })}
              </View>

              {connectionState !== 'connected' ? (
                <ChatConnectionWarning connectionState={connectionState} />
              ) : null}
            </View>
          </View>
        }
        ListEmptyComponent={emptyState}
      />
    </SafeAreaView>
  );
}
