import AsyncStorage from '@react-native-async-storage/async-storage';
import { waitFor } from '@testing-library/react-native';

import { HttpChatRepository } from '@/services/chat/http-chat-repository';
import type { RootState } from '@/store/store';

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_URL: 'https://api.parkly.test',
    EXPO_PUBLIC_CHAT_MODE: 'http',
  },
}));

const CURRENT_USER_ID = 'user-1';
const PARTICIPANT_ID = 'user-2';
const CONVERSATION_ID = 'conversation-1';

type MockJsonResponse = {
  attached?: unknown;
  error?: string | null;
  message?: string;
};

let websocketBehavior: 'open' | 'fail' = 'open';
let mockFetch: jest.Mock;

class MockWebSocket {
  static OPEN = 1;
  static CLOSED = 3;
  static instances: MockWebSocket[] = [];

  readyState = 0;
  onclose: ((event: unknown) => void) | null = null;
  onerror: ((event: unknown) => void) | null = null;
  onmessage: ((event: { data: string }) => void) | null = null;
  onopen: (() => void) | null = null;

  send = jest.fn();
  close = jest.fn(() => {
    this.readyState = MockWebSocket.CLOSED;
  });

  constructor(_url: string) {
    MockWebSocket.instances.push(this);

    Promise.resolve().then(() => {
      if (websocketBehavior === 'open') {
        this.readyState = MockWebSocket.OPEN;
        this.onopen?.();
        return;
      }

      this.readyState = MockWebSocket.CLOSED;
      this.onerror?.({ type: 'error' });
      this.onclose?.({ type: 'close' });
    });
  }
}

function createResponse(payload: MockJsonResponse, ok = true) {
  return {
    json: jest.fn(async () => payload),
    ok,
  } as const;
}

function createConversationDetails(
  messages: {
    id: string;
    senderId: string;
    content: string;
    status?: string;
    sentAt?: string;
  }[],
) {
  return {
    conversation: {
      id: CONVERSATION_ID,
      user1_id: CURRENT_USER_ID,
      user2_id: PARTICIPANT_ID,
      created_at: '2026-04-18T10:00:00.000Z',
      updated_at: '2026-04-18T10:10:00.000Z',
    },
    messages: messages.map((message, index) => ({
      id: message.id,
      conversation_id: CONVERSATION_ID,
      sender_id: message.senderId,
      content: message.content,
      status: message.status ?? 'read',
      sent_at: message.sentAt ?? new Date(Date.UTC(2026, 3, 18, 10, index, 0)).toISOString(),
      is_edited: false,
    })),
  };
}

function createState(): RootState {
  return {
    api: {} as RootState['api'],
    auth: {
      _persist: {
        rehydrated: true,
        version: -1,
      },
      accessToken: 'access-token',
      error: null,
      isHydrated: true,
      refreshToken: 'refresh-token',
      status: 'authenticated',
      user: {
        email: 'user@parkly.app',
        firstname: 'Test',
        id: CURRENT_USER_ID,
        lastname: 'User',
        role: 'normal_user',
      },
      profileModePreferences: {},
    },
    bookingReviews: {
      _persist: {
        rehydrated: true,
        version: -1,
      },
      reviewedBookingIdsByUser: {},
    },
    theme: {
      _persist: {
        rehydrated: true,
        version: -1,
      },
      appearancePreference: 'dark',
      hasCustomAppearancePreference: false,
    },
  };
}

async function flushMicrotasks() {
  await Promise.resolve();
  await Promise.resolve();
  await Promise.resolve();
}

beforeAll(() => {
  Object.assign(global, {
    WebSocket: MockWebSocket,
  });
});

