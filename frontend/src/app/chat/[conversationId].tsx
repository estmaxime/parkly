import { MaterialCommunityIcons } from '@expo/vector-icons';
import { useFocusEffect } from '@react-navigation/native';
import { type Href, Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useMemo, useRef, useState } from 'react';
import {
  KeyboardAvoidingView,
  Platform,
  Pressable,
  ScrollView,
  Text,
  TextInput,
  View,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { ChatAvatar } from '@/components/chat/chat-avatar';
import { ChatConnectionWarning } from '@/components/chat/chat-connection-warning';
import { ParklyTheme } from '@/constants/theme';
import { MOCK_USER } from '@/services/auth/constants';
import { type ChatMessage, type ChatThread, getChatRepository } from '@/services/chat';
import { useAppSelector } from '@/store/hooks';
import { formatDateSeparator, formatMessageTimestamp } from '@/utils/chat';
import { normalizeError } from '@/utils/error';

export default function ChatScreen() {
  const router = useRouter();
  const params = useLocalSearchParams<{ conversationId?: string }>();
  const currentUserId = useAppSelector((state) => state.auth.user?.id) ?? MOCK_USER.id;
  const chatRepository = useMemo(() => getChatRepository(), []);
  const inputRef = useRef<TextInput>(null);
  const scrollViewRef = useRef<ScrollView>(null);
  const shouldScrollToBottomRef = useRef(true);
  const skipNextContentSizeChangeRef = useRef(false);

  const [thread, setThread] = useState<ChatThread | null>(null);
  const [draft, setDraft] = useState('');
  const [selectedMessageId, setSelectedMessageId] = useState<string | null>(null);
  const [editingMessageId, setEditingMessageId] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [isLoadingOlderMessages, setIsLoadingOlderMessages] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [connectionState, setConnectionState] = useState<
    'connected' | 'connecting' | 'disconnected'
  >('connecting');
  const conversationId = typeof params.conversationId === 'string' ? params.conversationId : null;

  const loadThread = useCallback(
    async (options?: { keepCurrentThreadOnError?: boolean }) => {
      if (!conversationId) {
        setThread(null);
        return;
      }

      try {
        setErrorMessage(null);
        const nextThread = await chatRepository.getThread(conversationId);
        shouldScrollToBottomRef.current = true;
        setThread(nextThread);
        setSelectedMessageId(null);

        if (
          nextThread.messages.some(
            (message) => message.senderId !== currentUserId && message.status !== 'read',
          )
        ) {
          void chatRepository.markConversationRead(conversationId);
        }
      } catch (error) {
        setErrorMessage(normalizeError(error).message);
        if (!options?.keepCurrentThreadOnError) {
          setThread(null);
        }
      }
    },
    [chatRepository, conversationId, currentUserId],
  );

  useFocusEffect(
    useCallback(() => {
      void loadThread();
      return chatRepository.subscribe((event) => {
        if (event.type === 'connection_changed') {
          setConnectionState(event.state);
          if (event.state === 'connected') {
            void loadThread({ keepCurrentThreadOnError: true });
          }
          return;
        }

        if (event.type === 'presence_changed') {
          setThread((currentThread) => {
            if (
              !currentThread ||
              !event.userId ||
              event.isOnline == null ||
              currentThread.participant.id !== event.userId
            ) {
              return currentThread;
            }

            return {
              ...currentThread,
              participant: {
                ...currentThread.participant,
                isOnline: event.isOnline,
              },
            };
          });
          return;
        }

        if (
          event.type === 'threads_changed' &&
          (!conversationId || !event.conversationId || event.conversationId === conversationId)
        ) {
          void loadThread({ keepCurrentThreadOnError: true });
        }
      });
    }, [chatRepository, conversationId, loadThread]),
  );

  const lastMessageTimestamp = useMemo(() => {
    if (!thread) {
      return new Date().toISOString();
    }

    return thread.messages[thread.messages.length - 1]?.sentAt ?? thread.conversation.updatedAt;
  }, [thread]);

  const hasPendingMessages = useMemo(
    () =>
      !!thread?.messages.some(
        (message) =>
          message.senderId === currentUserId &&
          message.syncState != null &&
          message.syncState !== 'synced',
      ),
    [currentUserId, thread],
  );

  const submitMessage = useCallback(async () => {
    if (!thread) {
      return;
    }

    const trimmedDraft = draft.trim();
    if (!trimmedDraft || isSubmitting) {
      return;
    }

    setIsSubmitting(true);
    setErrorMessage(null);

    try {
      if (editingMessageId) {
        const nextThread = await chatRepository.editMessage(
          thread.conversation.id,
          editingMessageId,
          currentUserId,
          trimmedDraft,
        );
        shouldScrollToBottomRef.current = true;
        setThread(nextThread);
        setDraft('');
        setEditingMessageId(null);
        setSelectedMessageId(null);
      } else {
        const nextThread = await chatRepository.sendMessage(
          thread.conversation.id,
          currentUserId,
          trimmedDraft,
        );
        shouldScrollToBottomRef.current = true;
        setThread(nextThread);
        setDraft('');
        setSelectedMessageId(null);
      }
    } catch (error) {
      setErrorMessage(normalizeError(error).message);
    } finally {
      setIsSubmitting(false);
    }
  }, [chatRepository, currentUserId, draft, editingMessageId, isSubmitting, thread]);

  const handleLoadOlderMessages = useCallback(async () => {
    if (!thread || !thread.hasMoreMessages || isLoadingOlderMessages) {
      return;
    }

    shouldScrollToBottomRef.current = false;
    skipNextContentSizeChangeRef.current = true;
    setIsLoadingOlderMessages(true);
    setErrorMessage(null);

    try {
      const nextThread = await chatRepository.loadOlderMessages(thread.conversation.id);
      setThread(nextThread);
      setSelectedMessageId(null);
    } catch (error) {
      setErrorMessage(normalizeError(error).message);
    } finally {
      setIsLoadingOlderMessages(false);
      shouldScrollToBottomRef.current = true;
    }
  }, [chatRepository, isLoadingOlderMessages, thread]);

  const handleEditMessage = useCallback((message: ChatMessage) => {
    setDraft(message.content);
    setEditingMessageId(message.id);
    setSelectedMessageId(null);
    inputRef.current?.focus();
  }, []);

  const handleDeleteMessage = useCallback(
    async (messageId: string) => {
      if (!thread) {
        return;
      }

      try {
        setErrorMessage(null);
        setIsSubmitting(true);
        const nextThread = await chatRepository.deleteMessage(
          thread.conversation.id,
          messageId,
          currentUserId,
        );
        shouldScrollToBottomRef.current = true;
        setThread(nextThread);
        setSelectedMessageId(null);
        if (editingMessageId === messageId) {
          setEditingMessageId(null);
          setDraft('');
        }
      } catch (error) {
        setErrorMessage(normalizeError(error).message);
      } finally {
        setIsSubmitting(false);
      }
    },
    [chatRepository, currentUserId, editingMessageId, thread],
  );

  const scrollToBottom = useCallback(() => {
    requestAnimationFrame(() => {
      scrollViewRef.current?.scrollToEnd({ animated: true });
    });
  }, []);

  const handleContentSizeChange = useCallback(() => {
    if (skipNextContentSizeChangeRef.current) {
      skipNextContentSizeChangeRef.current = false;
      return;
    }

    if (shouldScrollToBottomRef.current) {
      scrollToBottom();
    }
  }, [scrollToBottom]);

  if (!thread) {
    const isDisconnected = connectionState === 'disconnected';

    return (
      <SafeAreaView className="flex-1 bg-parkly-bg" edges={['top']}>
        <Stack.Screen options={{ headerShown: false }} />
        <StatusBar style="light" />
        <View className="flex-1 items-center justify-center gap-3 px-6">
          {isDisconnected ? (
            <View className="w-full max-w-[320px]">
              <ChatConnectionWarning connectionState={connectionState} />
            </View>
          ) : null}
          <Text className="text-[20px] font-semibold leading-7 text-parkly-text-primary">
            {isDisconnected ? 'No connection' : 'Conversation unavailable'}
          </Text>
          <Text className="max-w-[280px] text-center text-[14px] leading-5 text-parkly-text-secondary">
            {isDisconnected
              ? 'This chat needs to be opened online once before it can be used offline.'
              : (errorMessage ?? 'The selected conversation could not be loaded.')}
          </Text>
          <Pressable
            onPress={() => router.replace('/inbox')}
            className="rounded-full bg-parkly-accent px-[18px] py-[10px] active:opacity-85"
          >
            <Text
              className="text-[14px] font-bold leading-5"
              style={{ color: ParklyTheme.accentText }}
            >
              Back to Inbox
            </Text>
          </Pressable>
        </View>
      </SafeAreaView>
    );
  }

  return (
    <SafeAreaView className="flex-1 bg-parkly-bg" edges={['top']}>
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style="light" />
      <KeyboardAvoidingView
        behavior={Platform.select({ ios: 'padding', default: undefined })}
        keyboardVerticalOffset={Platform.select({ ios: 12, default: 0 })}
        className="flex-1"
      >
        <View className="flex-1 bg-parkly-bg">
          <View className="flex-row items-center justify-between border-b border-white/5 bg-parkly-surface px-4 pb-[17px] pt-4">
            <View className="flex-row items-center gap-2">
              <Pressable
                onPress={() => router.replace('/inbox')}
                className="h-8 w-8 items-center justify-center rounded-full active:opacity-85"
              >
                <MaterialCommunityIcons name="chevron-left" size={28} color="#ffffff" />
              </Pressable>

              <View className="flex-row items-center gap-3">
                <View className="relative">
                  <ChatAvatar
                    avatarUrl={thread.participant.avatarUrl}
                    backgroundColor={thread.participant.avatarColor}
                    initials={thread.participant.initials}
                    size={40}
                  />
                  {thread.participant.isOnline ? (
                    <View className="absolute -bottom-[1px] -right-[1px] h-3 w-3 rounded-full border-2 border-parkly-surface bg-parkly-accent" />
                  ) : null}
                </View>

                <View>
                  <Text className="text-[16px] font-bold leading-5 text-parkly-text-primary">
                    {thread.participant.shortName}
                  </Text>
                  <Text className="text-[12px] font-semibold leading-4 text-parkly-accent">
                    {thread.participant.isOnline ? 'Online' : 'Offline'}
                  </Text>
                </View>
              </View>
            </View>

            <Pressable
              onPress={() => router.push(`/call/${thread.conversation.id}` as Href)}
              className="h-8 w-8 items-center justify-center rounded-full active:opacity-85"
            >
              <MaterialCommunityIcons
                name="phone-outline"
                size={20}
                color={ParklyTheme.tabBarInactive}
              />
            </Pressable>
          </View>

          <ScrollView
            ref={scrollViewRef}
            keyboardShouldPersistTaps="handled"
            onContentSizeChange={handleContentSizeChange}
            contentContainerStyle={{
              flexGrow: 1,
              paddingHorizontal: 16,
              paddingTop: 24,
              paddingBottom: 24,
            }}
          >
            <View className="mb-8 self-center rounded-full bg-parkly-surface px-4 py-[10px]">
              <View className="flex-row items-center gap-2">
                <MaterialCommunityIcons name="shield-outline" size={14} color="#d0a209" />
                <Text className="max-w-[250px] text-center text-[11px] leading-4 text-parkly-text-secondary">
                  Keep communication inside ParkingRent for your safety.
                </Text>
              </View>
            </View>

            {thread.hasMoreMessages ? (
              <Pressable
                disabled={isLoadingOlderMessages}
                onPress={() => void handleLoadOlderMessages()}
                className="mb-6 self-center rounded-full bg-parkly-surface px-4 py-[9px] active:opacity-85"
                style={{ opacity: isLoadingOlderMessages ? 0.6 : 1 }}
              >
                <Text className="text-[12px] font-semibold leading-4 text-parkly-text-primary">
                  {isLoadingOlderMessages ? 'Loading earlier messages...' : 'Load earlier messages'}
                </Text>
              </Pressable>
            ) : null}

            <View className="mb-6 self-center rounded-full bg-parkly-surface px-3 py-1">
              <Text className="text-[12px] leading-4 tracking-[0.6px] text-parkly-text-secondary">
                {formatDateSeparator(lastMessageTimestamp)}
              </Text>
            </View>

            {thread.messages.map((message) => {
              const isOwnMessage = message.senderId === currentUserId;
              const isSelected = selectedMessageId === message.id;

              return (
                <View key={message.id} className={isOwnMessage ? 'mb-6 items-end' : 'mb-6'}>
                  <View className={isOwnMessage ? 'items-end' : 'flex-row items-end gap-2'}>
                    {!isOwnMessage ? (
                      <View className="pb-5">
                        <ChatAvatar
                          backgroundColor={thread.participant.avatarColor}
                          initials={thread.participant.initials}
                          size={24}
                        />
                      </View>
                    ) : null}

                    <View className={isOwnMessage ? 'items-end' : 'max-w-[279px]'}>
                      <Pressable
                        onLongPress={
                          isOwnMessage
                            ? () =>
                                setSelectedMessageId((current) =>
                                  current === message.id ? null : message.id,
                                )
                            : undefined
                        }
                        onPress={() => {
                          if (selectedMessageId) {
                            setSelectedMessageId(null);
                          }
                        }}
                        className={
                          isOwnMessage
                            ? 'max-w-[214px] rounded-bl-[16px] rounded-br-[16px] rounded-tl-[16px] rounded-tr-[2px] bg-parkly-accent px-4 py-3'
                            : 'rounded-bl-[16px] rounded-br-[16px] rounded-tl-[2px] rounded-tr-[16px] bg-parkly-surface px-[17px] py-[13px]'
                        }
                      >
                        <Text
                          className="text-[15px] leading-6"
                          style={{
                            color: isOwnMessage ? ParklyTheme.accentText : ParklyTheme.textPrimary,
                          }}
                        >
                          {message.content}
                        </Text>
                      </Pressable>

                      {isOwnMessage && isSelected ? (
                        <View className="mt-2 w-40 overflow-hidden rounded-xl bg-parkly-surface">
                          <Pressable
                            onPress={() => handleEditMessage(message)}
                            className="flex-row items-center gap-3 border-b border-white/5 px-4 py-3 active:opacity-85"
                          >
                            <MaterialCommunityIcons
                              name="pencil-outline"
                              size={14}
                              color={ParklyTheme.textSecondary}
                            />
                            <Text className="text-[14px] leading-5 text-parkly-text-primary">
                              Edit
                            </Text>
                          </Pressable>

                          <Pressable
                            onPress={() => void handleDeleteMessage(message.id)}
                            className="flex-row items-center gap-3 px-4 py-3 active:opacity-85"
                          >
                            <MaterialCommunityIcons
                              name="delete-outline"
                              size={14}
                              color="#f20c0e"
                            />
                            <Text className="text-[14px] leading-5 text-[#f20c0e]">Remove</Text>
                          </Pressable>
                        </View>
                      ) : null}

                      <View
                        className={
                          isOwnMessage
                            ? 'mt-1 flex-row items-center gap-1 pr-1'
                            : 'mt-1 flex-row items-center gap-1 pl-1'
                        }
                      >
                        <Text className="text-[10px] leading-[15px] text-parkly-text-secondary">
                          {formatMessageTimestamp(message.sentAt)}
                        </Text>
                        {isOwnMessage ? (
                          message.syncState && message.syncState !== 'synced' ? (
                            <MaterialCommunityIcons
                              name="clock-outline"
                              size={14}
                              color={ParklyTheme.textSecondary}
                            />
                          ) : (
                            <MaterialCommunityIcons
                              name="check-all"
                              size={14}
                              color={
                                message.status === 'read' ? '#34B7F1' : ParklyTheme.textSecondary
                              }
                            />
                          )
                        ) : null}
                      </View>
                    </View>
                  </View>
                </View>
              );
            })}
          </ScrollView>

          <View className="border-t border-white/5 bg-parkly-bg px-4 pb-6 pt-[17px]">
            {connectionState !== 'connected' || hasPendingMessages ? (
              <View className="mb-3">
                <ChatConnectionWarning
                  connectionState={connectionState}
                  hasPendingChanges={hasPendingMessages}
                />
              </View>
            ) : null}

            {!!errorMessage ? (
              <Text className="mb-3 text-[12px] leading-4 text-[#f20c0e]">{errorMessage}</Text>
            ) : null}

            <View className="flex-row items-end gap-3">
              <View className="min-h-12 flex-1 rounded-2xl bg-[#0b1b0d]">
                <TextInput
                  ref={inputRef}
                  multiline
                  textAlignVertical="top"
                  value={draft}
                  onChangeText={setDraft}
                  placeholder="Type a message..."
                  placeholderTextColor={ParklyTheme.textSecondary}
                  selectionColor={ParklyTheme.accent}
                  className="max-h-24 min-h-12 px-4 py-3 text-[16px] leading-6 text-parkly-text-primary"
                />
              </View>

              <Pressable
                disabled={draft.trim().length === 0 || isSubmitting}
                onPress={() => void submitMessage()}
                className="h-12 w-12 items-center justify-center rounded-full bg-parkly-accent active:opacity-85"
                style={{
                  opacity: draft.trim().length === 0 || isSubmitting ? 0.45 : 1,
                  shadowColor: '#19E66F',
                  shadowOpacity: 0.2,
                  shadowOffset: { width: 0, height: 10 },
                  shadowRadius: 15,
                }}
              >
                <MaterialCommunityIcons name="send" size={18} color={ParklyTheme.accentText} />
              </Pressable>
            </View>
          </View>
        </View>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}
