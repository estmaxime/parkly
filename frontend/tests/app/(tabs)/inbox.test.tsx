import { configureStore } from '@reduxjs/toolkit';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import InboxScreen from '@/app/(tabs)/inbox';
import type { ChatRepositoryEvent, ChatRepositoryListener, ChatThread } from '@/services/chat';
import { authReducer } from '@/store/slices/auth-slice';
import { themeReducer } from '@/store/slices/theme-slice';

const mockPush = jest.fn();
const mockListThreads = jest.fn();
const mockSubscribe = jest.fn();
const mockUnsubscribe = jest.fn();
let listeners: ChatRepositoryListener[] = [];

jest.mock('expo-image', () => ({
  Image: 'Image',
}));

jest.mock('expo-router', () => ({
  useRouter: () => ({ push: mockPush }),
}));

jest.mock('@react-navigation/native', () => {
  const actual = jest.requireActual<typeof import('@react-navigation/native')>(
    '@react-navigation/native',
  );

  return {
    ...actual,
    useFocusEffect: (callback: () => void | (() => void)) => {
      const React = jest.requireActual('react') as typeof import('react');

      React.useEffect(() => callback(), [callback]);
    },
  };
});

jest.mock('@/services/chat', () => ({
  getChatRepository: () => ({
    listThreads: (...args: unknown[]) => mockListThreads(...args),
    subscribe: (...args: unknown[]) => mockSubscribe(...args),
  }),
}));

const THREADS: ChatThread[] = [
  {
    conversation: {
      id: 'conversation-1',
      user1Id: 'user-1',
      user2Id: 'host-1',
      createdAt: '2026-05-21T10:00:00Z',
      updatedAt: '2026-05-21T10:30:00Z',
    },
    hasMoreMessages: false,
    loadedMessageCount: 1,
    location: 'Downtown Garage',
    messages: [
      {
        id: 'message-1',
        conversationId: 'conversation-1',
        senderId: 'host-1',
        content: 'Gate code is 1234',
        isEdited: false,
        sentAt: new Date().toISOString(),
        status: 'read',
      },
    ],
    participant: {
      id: 'host-1',
      avatarColor: '#123456',
      avatarUrl: 'https://cdn.test/avatar.png',
      initials: 'AR',
      isOnline: true,
      name: 'Alex Rivera',
      photoId: null,
      shortName: 'Alex R.',
    },
    unreadCount: 2,
  },
  {
    conversation: {
      id: 'conversation-2',
      user1Id: 'user-1',
      user2Id: 'host-2',
      createdAt: '2026-05-20T10:00:00Z',
      updatedAt: '2026-05-20T10:30:00Z',
    },
    hasMoreMessages: false,
    loadedMessageCount: 0,
    location: '',
    messages: [],
    participant: {
      id: 'host-2',
      avatarColor: '#654321',
      avatarUrl: null,
      initials: 'JM',
      isOnline: false,
      name: 'Jordan Miles',
      photoId: null,
      shortName: 'Jordan M.',
    },
    unreadCount: 0,
  },
];

function renderInbox() {
  const store = configureStore({
    reducer: { auth: authReducer, theme: themeReducer },
    preloadedState: {
      auth: {
        status: 'authenticated' as const,
        user: {
          id: 'user-1',
          email: 'user@parkly.app',
          firstname: 'Test',
          lastname: 'User',
          role: 'normal_user' as const,
        },
        accessToken: 'token',
        refreshToken: 'refresh',
        profileModePreferences: {},
        error: null,
        isHydrated: true,
      },
      theme: {
        appearancePreference: 'dark' as const,
        hasCustomAppearancePreference: false,
      },
    },
  });

  return render(
    <Provider store={store}>
      <InboxScreen />
    </Provider>,
  );
}

function emit(event: ChatRepositoryEvent): void {
  act(() => {
    listeners.forEach((listener) => listener(event));
  });
}