beforeEach(async () => {
  await AsyncStorage.clear();
  websocketBehavior = 'open';
  MockWebSocket.instances = [];

  mockFetch = jest.fn(async (input: RequestInfo | URL) => {
    const url = String(input);

    if (url.endsWith(`/users/${PARTICIPANT_ID}`)) {
      return createResponse({
        attached: {
          firstname: 'Sarah',
          id: PARTICIPANT_ID,
          lastname: 'Miller',
        },
      });
    }

    if (url.includes('/api/chat/inbox')) {
      return createResponse({
        attached: [
          {
            id: CONVERSATION_ID,
            user1_id: CURRENT_USER_ID,
            user2_id: PARTICIPANT_ID,
            created_at: '2026-04-18T10:00:00.000Z',
            updated_at: '2026-04-18T10:10:00.000Z',
          },
        ],
      });
    }

    if (url.includes(`/api/chat/conversations/${CONVERSATION_ID}`)) {
      return createResponse({
        attached: createConversationDetails([
          {
            content: 'Initial remote message',
            id: 'remote-message-1',
            senderId: PARTICIPANT_ID,
          },
        ]),
      });
    }

    throw new TypeError(`Unhandled request: ${url}`);
  });

  Object.assign(global, {
    fetch: mockFetch,
  });
});

