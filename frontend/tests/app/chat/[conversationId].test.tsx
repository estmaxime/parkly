import { configureStore } from '@reduxjs/toolkit';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import ChatScreen from '@/app/chat/[conversationId]';
import type { ChatRepositoryEvent, ChatThread } from '@/services/chat';
import { authReducer } from '@/store/slices/auth-slice';
import { themeReducer } from '@/store/slices/theme-slice';

const CURRENT_USER_ID = 'user-1';
const PARTICIPANT_ID = 'host-1';

const mockReplace = jest.fn();
const mockPush = jest.fn();
const mockGetThread = jest.fn();
const mockSendMessage = jest.fn();
const mockEditMessage = jest.fn();
const mockDeleteMessage = jest.fn();
const mockLoadOlderMessages = jest.fn();
const mockMarkConversationRead = jest.fn();
const mockSubscribe = jest.fn();

let mockConversationId: string | undefined = 'conversation-1';
let chatListener: ((event: ChatRepositoryEvent) => void) | null = null;

jest.mock('expo-router', () => ({
  Stack: {
    Screen: () => null,
  },
  useLocalSearchParams: () => ({ conversationId: mockConversationId }),
  useRouter: () => ({
    push: mockPush,
    replace: mockReplace,
  }),
}));

jest.mock('@react-navigation/native', () => ({
  ...jest.requireActual('@react-navigation/native'),
  useFocusEffect: (callback: () => void | (() => void)) => {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    const React = require('react');
    React.useEffect(() => callback(), [callback]);
  },
}));

jest.mock('@/services/chat', () => ({
  getChatRepository: () => ({
    deleteMessage: mockDeleteMessage,
    editMessage: mockEditMessage,
    getThread: mockGetThread,
    loadOlderMessages: mockLoadOlderMessages,
    markConversationRead: mockMarkConversationRead,
    sendMessage: mockSendMessage,
    subscribe: mockSubscribe,
  }),
}));

function makeThread(overrides: Partial<ChatThread> = {}): ChatThread {
  const base: ChatThread = {
    conversation: {
      createdAt: '2026-04-20T10:00:00.000Z',
      id: 'conversation-1',
      updatedAt: '2026-04-20T10:04:00.000Z',
      user1Id: CURRENT_USER_ID,
      user2Id: PARTICIPANT_ID,
    },
    hasMoreMessages: true,
    loadedMessageCount: 2,
    location: 'Downtown garage',
    messages: [
      {
        id: 'message-1',
        conversationId: 'conversation-1',
        senderId: PARTICIPANT_ID,
        content: 'Gate is on the left.',
        status: 'delivered',
        sentAt: '2026-04-20T10:02:00.000Z',
        isEdited: false,
      },
      {
        id: 'message-2',
        conversationId: 'conversation-1',
        senderId: CURRENT_USER_ID,
        content: 'Thanks, I found it.',
        status: 'sent',
        sentAt: '2026-04-20T10:03:00.000Z',
        isEdited: false,
        syncState: 'pending_send',
      },
    ],
    participant: {
      avatarColor: '#F3C5B1',
      avatarUrl: null,
      id: PARTICIPANT_ID,
      initials: 'SM',
      isOnline: false,
      name: 'Sarah Miller',
      photoId: null,
      shortName: 'Sarah M.',
    },
    unreadCount: 1,
  };

  return {
    ...base,
    ...overrides,
  };
}

function renderChatScreen(options: { useMockUserFallback?: boolean } = {}) {
  const store = configureStore({
    reducer: {
      auth: authReducer,
      theme: themeReducer,
    },
    preloadedState: {
      auth: {
        accessToken: 'access-token',
        error: null,
        isHydrated: true,
        profileModePreferences: {},
        refreshToken: 'refresh-token',
        status: 'authenticated' as const,
        user: options.useMockUserFallback
          ? null
          : {
              email: 'user@parkly.app',
              firstname: 'Test',
              id: CURRENT_USER_ID,
              lastname: 'User',
              role: 'normal_user' as const,
            },
      },
      theme: {
        appearancePreference: 'dark' as const,
        hasCustomAppearancePreference: false,
      },
    },
  });

  return render(
    <Provider store={store}>
      <ChatScreen />
    </Provider>,
  );
}

