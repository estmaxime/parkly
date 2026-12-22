import AsyncStorage from '@react-native-async-storage/async-storage';
import { waitFor } from '@testing-library/react-native';

import { SOCKET_POLL_ATTEMPTS, SOCKET_POLL_INTERVAL_MS } from '@/services/chat/constants';
import { extractUserPhotoId, HttpChatRepository } from '@/services/chat/http-chat-repository';
import type { PendingChatOperation } from '@/services/chat/offline-store';
import type { ChatThread } from '@/services/chat/types';
import type { RootState } from '@/store/store';
import { logger } from '@/utils/logger';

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

function createUnauthenticatedState(): RootState {
  return {
    ...createState(),
    auth: {
      ...createState().auth,
      accessToken: null,
      user: null,
    },
  };
}

type ChatRepositoryInternals = {
  applyPendingOperationsToThread: (
    thread: ChatThread,
    excludedOperationIds?: string[],
  ) => ChatThread;
  applyReadStateToCachedThread: (
    conversationId: string,
    messageIds: string[],
    shouldEmit?: boolean,
  ) => Promise<void>;
  cacheResolvedRemoteThread: (
    remoteThread: ChatThread,
    excludedOperationIds?: string[],
    offset?: number,
  ) => Promise<ChatThread>;
  fetchRemoteThread: jest.Mock | ((conversationId: string, offset?: number) => Promise<ChatThread>);
  fetchThreadFromConversation: (conversation: {
    id: string;
    user1_id: string;
    user2_id: string;
    created_at: string;
    updated_at: string;
  }) => Promise<ChatThread>;
  fetchRemoteUser: jest.Mock | ((userId: string) => Promise<unknown>);
  fetchUserAvatarUrl: (userId: string) => Promise<string | null>;
  findConversationIdByMessageId: (messageId: string) => string | null;
  flushPendingOperations: () => Promise<void>;
  flushPromise: Promise<void> | null;
  flushSinglePendingOperation: (operation: PendingChatOperation) => Promise<void>;
  getMessagePageOffset: (conversationId: string, messageId: string) => number;
  handleSocketMessage: (rawData: string | { toString: () => string }) => Promise<void>;
  ensurePersistenceReady: jest.Mock | (() => Promise<void>);
  ensureSocketConnected: jest.Mock | ((silent: boolean) => Promise<void>);
  lastInboxFetchAt: number;
  olderMessageFetchPromises: Map<string, Promise<ChatThread>>;
  mapConversationDetailsToThread: (
    details: {
      conversation: {
        id: string;
        user1_id: string;
        user2_id: string;
        created_at: string;
        updated_at: string;
      };
      messages: {
        id: string;
        conversation_id: string;
        sender_id: string;
        content: string;
        status: string;
        sent_at: string;
        is_edited: boolean;
        edited_at: string | null;
      }[];
    },
    offset: number,
    limit: number,
  ) => Promise<ChatThread>;
  mergeRemotePageWithCachedThread: (
    remoteThread: ChatThread,
    offset: number,
    cachedThread?: ChatThread,
  ) => ChatThread;
  pendingOperations: PendingChatOperation[];
  performDeleteMessageOnline: (conversationId: string, messageId: string) => Promise<ChatThread>;
  performEditMessageOnline: (
    conversationId: string,
    messageId: string,
    content: string,
  ) => Promise<ChatThread>;
  performMarkConversationReadOnline: (
    conversationId: string,
    messageIds: string[],
  ) => Promise<void>;
  performSendMessageOnline: (
    conversationId: string,
    senderId: string,
    content: string,
  ) => Promise<ChatThread>;
  persistState: () => Promise<void>;
  pingTimer: ReturnType<typeof setInterval> | null;
  pollRemoteThread:
    | jest.Mock
    | ((
        conversationId: string,
        predicate: (thread: ChatThread) => boolean,
        fallbackMessage: string,
        offset?: number,
      ) => Promise<ChatThread>);
  queueDeleteMessage: (
    conversationId: string,
    messageId: string,
    senderId: string,
  ) => Promise<ChatThread>;
  queueEditMessage: (
    conversationId: string,
    messageId: string,
    senderId: string,
    content: string,
  ) => Promise<ChatThread>;
  queueMarkConversationRead: (
    conversationId: string,
    messageIds: string[],
    shouldEmit?: boolean,
  ) => Promise<void>;
  reconnectTimer: ReturnType<typeof setTimeout> | null;
  requestAttached: <T>(path: string, init: RequestInit, fallbackMessage: string) => Promise<T>;
  resolveParticipant: (conversation: {
    id: string;
    user1_id: string;
    user2_id: string;
    created_at: string;
    updated_at: string;
  }) => Promise<unknown>;
  resolveSenderName: (conversationId: string, senderId: string) => Promise<string>;
  runBackgroundChatTask: (promise: Promise<unknown>, warning: string) => void;
  scheduleReconnect: () => void;
  scheduleSocketTeardown: () => void;
  sendSocketEvent: jest.Mock | ((payload: Record<string, unknown>) => Promise<void>);
  startPingLoop: () => void;
  stopPingLoop: () => void;
  teardownSocket: () => void;
  teardownTimer: ReturnType<typeof setTimeout> | null;
  threadCache: Map<string, ChatThread>;
  threadFetchPromises: Map<string, Promise<ChatThread>>;
  updateQueuedPendingSendMessage: (
    conversationId: string,
    messageId: string,
    content: string,
  ) => Promise<ChatThread>;
  userCache: Map<string, { firstname: string; id: string; lastname: string }>;
  websocket: { close: jest.Mock; readyState: number; send: jest.Mock } | null;
  websocketConnectPromise: Promise<void> | null;
};

function getInternals(repository: HttpChatRepository): ChatRepositoryInternals {
  return repository as unknown as ChatRepositoryInternals;
}