describe('HttpChatRepository offline queue', () => {
  it('coalesces duplicate inbox refreshes', async () => {
    const repository = new HttpChatRepository(createState);

    await Promise.all([
      repository.listThreads(),
      repository.listThreads(),
      repository.listThreads(),
    ]);

    expect(
      mockFetch.mock.calls.filter(([input]) => String(input).includes('/api/chat/inbox')),
    ).toHaveLength(1);

    await repository.listThreads();

    expect(
      mockFetch.mock.calls.filter(([input]) => String(input).includes('/api/chat/inbox')),
    ).toHaveLength(1);

    repository.dispose();
  });

  it('accepts presence updates with common backend payload shapes', async () => {
    const repository = new HttpChatRepository(createState);
    const listener = jest.fn();

    const unsubscribe = repository.subscribe(listener);
    await flushMicrotasks();

    const websocket = MockWebSocket.instances[MockWebSocket.instances.length - 1];
    websocket.onmessage?.({
      data: JSON.stringify({
        data: {
          status: 'online',
          userId: PARTICIPANT_ID,
        },
        type: 'presence_update',
      }),
    });

    expect(listener).toHaveBeenCalledWith({
      isOnline: true,
      type: 'presence_changed',
      userId: PARTICIPANT_ID,
    });

    const thread = await repository.getThread(CONVERSATION_ID);
    expect(thread.participant.isOnline).toBe(true);

    unsubscribe();
    repository.dispose();
  });

  it('ignores informational websocket events without refreshing threads', async () => {
    const repository = new HttpChatRepository(createState);
    const listener = jest.fn();

    const unsubscribe = repository.subscribe(listener);
    await flushMicrotasks();
    listener.mockClear();

    const websocket = MockWebSocket.instances[MockWebSocket.instances.length - 1];
    websocket.onmessage?.({
      data: JSON.stringify({
        message: 'connected',
        type: 'info',
      }),
    });

    expect(listener).not.toHaveBeenCalledWith(expect.objectContaining({ type: 'threads_changed' }));

    unsubscribe();
    repository.dispose();
  });

  it('marks cached unread messages read without refetching the conversation', async () => {
    mockFetch.mockImplementation(async (input: RequestInfo | URL) => {
      const url = String(input);

      if (url.endsWith(`/users/${PARTICIPANT_ID}`)) {
        return createResponse({
          attached: {
            firstname: 'Sarah',
            id: PARTICIPANT_ID,
            lastname: 'Miller',
          },
        });
      }

      if (url.includes(`/api/chat/conversations/${CONVERSATION_ID}`)) {
        return createResponse({
          attached: createConversationDetails([
            {
              content: 'Unread remote message',
              id: 'remote-message-1',
              senderId: PARTICIPANT_ID,
              status: 'sent',
            },
          ]),
        });
      }

      throw new TypeError(`Unhandled request: ${url}`);
    });

    const repository = new HttpChatRepository(createState);
    await repository.getThread(CONVERSATION_ID);
    await flushMicrotasks();
    mockFetch.mockClear();

    await repository.markConversationRead(CONVERSATION_ID);

    expect(mockFetch).not.toHaveBeenCalled();

    repository.dispose();
  });

  it('applies marked_read events to cached outgoing messages without a refetch', async () => {
    mockFetch.mockImplementation(async (input: RequestInfo | URL) => {
      const url = String(input);

      if (url.endsWith(`/users/${PARTICIPANT_ID}`)) {
        return createResponse({
          attached: {
            firstname: 'Sarah',
            id: PARTICIPANT_ID,
            lastname: 'Miller',
          },
        });
      }

      if (url.includes(`/api/chat/conversations/${CONVERSATION_ID}`)) {
        return createResponse({
          attached: createConversationDetails([
            {
              content: 'Sent message',
              id: 'own-message-1',
              senderId: CURRENT_USER_ID,
              status: 'sent',
            },
          ]),
        });
      }

      throw new TypeError(`Unhandled request: ${url}`);
    });

    const repository = new HttpChatRepository(createState);
    await repository.getThread(CONVERSATION_ID);

    const listener = jest.fn();
    const unsubscribe = repository.subscribe(listener);
    await flushMicrotasks();
    mockFetch.mockClear();
    listener.mockClear();

    const websocket = MockWebSocket.instances[MockWebSocket.instances.length - 1];
    websocket.onmessage?.({
      data: JSON.stringify({
        data: {
          conversation_id: CONVERSATION_ID,
          id: 'own-message-1',
        },
        type: 'marked_read',
      }),
    });

    await waitFor(() => {
      const cache = (
        repository as unknown as {
          threadCache: Map<string, { messages: { id: string; status: string }[] }>;
        }
      ).threadCache;
      expect(cache.get(CONVERSATION_ID)?.messages[0]?.status).toBe('read');
    });

    expect(listener).toHaveBeenCalledWith({
      conversationId: CONVERSATION_ID,
      type: 'threads_changed',
    });
    expect(mockFetch).not.toHaveBeenCalled();

    unsubscribe();
    repository.dispose();
  });

  it('retries read receipts when the server still reports incoming messages as unread', async () => {
    mockFetch.mockImplementation(async (input: RequestInfo | URL) => {
      const url = String(input);

      if (url.endsWith(`/users/${PARTICIPANT_ID}`)) {
        return createResponse({
          attached: {
            firstname: 'Sarah',
            id: PARTICIPANT_ID,
            lastname: 'Miller',
          },
        });
      }

      if (url.includes(`/api/chat/conversations/${CONVERSATION_ID}`)) {
        return createResponse({
          attached: createConversationDetails([
            {
              content: 'Unread on server',
              id: 'remote-message-1',
              senderId: PARTICIPANT_ID,
              status: 'sent',
            },
          ]),
        });
      }

      throw new TypeError(`Unhandled request: ${url}`);
    });

    const repository = new HttpChatRepository(createState);
    await repository.getThread(CONVERSATION_ID);
    await repository.markConversationRead(CONVERSATION_ID);

    const websocket = MockWebSocket.instances[MockWebSocket.instances.length - 1];
    const firstReadSignals = websocket.send.mock.calls.filter(
      ([payload]) => JSON.parse(String(payload)).type === 'mark_read',
    );
    expect(firstReadSignals).toHaveLength(1);

    const refetchedThread = await repository.getThread(CONVERSATION_ID);
    expect(refetchedThread.messages[0]?.status).toBe('sent');

    await repository.markConversationRead(CONVERSATION_ID);

    const readSignals = websocket.send.mock.calls.filter(
      ([payload]) => JSON.parse(String(payload)).type === 'mark_read',
    );
    expect(readSignals).toHaveLength(2);

    repository.dispose();
  });

  it('reports the current websocket state to new subscribers', async () => {
    const repository = new HttpChatRepository(createState);
    const firstListener = jest.fn();

    const unsubscribeFirst = repository.subscribe(firstListener);

    await flushMicrotasks();

    expect(firstListener).toHaveBeenCalledWith({
      state: 'connected',
      type: 'connection_changed',
    });

    const secondListener = jest.fn();
    const unsubscribeSecond = repository.subscribe(secondListener);

    expect(secondListener).toHaveBeenCalledWith({
      state: 'connected',
      type: 'connection_changed',
    });

    unsubscribeSecond();
    unsubscribeFirst();
    repository.dispose();
  });

  it('queues sent messages offline and restores them from persisted cache', async () => {
    const repository = new HttpChatRepository(createState);
    await repository.getThread(CONVERSATION_ID);

    websocketBehavior = 'fail';

    const queuedThread = await repository.sendMessage(
      CONVERSATION_ID,
      CURRENT_USER_ID,
      'Offline hello',
    );

    const queuedMessage = queuedThread.messages[queuedThread.messages.length - 1];
    expect(queuedMessage.content).toBe('Offline hello');
    expect(queuedMessage.syncState).toBe('pending_send');

    mockFetch.mockImplementation(async () => {
      throw new TypeError('Network request failed');
    });

    const restoredRepository = new HttpChatRepository(createState);
    const restoredThread = await restoredRepository.getThread(CONVERSATION_ID);
    const restoredMessage = restoredThread.messages[restoredThread.messages.length - 1];

    expect(restoredMessage.content).toBe('Offline hello');
    expect(restoredMessage.syncState).toBe('pending_send');
  });

  it('flushes queued sent messages when chat reconnects', async () => {
    const repository = new HttpChatRepository(createState);
    await repository.getThread(CONVERSATION_ID);

    websocketBehavior = 'fail';

    const queuedThread = await repository.sendMessage(
      CONVERSATION_ID,
      CURRENT_USER_ID,
      'Queued then online',
    );
    const queuedMessage = queuedThread.messages[queuedThread.messages.length - 1];

    expect(queuedMessage.content).toBe('Queued then online');
    expect(queuedMessage.syncState).toBe('pending_send');

    await flushMicrotasks();

    websocketBehavior = 'open';
    mockFetch.mockImplementation(async (input: RequestInfo | URL) => {
      const url = String(input);

      if (url.endsWith(`/users/${PARTICIPANT_ID}`)) {
        return createResponse({
          attached: {
            firstname: 'Sarah',
            id: PARTICIPANT_ID,
            lastname: 'Miller',
          },
        });
      }

      if (url.includes(`/api/chat/conversations/${CONVERSATION_ID}`)) {
        return createResponse({
          attached: createConversationDetails([
            {
              content: 'Initial remote message',
              id: 'remote-message-1',
              senderId: PARTICIPANT_ID,
            },
            {
              content: 'Queued then online',
              id: 'remote-message-2',
              senderId: CURRENT_USER_ID,
              sentAt: new Date(Date.now() + 1000).toISOString(),
              status: 'delivered',
            },
          ]),
        });
      }

      throw new TypeError(`Unhandled request: ${url}`);
    });
    mockFetch.mockClear();

    const listener = jest.fn();
    const unsubscribe = repository.subscribe(listener);

    await waitFor(() => {
      const latestWebSocket = MockWebSocket.instances[MockWebSocket.instances.length - 1];
      const payload = JSON.parse(latestWebSocket.send.mock.calls[0][0] as string);
      expect(payload).toEqual({
        type: 'send_message',
        conversation_id: CONVERSATION_ID,
        client_message_id: queuedMessage.id,
        content: 'Queued then online',
      });
    });

    await waitFor(() => {
      expect(listener).toHaveBeenCalledWith({
        conversationId: CONVERSATION_ID,
        type: 'threads_changed',
      });
    });

    const syncedThread = await repository.getThread(CONVERSATION_ID);
    const syncedMessage = syncedThread.messages[syncedThread.messages.length - 1];

    expect(syncedMessage.id).toBe('remote-message-2');
    expect(syncedMessage.content).toBe('Queued then online');
    expect(syncedMessage.syncState).toBe('synced');
    expect(syncedThread.messages.some((message) => message.syncState === 'pending_send')).toBe(
      false,
    );

    unsubscribe();
    repository.dispose();
  });

  it('edits and deletes queued local messages before reconnect', async () => {
    const repository = new HttpChatRepository(createState);
    await repository.getThread(CONVERSATION_ID);

    websocketBehavior = 'fail';

    const queuedThread = await repository.sendMessage(
      CONVERSATION_ID,
      CURRENT_USER_ID,
      'Draft message',
    );
    const pendingMessage = queuedThread.messages[queuedThread.messages.length - 1];

    const editedThread = await repository.editMessage(
      CONVERSATION_ID,
      pendingMessage.id,
      CURRENT_USER_ID,
      'Edited offline draft',
    );
    const editedMessage = editedThread.messages[editedThread.messages.length - 1];

    expect(editedMessage.content).toBe('Edited offline draft');
    expect(editedMessage.syncState).toBe('pending_send');
    expect(editedMessage.isEdited).toBe(true);

    const deletedThread = await repository.deleteMessage(
      CONVERSATION_ID,
      pendingMessage.id,
      CURRENT_USER_ID,
    );

    expect(deletedThread.messages.some((message) => message.id === pendingMessage.id)).toBe(false);

    mockFetch.mockImplementation(async () => {
      throw new TypeError('Network request failed');
    });

    const cachedThread = await repository.getThread(CONVERSATION_ID);
    expect(cachedThread.messages.some((message) => message.id === pendingMessage.id)).toBe(false);

    await flushMicrotasks();
  });

  it('loads the first message page and fetches older messages on demand', async () => {
    const newestPageMessages = Array.from({ length: 100 }, (_, index) => ({
      content: `Newest page message ${index}`,
      id: `newest-message-${index}`,
      senderId: index % 2 === 0 ? CURRENT_USER_ID : PARTICIPANT_ID,
      sentAt: new Date(Date.UTC(2026, 3, 18, 12, index, 0)).toISOString(),
    }));
    const olderPageMessages = [
      {
        content: 'Older message',
        id: 'older-message-1',
        senderId: PARTICIPANT_ID,
        sentAt: '2026-04-18T09:59:00.000Z',
      },
    ];

    mockFetch.mockImplementation(async (input: RequestInfo | URL) => {
      const url = String(input);

      if (url.endsWith(`/users/${PARTICIPANT_ID}`)) {
        return createResponse({
          attached: {
            firstname: 'Sarah',
            id: PARTICIPANT_ID,
            lastname: 'Miller',
          },
        });
      }

      if (url.includes(`/api/chat/conversations/${CONVERSATION_ID}`)) {
        const offset = new URL(url).searchParams.get('offset');
        return createResponse({
          attached: createConversationDetails(
            offset === '100' ? olderPageMessages : newestPageMessages,
          ),
        });
      }

      throw new TypeError(`Unhandled request: ${url}`);
    });

    const repository = new HttpChatRepository(createState);
    const firstPageThread = await repository.getThread(CONVERSATION_ID);

    expect(firstPageThread.messages).toHaveLength(100);
    expect(firstPageThread.hasMoreMessages).toBe(true);
    expect(firstPageThread.loadedMessageCount).toBe(100);

    const expandedThread = await repository.loadOlderMessages(CONVERSATION_ID);

    expect(expandedThread.messages).toHaveLength(101);
    expect(expandedThread.messages[0]?.id).toBe('older-message-1');
    expect(expandedThread.hasMoreMessages).toBe(false);
    expect(expandedThread.loadedMessageCount).toBe(101);
    expect(
      mockFetch.mock.calls.some(([input]) =>
        String(input).includes(`/api/chat/conversations/${CONVERSATION_ID}?limit=100&offset=100`),
      ),
    ).toBe(true);

    repository.dispose();
  });

  it('does not request older messages when the first page is complete', async () => {
    const repository = new HttpChatRepository(createState);
    await repository.getThread(CONVERSATION_ID);
    mockFetch.mockClear();

    const thread = await repository.loadOlderMessages(CONVERSATION_ID);

    expect(thread.messages).toHaveLength(1);
    expect(thread.hasMoreMessages).toBe(false);
    expect(mockFetch).not.toHaveBeenCalled();

    repository.dispose();
  });
});
