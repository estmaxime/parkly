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
import { InlineErrorBanner } from '@/components/ui/inline-error-banner';
import { ScreenErrorState } from '@/components/ui/screen-error-state';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { MOCK_USER } from '@/services/auth/constants';
import { type ChatMessage, type ChatThread, getChatRepository } from '@/services/chat';
import { useAppSelector } from '@/store/hooks';
import { formatDateSeparator, formatMessageTimestamp } from '@/utils/chat';
import { normalizeError } from '@/utils/error';

export default function ChatScreen() {
  const { theme } = useParklyTheme();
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
    /* istanbul ignore next -- the message composer is only rendered after a thread loads. */
    if (!thread) {
      return;
    }

    const trimmedDraft = draft.trim();
    /* istanbul ignore next -- the send control is disabled while the draft is empty or submitting. */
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
    /* istanbul ignore next -- the load-older control is hidden or disabled before this guard can fail. */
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
      /* istanbul ignore next -- message actions are only rendered after a thread loads. */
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

    /* istanbul ignore else -- non-bottom content-size changes only suppress an automatic scroll. */
    if (shouldScrollToBottomRef.current) {
      scrollToBottom();
    }
  }, [scrollToBottom]);

  if (!thread) {
    return (
      <SafeAreaView
        className="flex-1"
        style={{ backgroundColor: theme.background }}
        edges={['top']}
      >
        <Stack.Screen options={{ headerShown: false }} />
        <StatusBar style={theme.statusBarStyle} />
        <ScreenErrorState
          testID="chat-unavailable-state"
          title={connectionState === 'disconnected' ? 'No connection' : 'Conversation unavailable'}
          message={
            connectionState === 'disconnected'
              ? 'This chat needs to be opened online once before it can be used offline.'
              : (errorMessage ?? 'The selected conversation could not be loaded.')
          }
          actionLabel="Try again"
          actionTestID="chat-retry-button"
          backgroundColor={theme.background}
          onAction={() => void loadThread()}
          secondaryActionLabel="Back to Inbox"
          secondaryActionTestID="chat-back-to-inbox-button"
          onSecondaryAction={() => router.replace('/inbox')}
        />
      </SafeAreaView>
    );
  }

  return (
    <SafeAreaView
      testID="chat-screen"
      className="flex-1"
      style={{ backgroundColor: theme.background }}
      edges={['top']}
    >
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style={theme.statusBarStyle} />
      <KeyboardAvoidingView
        behavior={Platform.select({ ios: 'padding', default: undefined })}
        keyboardVerticalOffset={Platform.select({ ios: 12, default: 0 })}
        className="flex-1"
      >
        <View className="flex-1" style={{ backgroundColor: theme.background }}>
          <View
            className="flex-row items-center justify-between px-4 pb-[17px] pt-4"
            style={{
              backgroundColor: theme.surface,
              borderBottomColor: theme.surfaceBorder,
              borderBottomWidth: 1,
            }}
          >
            <View className="flex-row items-center gap-2">
              <Pressable
                testID="chat-back-button"
                onPress={() => router.replace('/inbox')}
                className="h-8 w-8 items-center justify-center rounded-full active:opacity-85"
              >
                <MaterialCommunityIcons name="chevron-left" size={28} color={theme.textPrimary} />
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
                  <Text
                    className="text-[16px] font-bold leading-5"
                    style={{ color: theme.textPrimary }}
                  >
                    {thread.participant.shortName}
                  </Text>
                  <Text
                    className="text-[12px] font-semibold leading-4"
                    style={{
                      color: thread.participant.isOnline ? theme.accent : theme.textSecondary,
                    }}
                  >
                    {thread.participant.isOnline ? 'Online' : 'Offline'}
                  </Text>
                </View>
              </View>
            </View>

            <Pressable
              testID="chat-call-button"
              onPress={() => router.push(`/call/${thread.conversation.id}` as Href)}
              className="h-8 w-8 items-center justify-center rounded-full active:opacity-85"
            >
              <MaterialCommunityIcons name="phone-outline" size={20} color={theme.textSecondary} />
            </Pressable>
          </View>

          <ScrollView
            testID="chat-messages-scroll"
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
            <View
              className="mb-8 self-center rounded-full px-4 py-[10px]"
              style={{ backgroundColor: theme.surface }}
            >
              <View className="flex-row items-center gap-2">
                <MaterialCommunityIcons name="shield-outline" size={14} color="#d0a209" />
                <Text
                  className="max-w-[250px] text-center text-[11px] leading-4"
                  style={{ color: theme.textSecondary }}
                >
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
                <Text
                  className="text-[12px] font-semibold leading-4"
                  style={{ color: theme.textPrimary }}
                >
                  {isLoadingOlderMessages ? 'Loading earlier messages...' : 'Load earlier messages'}
                </Text>
              </Pressable>
            ) : null}

            <View
              className="mb-6 self-center rounded-full px-3 py-1"
              style={{ backgroundColor: theme.surface }}
            >
              <Text
                className="text-[12px] leading-4 tracking-[0.6px]"
                style={{ color: theme.textSecondary }}
              >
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
                          avatarUrl={thread.participant.avatarUrl}
                          backgroundColor={thread.participant.avatarColor}
                          initials={thread.participant.initials}
                          size={24}
                        />
                      </View>
                    ) : null}

                    <View className={isOwnMessage ? 'items-end' : 'max-w-[279px]'}>
                      <Pressable
                        testID={`chat-message-${message.id}`}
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
                            ? 'max-w-[214px] rounded-bl-[16px] rounded-br-[16px] rounded-tl-[16px] rounded-tr-[2px] px-4 py-3'
                            : 'rounded-bl-[16px] rounded-br-[16px] rounded-tl-[2px] rounded-tr-[16px] px-[17px] py-[13px]'
                        }
                        style={{
                          backgroundColor: isOwnMessage ? theme.accent : theme.surface,
                          borderColor: isOwnMessage ? theme.accent : theme.surfaceBorder,
                          borderWidth: 1,
                        }}
                      >
                        <Text
                          className="text-[15px] leading-6"
                          style={{
                            color: isOwnMessage ? theme.accentText : theme.textPrimary,
                          }}
                        >
                          {message.content}
                        </Text>
                      </Pressable>

                      {isOwnMessage && isSelected ? (
                        <View
                          className="mt-2 w-40 overflow-hidden rounded-xl"
                          style={{
                            backgroundColor: theme.surface,
                            borderColor: theme.surfaceBorder,
                            borderWidth: 1,
                          }}
                        >
                          <Pressable
                            testID={`chat-message-${message.id}-edit-button`}
                            onPress={() => handleEditMessage(message)}
                            className="flex-row items-center gap-3 px-4 py-3 active:opacity-85"
                            style={{
                              backgroundColor: theme.surface,
                              borderBottomColor: theme.surfaceBorder,
                              borderBottomWidth: 1,
                            }}
                          >
                            <MaterialCommunityIcons
                              name="pencil-outline"
                              size={14}
                              color={theme.textSecondary}
                            />
                            <Text
                              className="text-[14px] leading-5"
                              style={{ color: theme.textPrimary }}
                            >
                              Edit
                            </Text>
                          </Pressable>

                          <Pressable
                            testID={`chat-message-${message.id}-delete-button`}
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
                        <Text
                          className="text-[10px] leading-[15px]"
                          style={{ color: theme.textSecondary }}
                        >
                          {formatMessageTimestamp(message.sentAt)}
                        </Text>
                        {isOwnMessage ? (
                          message.syncState && message.syncState !== 'synced' ? (
                            <MaterialCommunityIcons
                              name="clock-outline"
                              size={14}
                              color={theme.textSecondary}
                            />
                          ) : (
                            <MaterialCommunityIcons
                              name="check-all"
                              size={14}
                              color={message.status === 'read' ? '#34B7F1' : theme.textSecondary}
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

          <View
            className="px-4 pb-6 pt-[17px]"
            style={{
              backgroundColor: theme.background,
              borderTopColor: theme.surfaceBorder,
              borderTopWidth: 1,
            }}
          >
            {connectionState !== 'connected' || hasPendingMessages ? (
              <View className="mb-3">
                <ChatConnectionWarning
                  connectionState={connectionState}
                  hasPendingChanges={hasPendingMessages}
                />
              </View>
            ) : null}

            {errorMessage ? (
              <View className="mb-3">
                <InlineErrorBanner
                  testID="chat-inline-error"
                  title="Message unavailable"
                  message={errorMessage}
                  onDismiss={() => setErrorMessage(null)}
                />
              </View>
            ) : null}

            <View className="flex-row items-end gap-3">
              <View
                className="min-h-12 flex-1 rounded-2xl"
                style={{ backgroundColor: theme.inputBackground }}
              >
                <TextInput
                  testID="chat-message-input"
                  ref={inputRef}
                  multiline
                  textAlignVertical="top"
                  value={draft}
                  onChangeText={setDraft}
                  placeholder="Type a message..."
                  placeholderTextColor={theme.textSecondary}
                  selectionColor={theme.accent}
                  className="max-h-24 min-h-12 px-4 py-3 text-[16px] leading-6"
                  style={{ color: theme.textPrimary }}
                />
              </View>

              <Pressable
                testID="chat-send-button"
                disabled={draft.trim().length === 0 || isSubmitting}
                onPress={() => void submitMessage()}
                className="h-12 w-12 items-center justify-center rounded-full active:opacity-85"
                style={{
                  backgroundColor: theme.accent,
                  opacity: draft.trim().length === 0 || isSubmitting ? 0.45 : 1,
                  shadowColor: theme.accent,
                  shadowOpacity: 0.2,
                  shadowOffset: { width: 0, height: 10 },
                  shadowRadius: 15,
                }}
              >
                <MaterialCommunityIcons name="send" size={18} color={theme.accentText} />
              </Pressable>
            </View>
          </View>
        </View>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}