function createThread(overrides: Partial<ChatThread> = {}): ChatThread {
  return {
    conversation: {
      id: CONVERSATION_ID,
      user1Id: CURRENT_USER_ID,
      user2Id: PARTICIPANT_ID,
      createdAt: '2026-04-18T10:00:00.000Z',
      updatedAt: '2026-04-18T10:10:00.000Z',
    },
    participant: {
      id: PARTICIPANT_ID,
      name: 'Sarah Miller',
      shortName: 'Sarah M.',
      initials: 'SM',
      avatarColor: '#abc123',
      avatarUrl: null,
      photoId: null,
      isOnline: false,
    },
    location: 'Cached location',
    unreadCount: 0,
    hasMoreMessages: false,
    loadedMessageCount: 2,
    messages: [
      {
        id: 'remote-message-1',
        conversationId: CONVERSATION_ID,
        senderId: PARTICIPANT_ID,
        content: 'Remote',
        status: 'sent',
        sentAt: '2026-04-18T10:00:00.000Z',
        isEdited: false,
        syncState: 'synced',
      },
      {
        id: 'own-message-1',
        conversationId: CONVERSATION_ID,
        senderId: CURRENT_USER_ID,
        content: 'Own',
        status: 'sent',
        sentAt: '2026-04-18T10:01:00.000Z',
        isEdited: false,
        syncState: 'synced',
      },
    ],
    ...overrides,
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

  it('extracts optional user photo ids from supported aliases', () => {
    expect(extractUserPhotoId(null)).toBeNull();
    expect(
      extractUserPhotoId({ firstname: 'A', id: 'u1', lastname: 'B', photo_id: 'photo-1' }),
    ).toBe('photo-1');
    expect(
      extractUserPhotoId({ firstname: 'A', id: 'u1', lastname: 'B', photoId: 'photo-2' }),
    ).toBe('photo-2');
    expect(
      extractUserPhotoId({ firstname: 'A', id: 'u1', lastname: 'B', photoID: 'photo-3' }),
    ).toBe('photo-3');
  });

  it('covers request and persistence guard branches', async () => {
    const unauthenticatedRepository = new HttpChatRepository(createUnauthenticatedState);
    const unauthenticatedInternals = getInternals(unauthenticatedRepository);

    await expect(
      unauthenticatedRepository.sendMessage(CONVERSATION_ID, CURRENT_USER_ID, 'Hi'),
    ).rejects.toThrow('Chat is unavailable: missing authenticated user.');
    await expect(unauthenticatedInternals.persistState()).resolves.toBeUndefined();
    await expect(
      unauthenticatedInternals.requestAttached('/api/chat/inbox', { method: 'GET' }, 'No token'),
    ).rejects.toThrow('Chat is unavailable: missing access token.');

    const repository = new HttpChatRepository(createState);
    const internals = getInternals(repository);
    mockFetch.mockResolvedValueOnce(createResponse({ message: 'No attached' }));
    await expect(
      internals.requestAttached(
        '/api/chat/conversations',
        { method: 'POST', body: '{}' },
        'Fallback',
      ),
    ).rejects.toThrow('No attached');

    mockFetch.mockResolvedValueOnce(createResponse({ message: 'Backend failed' }, false));
    await expect(
      internals.requestAttached('/api/chat/inbox', { method: 'GET' }, 'Fallback'),
    ).rejects.toThrow('Backend failed');

    mockFetch.mockResolvedValueOnce(
      createResponse({
        attached: {
          id: CONVERSATION_ID,
          user1_id: CURRENT_USER_ID,
          user2_id: PARTICIPANT_ID,
          created_at: '2026-04-18T10:00:00.000Z',
          updated_at: '2026-04-18T10:10:00.000Z',
        },
      }),
    );

    await expect(repository.getOrCreateConversation(PARTICIPANT_ID)).resolves.toEqual({
      id: CONVERSATION_ID,
      user1Id: CURRENT_USER_ID,
      user2Id: PARTICIPANT_ID,
      createdAt: '2026-04-18T10:00:00.000Z',
      updatedAt: '2026-04-18T10:10:00.000Z',
    });

    const createCall = mockFetch.mock.calls.find(([input]) =>
      String(input).includes('/api/chat/conversations'),
    );
    expect(createCall?.[1]).toEqual(
      expect.objectContaining({
        method: 'POST',
      }),
    );
  });

  it('uses cached fetch promises and cached data on recoverable fetch failures', async () => {
    const repository = new HttpChatRepository(createState);
    const internals = getInternals(repository);
    const cachedThread = createThread();
    const fetchPromise = Promise.resolve(cachedThread);

    internals.threadFetchPromises.set(CONVERSATION_ID, fetchPromise);
    await expect(repository.getThread(CONVERSATION_ID)).resolves.toEqual(cachedThread);

    internals.threadFetchPromises.clear();
    internals.olderMessageFetchPromises.set(CONVERSATION_ID, fetchPromise);
    await expect(repository.loadOlderMessages(CONVERSATION_ID)).resolves.toEqual(cachedThread);

    internals.olderMessageFetchPromises.clear();
    internals.threadCache.set(CONVERSATION_ID, { ...cachedThread, hasMoreMessages: true });
    mockFetch.mockRejectedValueOnce(new TypeError('Network request failed'));

    await expect(repository.loadOlderMessages(CONVERSATION_ID)).resolves.toMatchObject({
      conversation: expect.objectContaining({ id: CONVERSATION_ID }),
    });

    await repository.getThread(CONVERSATION_ID);
    internals.lastInboxFetchAt = 0;
    mockFetch.mockRejectedValueOnce(new TypeError('Network request failed'));

    await expect(repository.listThreads()).resolves.toEqual([
      expect.objectContaining({
        conversation: expect.objectContaining({ id: CONVERSATION_ID }),
      }),
    ]);
  });

  it('applies pending operations to cached threads', () => {
    const repository = new HttpChatRepository(createState);
    const internals = getInternals(repository);
    const baseThread = createThread({
      messages: [
        ...createThread().messages,
        {
          id: 'delete-me',
          conversationId: CONVERSATION_ID,
          senderId: CURRENT_USER_ID,
          content: 'Delete me',
          status: 'sent',
          sentAt: '2026-04-18T10:02:00.000Z',
          isEdited: false,
          syncState: 'synced',
        },
      ],
    });

    internals.pendingOperations = [
      {
        id: 'send-op',
        kind: 'send',
        clientMessageId: 'local-message-1',
        content: 'Pending send',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:03:00.000Z',
        senderId: CURRENT_USER_ID,
      },
      {
        id: 'edit-op',
        kind: 'edit',
        content: 'Edited remote',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:04:00.000Z',
        messageId: 'own-message-1',
        senderId: CURRENT_USER_ID,
      },
      {
        id: 'delete-op',
        kind: 'delete',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:05:00.000Z',
        messageId: 'delete-me',
        senderId: CURRENT_USER_ID,
      },
      {
        id: 'read-op',
        kind: 'mark_read',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:06:00.000Z',
        messageIds: ['remote-message-1'],
      },
      {
        id: 'unknown-op',
        kind: 'unknown',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:07:00.000Z',
      } as never,
    ];

    const nextThread = internals.applyPendingOperationsToThread(baseThread);

    expect(nextThread.messages).toEqual(
      expect.arrayContaining([
        expect.objectContaining({
          id: 'local-message-1',
          syncState: 'pending_send',
        }),
        expect.objectContaining({
          id: 'own-message-1',
          content: 'Edited remote',
          syncState: 'pending_edit',
        }),
        expect.objectContaining({
          id: 'remote-message-1',
          status: 'read',
        }),
      ]),
    );
    expect(nextThread.messages.some((message) => message.id === 'delete-me')).toBe(false);

    const excludedThread = internals.applyPendingOperationsToThread(baseThread, ['send-op']);
    expect(excludedThread.messages.some((message) => message.id === 'local-message-1')).toBe(false);
  });

  it('resolves sender names and message offsets from cache and fallbacks', async () => {
    const repository = new HttpChatRepository(createState);
    const internals = getInternals(repository);
    const manyMessages = Array.from({ length: 150 }, (_, index) => ({
      id: `message-${index}`,
      conversationId: CONVERSATION_ID,
      senderId: index % 2 === 0 ? CURRENT_USER_ID : PARTICIPANT_ID,
      content: `Message ${index}`,
      status: 'sent' as const,
      sentAt: new Date(Date.UTC(2026, 3, 18, 10, index, 0)).toISOString(),
      isEdited: false,
      syncState: 'synced' as const,
    }));
    const thread = createThread({ messages: manyMessages });

    internals.threadCache.set(CONVERSATION_ID, thread);
    internals.userCache.set('cached-user', {
      firstname: '',
      id: 'cached-user',
      lastname: '',
    });
    internals.fetchRemoteUser = jest.fn(async (userId: string) =>
      userId === 'remote-user'
        ? {
            firstname: 'Remote',
            id: 'remote-user',
            lastname: 'User',
          }
        : null,
    );

    await expect(internals.resolveSenderName(CONVERSATION_ID, PARTICIPANT_ID)).resolves.toBe(
      'Sarah Miller',
    );
    await expect(internals.resolveSenderName(CONVERSATION_ID, 'cached-user')).resolves.toBe(
      'User d-user',
    );
    await expect(internals.resolveSenderName(CONVERSATION_ID, 'remote-user')).resolves.toBe(
      'Remote User',
    );
    await expect(internals.resolveSenderName(CONVERSATION_ID, 'missing-user')).resolves.toBe(
      'User g-user',
    );
    expect(internals.findConversationIdByMessageId('message-1')).toBe(CONVERSATION_ID);
    expect(internals.findConversationIdByMessageId('missing-message')).toBeNull();
    expect(internals.getMessagePageOffset('missing-conversation', 'message-1')).toBe(0);
    expect(internals.getMessagePageOffset(CONVERSATION_ID, 'missing-message')).toBe(0);
    expect(internals.getMessagePageOffset(CONVERSATION_ID, 'message-10')).toBe(100);
  });

  it('performs online send, edit, delete, and read operations through the socket', async () => {
    const repository = new HttpChatRepository(createState);
    const internals = getInternals(repository);
    const listener = jest.fn();
    repository.subscribe(listener);

    const remoteThread = createThread({
      messages: [
        ...createThread().messages,
        {
          id: 'sent-message',
          conversationId: CONVERSATION_ID,
          senderId: CURRENT_USER_ID,
          content: 'Online send',
          status: 'sent',
          sentAt: new Date(Date.now() + 1).toISOString(),
          isEdited: false,
          syncState: 'synced',
        },
      ],
    });

    internals.sendSocketEvent = jest.fn(async () => undefined);
    internals.threadCache.set(CONVERSATION_ID, createThread());

    internals.pollRemoteThread = jest.fn(async (_conversationId, predicate) => {
      predicate(createThread({ messages: [] }));
      predicate(remoteThread);
      return remoteThread;
    });

    await expect(
      internals.performSendMessageOnline(CONVERSATION_ID, CURRENT_USER_ID, 'Online send'),
    ).resolves.toMatchObject({
      conversation: expect.objectContaining({ id: CONVERSATION_ID }),
    });

    internals.pollRemoteThread = jest.fn(async (_conversationId, predicate) => {
      predicate(createThread());
      const editedThread = createThread({
        messages: [
          {
            ...createThread().messages[1]!,
            content: 'Edited online',
            isEdited: true,
          },
        ],
      });
      predicate(editedThread);
      return editedThread;
    });

    await expect(
      internals.performEditMessageOnline(CONVERSATION_ID, 'own-message-1', 'Edited online'),
    ).resolves.toMatchObject({
      conversation: expect.objectContaining({ id: CONVERSATION_ID }),
    });

    internals.pollRemoteThread = jest.fn(async (_conversationId, predicate) => {
      predicate(createThread());
      const deletedThread = createThread({ messages: [] });
      predicate(deletedThread);
      return deletedThread;
    });

    await expect(
      internals.performDeleteMessageOnline(CONVERSATION_ID, 'own-message-1'),
    ).resolves.toMatchObject({
      conversation: expect.objectContaining({ id: CONVERSATION_ID }),
    });

    await expect(
      internals.performMarkConversationReadOnline(CONVERSATION_ID, []),
    ).resolves.toBeUndefined();
    await expect(
      internals.performMarkConversationReadOnline(CONVERSATION_ID, ['remote-message-1']),
    ).resolves.toBeUndefined();

    expect(internals.sendSocketEvent).toHaveBeenCalledWith(
      expect.objectContaining({ type: 'send_message' }),
    );
    expect(internals.sendSocketEvent).toHaveBeenCalledWith(
      expect.objectContaining({ type: 'edit_message' }),
    );
    expect(internals.sendSocketEvent).toHaveBeenCalledWith(
      expect.objectContaining({ type: 'delete_message' }),
    );
    expect(internals.sendSocketEvent).toHaveBeenCalledWith(
      expect.objectContaining({ type: 'mark_read' }),
    );

    repository.dispose();
  });

  it('queues edits, deletes, and read receipts with replacement branches', async () => {
    const repository = new HttpChatRepository(createState);
    const internals = getInternals(repository);
    internals.flushPendingOperations = jest.fn(async () => undefined);
    internals.threadCache.set(CONVERSATION_ID, createThread());

    await expect(
      internals.queueEditMessage(CONVERSATION_ID, 'own-message-1', CURRENT_USER_ID, 'First edit'),
    ).resolves.toMatchObject({
      messages: expect.arrayContaining([
        expect.objectContaining({
          id: 'own-message-1',
          content: 'First edit',
          syncState: 'pending_edit',
        }),
      ]),
    });

    await expect(
      internals.queueEditMessage(CONVERSATION_ID, 'own-message-1', CURRENT_USER_ID, 'Second edit'),
    ).resolves.toMatchObject({
      messages: expect.arrayContaining([
        expect.objectContaining({
          id: 'own-message-1',
          content: 'Second edit',
        }),
      ]),
    });

    await expect(
      internals.queueEditMessage(CONVERSATION_ID, 'missing-message', CURRENT_USER_ID, 'Missing'),
    ).rejects.toThrow('Message not found.');

    await expect(
      internals.queueDeleteMessage(CONVERSATION_ID, 'own-message-1', CURRENT_USER_ID),
    ).resolves.toMatchObject({
      messages: expect.not.arrayContaining([expect.objectContaining({ id: 'own-message-1' })]),
    });

    internals.threadCache.set(CONVERSATION_ID, createThread());
    await expect(
      internals.queueMarkConversationRead(CONVERSATION_ID, [], true),
    ).resolves.toBeUndefined();
    await expect(
      internals.queueMarkConversationRead(CONVERSATION_ID, ['remote-message-1']),
    ).resolves.toBeUndefined();
    await expect(
      internals.queueMarkConversationRead(CONVERSATION_ID, ['own-message-1'], false),
    ).resolves.toBeUndefined();

    expect(internals.pendingOperations).toEqual(
      expect.arrayContaining([
        expect.objectContaining({ kind: 'delete' }),
        expect.objectContaining({
          kind: 'mark_read',
          messageIds: ['remote-message-1', 'own-message-1'],
        }),
      ]),
    );
  });

  it('validates edit, delete, and read public error branches', async () => {
    const repository = new HttpChatRepository(createState);
    await repository.getThread(CONVERSATION_ID);

    await expect(
      repository.editMessage(CONVERSATION_ID, 'missing', CURRENT_USER_ID, 'Nope'),
    ).rejects.toThrow('Message not found.');
    await expect(
      repository.editMessage(CONVERSATION_ID, 'remote-message-1', CURRENT_USER_ID, 'Nope'),
    ).rejects.toThrow('Only the sender can edit this message.');
    await expect(
      repository.deleteMessage(CONVERSATION_ID, 'missing', CURRENT_USER_ID),
    ).rejects.toThrow('Message not found.');
    await expect(
      repository.deleteMessage(CONVERSATION_ID, 'remote-message-1', CURRENT_USER_ID),
    ).rejects.toThrow('Only the sender can remove this message.');

    const unauthenticatedRepository = new HttpChatRepository(createUnauthenticatedState);
    await expect(unauthenticatedRepository.markConversationRead(CONVERSATION_ID)).rejects.toThrow(
      'Chat is unavailable: missing authenticated user.',
    );
  });

  it('covers socket connection guard, timers, ping, and background warnings', async () => {
    jest.useFakeTimers();
    const warnSpy = jest.spyOn(logger, 'warn').mockImplementation(() => undefined);
    const repository = new HttpChatRepository(createState);
    const internals = getInternals(repository);

    internals.websocket = {
      close: jest.fn(),
      readyState: MockWebSocket.OPEN,
      send: jest.fn(),
    };
    await expect(internals.sendSocketEvent({ type: 'already_open' })).resolves.toBeUndefined();
    expect(internals.websocket.send).toHaveBeenCalledWith(JSON.stringify({ type: 'already_open' }));

    internals.websocket = null;
    internals.ensureSocketConnected = jest.fn(async () => undefined) as never;
    await expect(internals.sendSocketEvent({ type: 'missing_socket' })).rejects.toThrow(
      'Chat realtime connection is unavailable.',
    );

    internals.runBackgroundChatTask(Promise.reject(new Error('fatal')), 'Fatal warning');
    await Promise.resolve();
    expect(warnSpy).toHaveBeenCalledWith('Fatal warning', expect.any(Error));

    internals.scheduleSocketTeardown();
    internals.scheduleSocketTeardown();
    expect(internals.teardownTimer).not.toBeNull();
    jest.runOnlyPendingTimers();
    expect(internals.teardownTimer).toBeNull();

    repository.subscribe(jest.fn());
    internals.scheduleSocketTeardown();
    jest.runOnlyPendingTimers();

    const websocket = {
      close: jest.fn(),
      onclose: jest.fn(),
      onerror: jest.fn(),
      onmessage: jest.fn(),
      onopen: jest.fn(),
      readyState: MockWebSocket.OPEN,
      send: jest.fn(),
    };
    internals.websocket = websocket;
    internals.reconnectTimer = setTimeout(() => undefined, 1000);
    internals.teardownTimer = setTimeout(() => undefined, 1000);
    internals.teardownSocket();
    expect(websocket.close).toHaveBeenCalled();

    internals.websocket = {
      close: jest.fn(),
      readyState: MockWebSocket.OPEN,
      send: jest.fn(),
    };
    internals.startPingLoop();
    jest.advanceTimersByTime(30000);
    expect(internals.websocket.send).toHaveBeenCalledWith(JSON.stringify({ type: 'ping' }));
    internals.stopPingLoop();

    warnSpy.mockRestore();
    repository.dispose();
    jest.useRealTimers();
  });

  it('covers reconnect scheduling and missing access-token socket branches', async () => {
    jest.useFakeTimers();
    const repository = new HttpChatRepository(createState);
    const internals = getInternals(repository);
    internals.ensureSocketConnected = jest.fn(async () => undefined) as never;
    repository.subscribe(jest.fn());

    internals.scheduleReconnect();
    internals.scheduleReconnect();
    expect(internals.reconnectTimer).not.toBeNull();
    jest.runOnlyPendingTimers();
    await Promise.resolve();
    expect(internals.ensureSocketConnected).toHaveBeenCalledWith(true);

    const unauthenticatedRepository = new HttpChatRepository(createUnauthenticatedState);
    const unauthenticatedInternals = getInternals(unauthenticatedRepository);
    await expect(unauthenticatedInternals.ensureSocketConnected(true)).resolves.toBeUndefined();
    await expect(unauthenticatedInternals.ensureSocketConnected(false)).rejects.toThrow(
      'Chat realtime connection is unavailable: missing access token.',
    );

    repository.dispose();
    jest.useRealTimers();
  });

  it('waits longer after each failed reconnect, and starts over once a connection lasted', async () => {
    jest.useFakeTimers();
    const random = jest.spyOn(Math, 'random').mockReturnValue(1);
    websocketBehavior = 'fail';
    const repository = new HttpChatRepository(createState);
    repository.subscribe(jest.fn());
    await jest.advanceTimersByTimeAsync(0);
    const count = () => MockWebSocket.instances.length;
    const first = count();

    await jest.advanceTimersByTimeAsync(1_999);
    expect(count()).toBe(first);
    await jest.advanceTimersByTimeAsync(1);
    expect(count()).toBe(first + 1);

    await jest.advanceTimersByTimeAsync(3_999);
    expect(count()).toBe(first + 1);
    websocketBehavior = 'open';
    await jest.advanceTimersByTimeAsync(1);
    expect(count()).toBe(first + 2);

    await jest.advanceTimersByTimeAsync(10_000);
    MockWebSocket.instances[count() - 1].onclose?.({ type: 'close' });
    await jest.advanceTimersByTimeAsync(2_000);
    expect(count()).toBe(first + 3);

    random.mockRestore();
    repository.dispose();
    jest.useRealTimers();
  });

  it('answers from the cache when the server never answers', async () => {
    const repository = new HttpChatRepository(createState);
    await repository.getThread(CONVERSATION_ID);

    jest.useFakeTimers();
    mockFetch.mockImplementation(
      (_input: RequestInfo | URL, init?: RequestInit) =>
        new Promise((_resolve, reject) => {
          init?.signal?.addEventListener('abort', () => {
            reject(Object.assign(new Error('Aborted'), { name: 'AbortError' }));
          });
        }),
    );

    const request = repository.getThread(CONVERSATION_ID);
    await jest.advanceTimersByTimeAsync(20_000);

    await expect(request).resolves.toMatchObject({ conversation: { id: CONVERSATION_ID } });

    repository.dispose();
    jest.useRealTimers();
  });

  it('flushes queued edit, delete, and read operations directly', async () => {
    const repository = new HttpChatRepository(createState);
    const internals = getInternals(repository);
    const remoteThread = createThread();

    internals.threadCache.set(CONVERSATION_ID, remoteThread);
    internals.sendSocketEvent = jest.fn(async () => undefined);
    internals.pollRemoteThread = jest.fn(async () => remoteThread);

    internals.pendingOperations = [
      {
        id: 'edit-op',
        kind: 'edit',
        content: 'Queued edit',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:00:00.000Z',
        messageId: 'own-message-1',
        senderId: CURRENT_USER_ID,
      },
    ];
    await internals.flushSinglePendingOperation(internals.pendingOperations[0]!);
    expect(internals.pendingOperations).toEqual([]);

    internals.pendingOperations = [
      {
        id: 'delete-op',
        kind: 'delete',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:00:00.000Z',
        messageId: 'own-message-1',
        senderId: CURRENT_USER_ID,
      },
    ];
    await internals.flushSinglePendingOperation(internals.pendingOperations[0]!);
    expect(internals.pendingOperations).toEqual([]);

    internals.pendingOperations = [
      {
        id: 'read-op',
        kind: 'mark_read',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:00:00.000Z',
        messageIds: ['remote-message-1'],
      },
    ];
    await internals.flushSinglePendingOperation(internals.pendingOperations[0]!);
    expect(internals.pendingOperations).toEqual([]);
    expect(internals.sendSocketEvent).toHaveBeenCalledWith(
      expect.objectContaining({ type: 'mark_read' }),
    );
  });

  it('handles socket messages for malformed, presence, new message, read, and refresh events', async () => {
    const repository = new HttpChatRepository(createState);
    const internals = getInternals(repository);
    const listener = jest.fn();
    repository.subscribe(listener);
    internals.threadCache.set(CONVERSATION_ID, createThread());
    internals.fetchRemoteUser = jest.fn(async () => ({
      firstname: 'Remote',
      id: 'remote-sender',
      lastname: 'Sender',
    }));

    await expect(internals.handleSocketMessage('{bad-json')).resolves.toBeUndefined();
    await expect(
      internals.handleSocketMessage(JSON.stringify({ type: 'pong' })),
    ).resolves.toBeUndefined();
    await internals.handleSocketMessage(
      JSON.stringify({
        type: 'presence_update',
        online: true,
      }),
    );
    await internals.handleSocketMessage(
      JSON.stringify({
        type: 'presence_update',
        user_id: 'user-4',
        connected: 2,
      }),
    );
    await internals.handleSocketMessage(
      JSON.stringify({
        type: 'presence_update',
        user_id: 'user-5',
        status: 'away',
      }),
    );
    await internals.handleSocketMessage(
      JSON.stringify({
        type: 'user_status',
        user: {
          id: PARTICIPANT_ID,
          status: 'offline',
        },
      }),
    );
    await internals.handleSocketMessage(
      JSON.stringify({
        type: 'presence_update',
        participant: {
          id: 'participant-2',
          connected: 1,
        },
      }),
    );
    await internals.handleSocketMessage(
      JSON.stringify({
        type: 'presence_update',
        user_id: 'user-3',
        online: 0,
      }),
    );
    await internals.handleSocketMessage({
      toString: () =>
        JSON.stringify({
          type: 'new_message',
          data: {
            conversation_id: CONVERSATION_ID,
            content: 'Incoming',
            id: 'incoming-message',
            sender_id: 'remote-sender',
            sent_at: '2026-04-18T10:11:00.000Z',
          },
        }),
    });
    await internals.handleSocketMessage(
      JSON.stringify({
        type: 'new_message',
        data: {
          conversation_id: CONVERSATION_ID,
          id: 'own-incoming-message',
          sender_id: CURRENT_USER_ID,
        },
      }),
    );
    await internals.handleSocketMessage(
      JSON.stringify({
        type: 'new_message',
        data: {
          conversation_id: CONVERSATION_ID,
          id: 'incoming-message-no-sent-at',
          sender_id: 'remote-sender',
        },
      }),
    );
    await internals.handleSocketMessage(
      JSON.stringify({
        type: 'marked_read',
        data: {
          id: 'unknown-message',
        },
      }),
    );
    await internals.handleSocketMessage(
      JSON.stringify({
        type: 'mark_read',
      }),
    );
    await internals.handleSocketMessage(
      JSON.stringify({
        type: 'mark_read',
        data: {
          conversation_id: 'uncached-conversation',
          message_id: 'uncached-message',
        },
      }),
    );
    await internals.handleSocketMessage(
      JSON.stringify({
        type: 'message_deleted',
        data: {
          conversation_id: 'other-conversation',
        },
      }),
    );

    expect(listener).toHaveBeenCalledWith({
      type: 'presence_changed',
      userId: PARTICIPANT_ID,
      isOnline: false,
    });
    expect(listener).toHaveBeenCalledWith({
      type: 'presence_changed',
      userId: 'participant-2',
      isOnline: true,
    });
    expect(listener).toHaveBeenCalledWith({
      type: 'message_received',
      conversationId: CONVERSATION_ID,
      content: 'Incoming',
      messageId: 'incoming-message',
      senderId: 'remote-sender',
      senderName: 'Remote Sender',
      sentAt: '2026-04-18T10:11:00.000Z',
    });
    expect(listener).toHaveBeenCalledWith({
      type: 'threads_changed',
      conversationId: 'other-conversation',
    });
    expect(listener).toHaveBeenCalledWith({
      type: 'threads_changed',
      conversationId: 'uncached-conversation',
    });

    repository.dispose();
  });

  it('covers additional chat branch guards and nonrecoverable failures', async () => {
    const warnSpy = jest.spyOn(logger, 'warn').mockImplementation(() => undefined);
    const repository = new HttpChatRepository(createState);
    const internals = getInternals(repository);

    internals.runBackgroundChatTask(Promise.reject(new Error('')), 'Empty error warning');
    internals.runBackgroundChatTask(Promise.reject('network error'), 'Recoverable string warning');
    internals.runBackgroundChatTask(Promise.reject({}), 'Unknown error warning');
    await Promise.resolve();
    expect(warnSpy).toHaveBeenCalledWith('Empty error warning', expect.any(Error));
    expect(warnSpy).toHaveBeenCalledWith('Unknown error warning', {});

    internals.scheduleSocketTeardown();
    repository.subscribe(jest.fn());
    expect(internals.teardownTimer).toBeNull();

    mockFetch.mockRejectedValueOnce(new Error('fatal inbox'));
    await expect(repository.listThreads()).rejects.toThrow('fatal inbox');

    mockFetch.mockRejectedValueOnce(new Error('fatal thread'));
    await expect(repository.getThread('fatal-conversation')).rejects.toThrow('fatal thread');

    internals.threadCache.set(CONVERSATION_ID, { ...createThread(), hasMoreMessages: true });
    mockFetch.mockRejectedValueOnce(new Error('fatal older'));
    await expect(repository.loadOlderMessages(CONVERSATION_ID)).rejects.toThrow('fatal older');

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
              content: 'Remote',
              id: 'remote-message-1',
              senderId: PARTICIPANT_ID,
            },
            {
              content: 'Own',
              id: 'own-message-1',
              senderId: CURRENT_USER_ID,
            },
          ]),
        });
      }

      throw new TypeError(`Unhandled request: ${url}`);
    });

    internals.threadCache.set(CONVERSATION_ID, createThread());
    internals.pendingOperations = [
      {
        id: 'blocking-op',
        kind: 'send',
        clientMessageId: 'blocking-message',
        content: 'Blocking',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:05:00.000Z',
        senderId: CURRENT_USER_ID,
      },
    ];
    internals.flushPendingOperations = jest.fn(async () => undefined);
    await expect(
      repository.editMessage(CONVERSATION_ID, 'own-message-1', CURRENT_USER_ID, 'Queued'),
    ).resolves.toEqual(
      expect.objectContaining({
        messages: expect.arrayContaining([expect.objectContaining({ content: 'Queued' })]),
      }),
    );
    await expect(
      repository.deleteMessage(CONVERSATION_ID, 'remote-message-1', PARTICIPANT_ID),
    ).resolves.toEqual(
      expect.objectContaining({
        messages: expect.not.arrayContaining([expect.objectContaining({ id: 'remote-message-1' })]),
      }),
    );

    internals.pendingOperations = [];
    internals.performEditMessageOnline = jest.fn(async () => {
      throw new Error('fatal edit');
    }) as never;
    await expect(
      repository.editMessage(CONVERSATION_ID, 'own-message-1', CURRENT_USER_ID, 'Fatal'),
    ).rejects.toThrow('fatal edit');

    internals.performEditMessageOnline = jest.fn(async () => {
      throw new TypeError('Network request failed');
    }) as never;
    await expect(
      repository.editMessage(CONVERSATION_ID, 'own-message-1', CURRENT_USER_ID, 'Recoverable'),
    ).resolves.toEqual(
      expect.objectContaining({
        messages: expect.arrayContaining([expect.objectContaining({ content: 'Recoverable' })]),
      }),
    );

    internals.pendingOperations = [];
    internals.threadCache.set(CONVERSATION_ID, createThread());
    internals.performDeleteMessageOnline = jest.fn(async () => {
      throw new Error('fatal delete');
    }) as never;
    await expect(
      repository.deleteMessage(CONVERSATION_ID, 'own-message-1', CURRENT_USER_ID),
    ).rejects.toThrow('fatal delete');

    internals.performDeleteMessageOnline = jest.fn(async () => {
      throw new TypeError('Network request failed');
    }) as never;
    await expect(
      repository.deleteMessage(CONVERSATION_ID, 'own-message-1', CURRENT_USER_ID),
    ).resolves.toEqual(
      expect.objectContaining({
        messages: expect.not.arrayContaining([expect.objectContaining({ id: 'own-message-1' })]),
      }),
    );

    internals.threadCache.set(
      CONVERSATION_ID,
      createThread({
        messages: [
          {
            ...createThread().messages[0]!,
            status: 'read',
          },
        ],
      }),
    );
    await expect(repository.markConversationRead(CONVERSATION_ID)).resolves.toBeUndefined();

    internals.threadCache.set(CONVERSATION_ID, createThread());
    internals.pendingOperations = [
      {
        id: 'pending-read-blocker',
        kind: 'send',
        clientMessageId: 'pending-read-blocker-message',
        content: 'Blocking',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:06:00.000Z',
        senderId: CURRENT_USER_ID,
      },
    ];
    await expect(repository.markConversationRead(CONVERSATION_ID)).resolves.toBeUndefined();

    internals.pendingOperations = [];
    internals.threadCache.set(CONVERSATION_ID, createThread());
    internals.performMarkConversationReadOnline = jest.fn(async () => {
      throw new Error('fatal read');
    }) as never;
    await expect(repository.markConversationRead(CONVERSATION_ID)).rejects.toThrow('fatal read');

    internals.threadCache.set(CONVERSATION_ID, createThread());
    internals.performMarkConversationReadOnline = jest.fn(async () => {
      throw new TypeError('Network request failed');
    }) as never;
    await expect(repository.markConversationRead(CONVERSATION_ID)).resolves.toBeUndefined();

    warnSpy.mockRestore();
    repository.dispose();
  });

  it('covers remaining private helper edge branches', async () => {
    jest.useFakeTimers();
    const repository = new HttpChatRepository(createState);
    const internals = getInternals(repository);

    await AsyncStorage.setItem(
      'parkly.chat.offline.user-1',
      JSON.stringify({
        pendingOperations: [
          {
            id: 'b-op',
            kind: 'mark_read',
            conversationId: CONVERSATION_ID,
            createdAt: '2026-04-18T10:02:00.000Z',
            messageIds: ['message-b'],
          },
          {
            id: 'a-op',
            kind: 'mark_read',
            conversationId: CONVERSATION_ID,
            createdAt: '2026-04-18T10:01:00.000Z',
            messageIds: ['message-a'],
          },
        ],
        threads: [],
      }),
    );
    await repository.listThreads().catch(() => undefined);
    expect(internals.pendingOperations.map((operation) => operation.id)).toEqual(['a-op', 'b-op']);

    internals.requestAttached = jest.fn(async () => {
      throw new Error('user fetch failed');
    }) as never;
    await expect(internals.fetchRemoteUser(PARTICIPANT_ID)).resolves.toBeNull();

    const noCurrentUserRepository = new HttpChatRepository(() => ({
      ...createState(),
      auth: {
        ...createState().auth,
        user: null,
      },
    }));
    const noCurrentUserInternals = getInternals(noCurrentUserRepository);
    noCurrentUserInternals.threadCache.set(CONVERSATION_ID, createThread());
    await expect(
      noCurrentUserInternals.applyReadStateToCachedThread(CONVERSATION_ID, ['remote-message-1']),
    ).resolves.toBeUndefined();
    noCurrentUserInternals.fetchRemoteUser = jest.fn(async () => null) as never;
    await expect(
      noCurrentUserInternals.mapConversationDetailsToThread(
        {
          conversation: {
            id: CONVERSATION_ID,
            user1_id: CURRENT_USER_ID,
            user2_id: PARTICIPANT_ID,
            created_at: '2026-04-18T10:00:00.000Z',
            updated_at: '2026-04-18T10:10:00.000Z',
          },
          messages: [
            {
              id: 'anonymous-message',
              conversation_id: CONVERSATION_ID,
              sender_id: PARTICIPANT_ID,
              content: 'Anonymous',
              status: 'sent',
              sent_at: '2026-04-18T10:02:00.000Z',
              is_edited: false,
              edited_at: null,
            },
          ],
        },
        0,
        1,
      ),
    ).resolves.toEqual(
      expect.objectContaining({
        unreadCount: 1,
      }),
    );
    expect(
      noCurrentUserInternals.mergeRemotePageWithCachedThread(createThread(), 0, createThread()),
    ).toEqual(expect.objectContaining({ unreadCount: 2 }));
    expect(noCurrentUserInternals.applyPendingOperationsToThread(createThread())).toEqual(
      expect.objectContaining({ unreadCount: 2 }),
    );

    await expect(
      internals.applyReadStateToCachedThread(CONVERSATION_ID, []),
    ).resolves.toBeUndefined();

    internals.fetchRemoteUser = jest.fn(async () => ({
      firstname: 'Reversed',
      id: PARTICIPANT_ID,
      lastname: 'Participant',
    })) as never;
    await expect(
      internals.resolveParticipant({
        id: CONVERSATION_ID,
        user1_id: PARTICIPANT_ID,
        user2_id: CURRENT_USER_ID,
        created_at: '2026-04-18T10:00:00.000Z',
        updated_at: '2026-04-18T10:10:00.000Z',
      }),
    ).resolves.toEqual(
      expect.objectContaining({
        id: PARTICIPANT_ID,
        name: 'Reversed Participant',
      }),
    );

    internals.threadCache.set(CONVERSATION_ID, createThread());
    await expect(
      internals.handleSocketMessage(
        JSON.stringify({
          data: {
            message_id: 'remote-message-1',
          },
          type: 'marked_read',
        }),
      ),
    ).resolves.toBeUndefined();

    internals.pendingOperations = [];
    await expect(
      internals.updateQueuedPendingSendMessage(CONVERSATION_ID, 'missing-local', 'No pending'),
    ).rejects.toThrow('Queued message could not be found.');

    internals.pendingOperations = [
      {
        id: 'send-op',
        kind: 'send',
        clientMessageId: 'missing-local',
        content: 'Missing',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:00:00.000Z',
        senderId: CURRENT_USER_ID,
      },
    ];
    internals.threadCache.set(CONVERSATION_ID, createThread());
    await expect(
      internals.updateQueuedPendingSendMessage(CONVERSATION_ID, 'missing-local', 'No message'),
    ).rejects.toThrow('Message not found.');

    internals.pendingOperations = [
      {
        id: 'missing-edit-op',
        kind: 'edit',
        content: 'Missing edit',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:00:00.000Z',
        messageId: 'missing-message',
        senderId: CURRENT_USER_ID,
      },
    ];
    expect(internals.applyPendingOperationsToThread(createThread())).toEqual(
      expect.objectContaining({
        messages: expect.not.arrayContaining([
          expect.objectContaining({ content: 'Missing edit' }),
        ]),
      }),
    );

    internals.flushPendingOperations = jest.fn(async () => undefined);
    internals.threadCache.set(
      CONVERSATION_ID,
      createThread({
        messages: [
          {
            ...createThread().messages[1]!,
            syncState: 'pending_send',
          },
        ],
      }),
    );
    await expect(
      internals.queueEditMessage(
        CONVERSATION_ID,
        'own-message-1',
        CURRENT_USER_ID,
        'Still pending',
      ),
    ).resolves.toEqual(
      expect.objectContaining({
        messages: expect.arrayContaining([expect.objectContaining({ syncState: 'pending_send' })]),
      }),
    );

    const noCurrentUserDeleteRepository = new HttpChatRepository(() => ({
      ...createState(),
      auth: {
        ...createState().auth,
        user: null,
      },
    }));
    const noCurrentUserDeleteInternals = getInternals(noCurrentUserDeleteRepository);
    noCurrentUserDeleteInternals.flushPendingOperations = jest.fn(async () => undefined);
    noCurrentUserDeleteInternals.threadCache.set(CONVERSATION_ID, createThread());
    noCurrentUserDeleteInternals.pendingOperations = [
      {
        id: 'delete-existing',
        kind: 'delete',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:00:00.000Z',
        messageId: 'own-message-1',
        senderId: CURRENT_USER_ID,
      },
    ];
    await expect(
      noCurrentUserDeleteInternals.queueDeleteMessage(
        CONVERSATION_ID,
        'own-message-1',
        CURRENT_USER_ID,
      ),
    ).resolves.toEqual(expect.objectContaining({ unreadCount: 1 }));

    internals.websocketConnectPromise = Promise.resolve();
    await expect(internals.ensureSocketConnected(false)).resolves.toBeUndefined();
    internals.websocketConnectPromise = null;

    const connectingRepository = new HttpChatRepository(createState);
    const connectingInternals = getInternals(connectingRepository);
    const connectPromise = connectingInternals.ensureSocketConnected(false);
    await flushMicrotasks();
    const connectedWebSocket = MockWebSocket.instances[MockWebSocket.instances.length - 1];
    await expect(connectPromise).resolves.toBeUndefined();
    connectedWebSocket.onerror?.({ type: 'late-error' });
    connectedWebSocket.onclose?.({ type: 'late-close' });
    connectingRepository.dispose();

    internals.websocket = {
      close: jest.fn(),
      readyState: MockWebSocket.CLOSED,
      send: jest.fn(),
    };
    internals.startPingLoop();
    jest.advanceTimersByTime(30000);
    expect(internals.websocket.send).not.toHaveBeenCalled();
    internals.stopPingLoop();

    const recoverableFlushRepository = new HttpChatRepository(createState);
    const recoverableFlushInternals = getInternals(recoverableFlushRepository);
    recoverableFlushInternals.ensurePersistenceReady = jest.fn(async () => undefined);
    recoverableFlushInternals.websocket = {
      close: jest.fn(),
      readyState: MockWebSocket.OPEN,
      send: jest.fn(),
    };
    recoverableFlushInternals.flushSinglePendingOperation = jest.fn(async () => {
      throw new TypeError('Network request failed');
    }) as never;
    recoverableFlushInternals.pendingOperations = [
      {
        id: 'recoverable-op',
        kind: 'delete',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:00:00.000Z',
        messageId: 'own-message-1',
        senderId: CURRENT_USER_ID,
      },
    ];
    await expect(recoverableFlushInternals.flushPendingOperations()).resolves.toBeUndefined();

    const fatalFlushRepository = new HttpChatRepository(createState);
    const fatalFlushInternals = getInternals(fatalFlushRepository);
    fatalFlushInternals.ensurePersistenceReady = jest.fn(async () => undefined);
    fatalFlushInternals.websocket = {
      close: jest.fn(),
      readyState: MockWebSocket.OPEN,
      send: jest.fn(),
    };
    fatalFlushInternals.flushSinglePendingOperation = jest.fn(async () => {
      throw new Error('fatal flush');
    }) as never;
    fatalFlushInternals.pendingOperations = [
      {
        id: 'fatal-op',
        kind: 'delete',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:00:00.000Z',
        messageId: 'own-message-1',
        senderId: CURRENT_USER_ID,
      },
    ];
    const warnSpy = jest.spyOn(logger, 'warn').mockImplementation(() => undefined);
    await expect(fatalFlushInternals.flushPendingOperations()).resolves.toBeUndefined();
    expect(warnSpy).toHaveBeenCalledWith(
      'Queued chat operation failed and will be retried later.',
      expect.any(Error),
    );
    warnSpy.mockRestore();

    const markReadFlushRepository = new HttpChatRepository(createState);
    const markReadFlushInternals = getInternals(markReadFlushRepository);
    markReadFlushInternals.threadCache.set(CONVERSATION_ID, createThread());
    markReadFlushInternals.ensurePersistenceReady = jest.fn(async () => undefined);
    markReadFlushInternals.websocket = {
      close: jest.fn(),
      readyState: MockWebSocket.OPEN,
      send: jest.fn(),
    };
    markReadFlushInternals.pendingOperations = [
      {
        id: 'mark-read-flush',
        kind: 'mark_read',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:00:00.000Z',
        messageIds: ['remote-message-1'],
      },
    ];
    await expect(markReadFlushInternals.flushPendingOperations()).resolves.toBeUndefined();

    const pollRepository = new HttpChatRepository(createState);
    const pollInternals = getInternals(pollRepository);
    const fallbackThread = createThread();
    pollInternals.fetchRemoteThread = jest.fn(async () => fallbackThread) as never;
    const pollPromise = pollInternals.pollRemoteThread(
      CONVERSATION_ID,
      () => false,
      'poll fallback',
    );
    for (let attempt = 0; attempt < SOCKET_POLL_ATTEMPTS - 1; attempt += 1) {
      await flushMicrotasks();
      jest.advanceTimersByTime(SOCKET_POLL_INTERVAL_MS);
    }
    await expect(pollPromise).resolves.toEqual(fallbackThread);

    const invalidSendRepository = new HttpChatRepository(createState);
    const invalidSendInternals = getInternals(invalidSendRepository);
    invalidSendInternals.threadCache.set(CONVERSATION_ID, createThread());
    invalidSendInternals.sendSocketEvent = jest.fn(async () => undefined);
    invalidSendInternals.pollRemoteThread = jest.fn(async (_conversationId, predicate) => {
      const sentThread = createThread({
        messages: [
          {
            ...createThread().messages[1]!,
            content: 'Invalid date send',
            sentAt: '2026-04-18T10:20:00.000Z',
          },
        ],
      });
      predicate(sentThread);
      return sentThread;
    });
    invalidSendInternals.pendingOperations = [
      {
        id: 'invalid-date-send',
        kind: 'send',
        clientMessageId: 'local-invalid-date',
        content: 'Invalid date send',
        conversationId: CONVERSATION_ID,
        createdAt: 'not-a-date',
        senderId: CURRENT_USER_ID,
      },
    ];
    await invalidSendInternals.flushSinglePendingOperation(
      invalidSendInternals.pendingOperations[0]!,
    );

    const flushRepository = new HttpChatRepository(createState);
    const flushInternals = getInternals(flushRepository);
    flushInternals.threadCache.set(CONVERSATION_ID, createThread());
    flushInternals.sendSocketEvent = jest.fn(async () => undefined);
    flushInternals.pollRemoteThread = jest.fn(async (_conversationId, predicate) => {
      const editThread = createThread({
        messages: [
          {
            ...createThread().messages[1]!,
            content: 'Queued edit',
            isEdited: true,
          },
        ],
      });
      predicate(editThread);
      return editThread;
    });
    flushInternals.pendingOperations = [
      {
        id: 'edit-op',
        kind: 'edit',
        content: 'Queued edit',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:00:00.000Z',
        messageId: 'own-message-1',
        senderId: CURRENT_USER_ID,
      },
    ];
    await flushInternals.flushSinglePendingOperation(flushInternals.pendingOperations[0]!);

    flushInternals.pollRemoteThread = jest.fn(async (_conversationId, predicate) => {
      const deleteThread = createThread({
        messages: [
          {
            ...createThread().messages[0]!,
            id: 'other-message',
          },
        ],
      });
      predicate(deleteThread);
      return deleteThread;
    });
    flushInternals.pendingOperations = [
      {
        id: 'delete-op',
        kind: 'delete',
        conversationId: CONVERSATION_ID,
        createdAt: '2026-04-18T10:00:00.000Z',
        messageId: 'own-message-1',
        senderId: CURRENT_USER_ID,
      },
    ];
    await flushInternals.flushSinglePendingOperation(flushInternals.pendingOperations[0]!);

    internals.requestAttached = jest.fn(async () => null) as never;
    await expect(internals.fetchUserAvatarUrl(PARTICIPANT_ID)).resolves.toBeNull();

    jest.useRealTimers();
  });

  it('normalizes remote avatar URL payloads and failures', async () => {
    const repository = new HttpChatRepository(createState);
    const internals = getInternals(repository);

    internals.requestAttached = jest
      .fn()
      .mockResolvedValueOnce('https://cdn.test/string.png')
      .mockResolvedValueOnce({ download_url: 'https://cdn.test/snake.png' })
      .mockResolvedValueOnce({ downloadUrl: 'https://cdn.test/camel.png' })
      .mockResolvedValueOnce({ url: 'https://cdn.test/url.png' })
      .mockResolvedValueOnce({})
      .mockRejectedValueOnce(new Error('avatar failed')) as never;

    await expect(internals.fetchUserAvatarUrl(PARTICIPANT_ID)).resolves.toBe(
      'https://cdn.test/string.png',
    );
    await expect(internals.fetchUserAvatarUrl(PARTICIPANT_ID)).resolves.toBe(
      'https://cdn.test/snake.png',
    );
    await expect(internals.fetchUserAvatarUrl(PARTICIPANT_ID)).resolves.toBe(
      'https://cdn.test/camel.png',
    );
    await expect(internals.fetchUserAvatarUrl(PARTICIPANT_ID)).resolves.toBe(
      'https://cdn.test/url.png',
    );
    await expect(internals.fetchUserAvatarUrl(PARTICIPANT_ID)).resolves.toBeNull();
    await expect(internals.fetchUserAvatarUrl(PARTICIPANT_ID)).resolves.toBeNull();
  });

  it('covers remaining fetch, participant, and socket connection branches', async () => {
    const repository = new HttpChatRepository(createState);
    const internals = getInternals(repository);

    internals.requestAttached = jest.fn(async (path: string) => {
      if (path.includes('/avatar/url')) {
        return { url: 'https://cdn.test/avatar.png' };
      }

      if (path.includes('/api/users/')) {
        return {
          firstname: 'Photo',
          id: PARTICIPANT_ID,
          is_online: 'online',
          lastname: 'User',
          photo_id: 'photo-1',
        };
      }

      return {
        conversation: {
          id: CONVERSATION_ID,
          user1_id: CURRENT_USER_ID,
          user2_id: PARTICIPANT_ID,
          created_at: '2026-04-18T10:00:00.000Z',
          updated_at: '2026-04-18T10:10:00.000Z',
        },
        messages: [],
      };
    }) as never;

    await expect(internals.fetchRemoteThread(CONVERSATION_ID)).resolves.toMatchObject({
      participant: expect.objectContaining({
        avatarUrl: 'https://cdn.test/avatar.png',
        photoId: 'photo-1',
      }),
    });

    internals.requestAttached = jest.fn(async () => {
      throw new Error('user missing');
    }) as never;
    await expect(
      internals.resolveParticipant({
        id: CONVERSATION_ID,
        user1_id: CURRENT_USER_ID,
        user2_id: 'missing-user',
        created_at: '2026-04-18T10:00:00.000Z',
        updated_at: '2026-04-18T10:10:00.000Z',
      }),
    ).resolves.toEqual(
      expect.objectContaining({
        id: 'missing-user',
        isOnline: false,
        name: 'User g-user',
      }),
    );

    internals.fetchRemoteThread = jest.fn(async () =>
      createThread({
        conversation: {
          ...createThread().conversation,
          updatedAt: '2026-04-18T10:10:00.000Z',
        },
      }),
    );
    await expect(
      internals.fetchThreadFromConversation({
        id: CONVERSATION_ID,
        user1_id: CURRENT_USER_ID,
        user2_id: PARTICIPANT_ID,
        created_at: '2026-04-18T10:00:00.000Z',
        updated_at: '2026-04-18T10:11:00.000Z',
      }),
    ).resolves.toMatchObject({
      conversation: expect.objectContaining({
        updatedAt: '2026-04-18T10:11:00.000Z',
      }),
    });

    const pendingRepository = new HttpChatRepository(createState);
    const pendingInternals = getInternals(pendingRepository);
    const pendingPromise = new Promise<void>(() => undefined);
    pendingInternals.websocketConnectPromise = pendingPromise;
    expect(pendingInternals.ensureSocketConnected(false)).toBeInstanceOf(Promise);

    const closingRepository = new HttpChatRepository(createState);
    const closingInternals = getInternals(closingRepository);
    const closePromise = closingInternals.ensureSocketConnected(false);
    const closingWebSocket = MockWebSocket.instances[MockWebSocket.instances.length - 1];
    closingWebSocket.onclose?.({ type: 'closed-before-open' });
    await expect(closePromise).rejects.toThrow('Chat realtime connection closed.');

    repository.dispose();
    pendingRepository.dispose();
    closingRepository.dispose();
  });
});