describe('InboxScreen', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    listeners = [];
    mockListThreads.mockResolvedValue(THREADS);
    mockSubscribe.mockImplementation((listener: ChatRepositoryListener) => {
      listeners.push(listener);
      return mockUnsubscribe;
    });
  });

  it('renders loading while conversations are pending', () => {
    mockListThreads.mockReturnValueOnce(new Promise(() => undefined));

    renderInbox();

    expect(screen.getByText('Loading conversations...')).toBeTruthy();
  });

  it('renders thread rows, filters unread chats, searches, and routes to chat', async () => {
    const { unmount } = renderInbox();

    await waitFor(() => {
      expect(screen.getByTestId('inbox-thread-conversation-1')).toBeTruthy();
      expect(screen.getByTestId('inbox-thread-conversation-2')).toBeTruthy();
    });

    expect(screen.getByText('Gate code is 1234')).toBeTruthy();
    expect(screen.getByText('No messages yet')).toBeTruthy();
    expect(screen.getByText('JM')).toBeTruthy();
    expect(screen.getByText('2')).toBeTruthy();

    fireEvent.press(screen.getByTestId('inbox-thread-conversation-1'));
    expect(mockPush).toHaveBeenCalledWith('/chat/conversation-1');

    fireEvent.press(screen.getByText('Unread'));
    expect(screen.getByTestId('inbox-thread-conversation-1')).toBeTruthy();
    expect(screen.queryByTestId('inbox-thread-conversation-2')).toBeNull();

    fireEvent.changeText(screen.getByPlaceholderText('Search chats'), 'downtown');
    expect(screen.getByTestId('inbox-thread-conversation-1')).toBeTruthy();

    fireEvent.changeText(screen.getByPlaceholderText('Search chats'), 'missing');
    expect(screen.getByText('No chats found')).toBeTruthy();

    unmount();
    expect(mockUnsubscribe).toHaveBeenCalledTimes(1);
  });

  it('responds to chat repository events', async () => {
    renderInbox();

    await waitFor(() => {
      expect(screen.getByTestId('inbox-thread-conversation-1')).toBeTruthy();
    });

    emit({ type: 'presence_changed', userId: 'host-1', isOnline: false });
    emit({ type: 'presence_changed' });
    emit({ type: 'connection_changed', state: 'connecting' });
    emit({
      type: 'message_received',
      content: 'New message',
      conversationId: 'conversation-1',
      messageId: 'message-new',
      senderId: 'host-1',
      senderName: 'Alex Rivera',
    });

    expect(screen.getByTestId('chat-connection-warning')).toBeTruthy();
    expect(screen.getByText('Connecting to chat')).toBeTruthy();

    emit({ type: 'threads_changed', conversationId: 'conversation-1' });
    await waitFor(() => {
      expect(mockListThreads).toHaveBeenCalledTimes(2);
    });

    emit({ type: 'connection_changed', state: 'connected' });
    await waitFor(() => {
      expect(mockListThreads).toHaveBeenCalledTimes(3);
    });
  });

  it('shows a disconnected error state and retries loading', async () => {
    mockListThreads
      .mockRejectedValueOnce(new Error('Inbox offline'))
      .mockResolvedValueOnce(THREADS);

    renderInbox();

    await waitFor(() => {
      expect(screen.getByTestId('inbox-error-state')).toBeTruthy();
      expect(screen.getByText('Inbox offline')).toBeTruthy();
    });

    emit({ type: 'connection_changed', state: 'disconnected' });

    await waitFor(() => {
      expect(screen.getAllByText('No connection').length).toBeGreaterThan(0);
      expect(
        screen.getByText(
          'Your inbox will load when chat reconnects. Cached chats stay available after they have loaded once.',
        ),
      ).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('inbox-retry-button'));

    await waitFor(() => {
      expect(screen.getByTestId('inbox-thread-conversation-1')).toBeTruthy();
    });
  });
});
