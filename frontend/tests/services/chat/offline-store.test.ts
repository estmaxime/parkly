import AsyncStorage from '@react-native-async-storage/async-storage';

import { loadPersistedChatState, savePersistedChatState } from '@/services/chat/offline-store';
import type { ChatThread } from '@/services/chat/types';

const STORAGE_KEY = 'parkly.chat.offline.user-1';

const THREAD: ChatThread = {
  conversation: {
    id: 123 as never,
    user1Id: 456 as never,
    user2Id: 789 as never,
    createdAt: '2026-04-18T09:00:00.000Z',
    updatedAt: '2026-04-18T10:00:00.000Z',
  },
  participant: {
    id: 'user-2',
    name: 'Sarah Miller',
    shortName: 'Sarah M.',
    initials: 'SM',
    avatarColor: '#abc123',
    avatarUrl: null,
    photoId: null,
    isOnline: false,
  },
  location: '',
  unreadCount: 0,
  hasMoreMessages: 1 as never,
  loadedMessageCount: Number.NaN,
  messages: [
    {
      id: 111 as never,
      conversationId: 123 as never,
      senderId: 456 as never,
      content: 'Hello',
      status: 'sent',
      sentAt: '2026-04-18T09:30:00.000Z',
      isEdited: false,
    },
  ],
};

describe('chat offline store', () => {
  beforeEach(async () => {
    await AsyncStorage.clear();
    jest.clearAllMocks();
  });

  it('returns empty persisted state when nothing is stored', async () => {
    await expect(loadPersistedChatState('user-1')).resolves.toEqual({
      pendingOperations: [],
      threads: [],
    });
  });

  it('filters invalid operations and normalizes persisted threads', async () => {
    await AsyncStorage.setItem(
      STORAGE_KEY,
      JSON.stringify({
        pendingOperations: [
          {
            kind: 'send',
            clientMessageId: 'local-missing-base',
            content: 'Missing base fields',
            senderId: 'user-1',
          },
          {
            id: 'send-1',
            kind: 'send',
            clientMessageId: 'local-1',
            content: 'Queued send',
            conversationId: 'conversation-1',
            createdAt: '2026-04-18T10:00:00.000Z',
            senderId: 'user-1',
          },
          {
            id: 'edit-1',
            kind: 'edit',
            content: 'Queued edit',
            conversationId: 'conversation-1',
            createdAt: '2026-04-18T10:01:00.000Z',
            messageId: 'message-1',
            senderId: 'user-1',
          },
          {
            id: 'delete-1',
            kind: 'delete',
            conversationId: 'conversation-1',
            createdAt: '2026-04-18T10:02:00.000Z',
            messageId: 'message-1',
            senderId: 'user-1',
          },
          {
            id: 'read-1',
            kind: 'mark_read',
            conversationId: 'conversation-1',
            createdAt: '2026-04-18T10:03:00.000Z',
            messageIds: ['message-2'],
          },
          {
            id: 'read-broken',
            kind: 'mark_read',
            conversationId: 'conversation-1',
            createdAt: '2026-04-18T10:04:00.000Z',
            messageIds: ['message-2', 2],
          },
          {
            id: 'unknown-kind',
            kind: 'unknown',
            conversationId: 'conversation-1',
            createdAt: '2026-04-18T10:05:00.000Z',
          },
          {
            id: 'broken-1',
            kind: 'send',
            conversationId: 'conversation-1',
            createdAt: '2026-04-18T10:04:00.000Z',
          },
          null,
        ],
        threads: [THREAD],
      }),
    );

    await expect(loadPersistedChatState('user-1')).resolves.toEqual({
      pendingOperations: [
        expect.objectContaining({ id: 'send-1' }),
        expect.objectContaining({ id: 'edit-1' }),
        expect.objectContaining({ id: 'delete-1' }),
        expect.objectContaining({ id: 'read-1' }),
      ],
      threads: [
        expect.objectContaining({
          conversation: expect.objectContaining({
            id: '123',
            user1Id: '456',
            user2Id: '789',
          }),
          hasMoreMessages: true,
          loadedMessageCount: 1,
          messages: [
            expect.objectContaining({
              id: '111',
              conversationId: '123',
              senderId: '456',
            }),
          ],
        }),
      ],
    });
  });

  it('falls back when operation and thread collections are not arrays', async () => {
    await AsyncStorage.setItem(
      STORAGE_KEY,
      JSON.stringify({
        pendingOperations: {},
        threads: {},
      }),
    );

    await expect(loadPersistedChatState('user-1')).resolves.toEqual({
      pendingOperations: [],
      threads: [],
    });
  });

  it('returns empty state when stored JSON is invalid or malformed', async () => {
    await AsyncStorage.setItem(STORAGE_KEY, '{invalid-json');

    await expect(loadPersistedChatState('user-1')).resolves.toEqual({
      pendingOperations: [],
      threads: [],
    });
  });

  it('saves persisted chat state under the user-specific key', async () => {
    const state = {
      pendingOperations: [],
      threads: [THREAD],
    };

    await savePersistedChatState('user-1', state);

    await expect(AsyncStorage.getItem(STORAGE_KEY)).resolves.toBe(JSON.stringify(state));
  });
});