describe('ChatScreen', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    chatListener = null;
    mockConversationId = 'conversation-1';
    const thread = makeThread();
    mockGetThread.mockResolvedValue(thread);
    mockSendMessage.mockResolvedValue({
      ...thread,
      messages: [
        ...thread.messages,
        {
          id: 'message-3',
          conversationId: 'conversation-1',
          senderId: CURRENT_USER_ID,
          content: 'New message',
          status: 'sent',
          sentAt: '2026-04-20T10:05:00.000Z',
          isEdited: false,
        },
      ],
    });
    mockEditMessage.mockResolvedValue({
      ...thread,
      messages: thread.messages.map((message) =>
        message.id === 'message-2'
          ? { ...message, content: 'Updated message', isEdited: true }
          : message,
      ),
    });
    mockDeleteMessage.mockResolvedValue({
      ...thread,
      messages: thread.messages.filter((message) => message.id !== 'message-2'),
    });
    mockLoadOlderMessages.mockResolvedValue({
      ...thread,
      hasMoreMessages: false,
      messages: [
        {
          id: 'message-0',
          conversationId: 'conversation-1',
          senderId: PARTICIPANT_ID,
          content: 'Earlier message',
          status: 'read',
          sentAt: '2026-04-20T09:58:00.000Z',
          isEdited: false,
        },
        ...thread.messages,
      ],
    });
    mockMarkConversationRead.mockResolvedValue(undefined);
    mockSubscribe.mockImplementation((listener) => {
      chatListener = listener;
      return jest.fn();
    });
  });

  it('renders the thread, marks unread host messages read, and routes header actions', async () => {
    renderChatScreen();

    await waitFor(() => {
      expect(screen.getByText('Sarah M.')).toBeTruthy();
      expect(screen.getByText('Gate is on the left.')).toBeTruthy();
    });

    expect(mockGetThread).toHaveBeenCalledWith('conversation-1');
    expect(mockMarkConversationRead).toHaveBeenCalledWith('conversation-1');

    fireEvent.press(screen.getByTestId('chat-back-button'));
    fireEvent.press(screen.getByTestId('chat-call-button'));

    expect(mockReplace).toHaveBeenCalledWith('/inbox');
    expect(mockPush).toHaveBeenCalledWith('/call/conversation-1');
  });

  it('sends, edits, deletes, and loads older messages', async () => {
    renderChatScreen();

    await screen.findByText('Thanks, I found it.');

    fireEvent.changeText(screen.getByTestId('chat-message-input'), ' New message ');
    fireEvent.press(screen.getByTestId('chat-send-button'));

    await waitFor(() => {
      expect(mockSendMessage).toHaveBeenCalledWith(
        'conversation-1',
        CURRENT_USER_ID,
        'New message',
      );
    });

    fireEvent(screen.getByTestId('chat-message-message-2'), 'longPress');
    fireEvent.press(screen.getByTestId('chat-message-message-2-edit-button'));
    fireEvent.changeText(screen.getByTestId('chat-message-input'), ' Updated message ');
    fireEvent.press(screen.getByTestId('chat-send-button'));

    await waitFor(() => {
      expect(mockEditMessage).toHaveBeenCalledWith(
        'conversation-1',
        'message-2',
        CURRENT_USER_ID,
        'Updated message',
      );
    });

    fireEvent(screen.getByTestId('chat-message-message-2'), 'longPress');
    fireEvent.press(screen.getByTestId('chat-message-message-2-delete-button'));

    await waitFor(() => {
      expect(mockDeleteMessage).toHaveBeenCalledWith(
        'conversation-1',
        'message-2',
        CURRENT_USER_ID,
      );
    });

    fireEvent.press(screen.getByText('Load earlier messages'));

    await waitFor(() => {
      expect(mockLoadOlderMessages).toHaveBeenCalledWith('conversation-1');
    });
  });

  it('clears selected message actions and deleting a message exits edit mode', async () => {
    renderChatScreen();

    await screen.findByText('Thanks, I found it.');

    fireEvent(screen.getByTestId('chat-message-message-2'), 'longPress');
    fireEvent(screen.getByTestId('chat-message-message-2'), 'longPress');
    expect(screen.queryByTestId('chat-message-message-2-edit-button')).toBeNull();

    fireEvent.press(screen.getByTestId('chat-message-message-1'));

    fireEvent(screen.getByTestId('chat-message-message-2'), 'longPress');
    expect(screen.getByTestId('chat-message-message-2-edit-button')).toBeTruthy();
    fireEvent.press(screen.getByTestId('chat-message-message-2'));
    expect(screen.queryByTestId('chat-message-message-2-edit-button')).toBeNull();

    fireEvent(screen.getByTestId('chat-message-message-2'), 'longPress');
    fireEvent.press(screen.getByTestId('chat-message-message-2-edit-button'));
    fireEvent(screen.getByTestId('chat-message-message-2'), 'longPress');
    fireEvent.press(screen.getByTestId('chat-message-message-2-delete-button'));

    await waitFor(() => {
      expect(mockDeleteMessage).toHaveBeenCalledWith(
        'conversation-1',
        'message-2',
        CURRENT_USER_ID,
      );
      expect(screen.getByTestId('chat-message-input').props.value).toBe('');
    });
  });

  it('handles scroll sizing paths and ignores empty sends', async () => {
    renderChatScreen();

    await screen.findByText('Sarah M.');

    fireEvent.press(screen.getByTestId('chat-send-button'));
    expect(mockSendMessage).not.toHaveBeenCalled();

    screen.getByTestId('chat-messages-scroll').props.onContentSizeChange();

    fireEvent.press(screen.getByText('Load earlier messages'));
    screen.getByTestId('chat-messages-scroll').props.onContentSizeChange();

    await waitFor(() => {
      expect(mockLoadOlderMessages).toHaveBeenCalledWith('conversation-1');
    });
  });

  it('responds to connection, presence, and thread subscription events', async () => {
    renderChatScreen();

    await screen.findByText('Sarah M.');

    await act(async () => {
      chatListener?.({ type: 'presence_changed', userId: PARTICIPANT_ID, isOnline: true });
    });
    expect(await screen.findByText('Online')).toBeTruthy();

    mockGetThread.mockClear();
    await act(async () => {
      chatListener?.({ type: 'connection_changed', state: 'connected' });
      chatListener?.({ type: 'threads_changed', conversationId: 'conversation-1' });
    });

    await waitFor(() => {
      expect(mockGetThread).toHaveBeenCalledWith('conversation-1');
    });
  });

  it('ignores unrelated subscription events and hides connection warnings once synced', async () => {
    const syncedThread = makeThread({
      hasMoreMessages: false,
      messages: [
        {
          id: 'message-read',
          conversationId: 'conversation-1',
          senderId: CURRENT_USER_ID,
          content: 'Read receipt message',
          status: 'read',
          sentAt: '2026-04-20T10:05:00.000Z',
          isEdited: false,
          syncState: 'synced',
        },
      ],
      unreadCount: 0,
    });
    mockGetThread.mockResolvedValue(syncedThread);

    renderChatScreen();

    await screen.findByText('Read receipt message');
    expect(mockMarkConversationRead).not.toHaveBeenCalled();

    await act(async () => {
      chatListener?.({ type: 'presence_changed', userId: 'other-user', isOnline: true });
      chatListener?.({ type: 'threads_changed', conversationId: 'other-conversation' });
      chatListener?.({ type: 'connection_changed', state: 'connected' });
    });

    await waitFor(() => {
      expect(screen.queryByTestId('chat-connection-warning')).toBeNull();
    });
  });

  it('keeps the loaded thread when a connected refresh fails', async () => {
    renderChatScreen();

    await screen.findByText('Sarah M.');

    mockGetThread.mockRejectedValueOnce(new Error('Refresh failed'));

    await act(async () => {
      chatListener?.({ type: 'connection_changed', state: 'connected' });
    });

    await waitFor(() => {
      expect(screen.getByText('Sarah M.')).toBeTruthy();
      expect(screen.getByText('Refresh failed')).toBeTruthy();
    });
  });

  it('falls back to the mock user id and conversation timestamp when needed', async () => {
    mockGetThread.mockResolvedValueOnce(
      makeThread({
        hasMoreMessages: false,
        messages: [],
        unreadCount: 0,
      }),
    );

    renderChatScreen({ useMockUserFallback: true });

    await waitFor(() => {
      expect(screen.getByText('Sarah M.')).toBeTruthy();
    });
    expect(mockMarkConversationRead).not.toHaveBeenCalled();
  });

  it('shows unavailable state and retries failed loads', async () => {
    mockGetThread.mockRejectedValueOnce(new Error('Offline'));

    renderChatScreen();

    await waitFor(() => {
      expect(screen.getByTestId('chat-unavailable-state')).toBeTruthy();
      expect(screen.getByText('Offline')).toBeTruthy();
    });

    mockGetThread.mockResolvedValueOnce(makeThread());
    fireEvent.press(screen.getByTestId('chat-retry-button'));

    await waitFor(() => {
      expect(screen.getByText('Sarah M.')).toBeTruthy();
    });
  });

  it('keeps the current thread while showing message operation errors', async () => {
    mockSendMessage.mockRejectedValueOnce(new Error('Send failed'));

    renderChatScreen();

    await screen.findByText('Sarah M.');

    fireEvent.changeText(screen.getByTestId('chat-message-input'), 'Hello');
    fireEvent.press(screen.getByTestId('chat-send-button'));

    await waitFor(() => {
      expect(screen.getByText('Send failed')).toBeTruthy();
    });

    fireEvent.press(screen.getByLabelText('Dismiss error'));
    expect(screen.queryByText('Send failed')).toBeNull();
  });

  it('shows load-older and delete operation errors', async () => {
    mockLoadOlderMessages.mockRejectedValueOnce(new Error('Older failed'));
    mockDeleteMessage.mockRejectedValueOnce(new Error('Delete failed'));

    renderChatScreen();

    await screen.findByText('Sarah M.');

    fireEvent.press(screen.getByText('Load earlier messages'));

    await waitFor(() => {
      expect(screen.getByText('Older failed')).toBeTruthy();
    });

    fireEvent.press(screen.getByLabelText('Dismiss error'));
    fireEvent(screen.getByTestId('chat-message-message-2'), 'longPress');
    fireEvent.press(screen.getByTestId('chat-message-message-2-delete-button'));

    await waitFor(() => {
      expect(screen.getByText('Delete failed')).toBeTruthy();
    });
  });

  it('shows disconnected unavailable copy when the connection event arrives without a thread', async () => {
    mockConversationId = undefined;

    renderChatScreen();

    await waitFor(() => {
      expect(screen.getByTestId('chat-unavailable-state')).toBeTruthy();
    });

    await act(async () => {
      chatListener?.({ type: 'connection_changed', state: 'disconnected' });
    });

    await waitFor(() => {
      expect(screen.getByText('No connection')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('chat-back-to-inbox-button'));
    expect(mockReplace).toHaveBeenCalledWith('/inbox');
  });
});
