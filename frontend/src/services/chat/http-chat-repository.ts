import type { AuthUser } from '@/services/auth/types';
import {
  asRecord,
  buildApiUrl,
  buildWebSocketUrl,
  extractResponseMessage,
  extractStringField,
  fetchWithTimeout,
  parseJsonResponse,
} from '@/services/shared/http';
import { ReconnectBackoff } from '@/services/shared/reconnect-backoff';
import type { RootState } from '@/store/store';
import { getChatAvatarColor, getInitials, getShortDisplayName } from '@/utils/chat';
import { logger } from '@/utils/logger';

import {
  CHAT_LOCAL_MESSAGE_ID_PREFIX,
  CHAT_OPERATION_ID_PREFIX,
  CHAT_PAGE_SIZE,
  INBOX_FETCH_STALE_MS,
  SOCKET_IDLE_TEARDOWN_DELAY_MS,
  SOCKET_PING_INTERVAL_MS,
  SOCKET_POLL_ATTEMPTS,
  SOCKET_POLL_INTERVAL_MS,
} from './constants';
import {
  loadPersistedChatState,
  type PendingChatOperation,
  savePersistedChatState,
} from './offline-store';
import type {
  ChatConversation,
  ChatMessage,
  ChatMessageStatus,
  ChatParticipant,
  ChatRepository,
  ChatRepositoryEvent,
  ChatRepositoryListener,
  ChatThread,
} from './types';
import {
  cloneThread,
  cloneThreads,
  countLoadedRemoteMessages,
  createChatLocalId,
  getCachedThreadOrThrow,
  getLoadedMessageCount,
  isPendingLocalMessage,
  isUnreadIncomingMessage,
  mergeMessagesById,
  sleep,
  sortMessages,
  sortThreads,
} from './utils';

type HttpConversation = {
  id: string;
  user1_id: string;
  user2_id: string;
  created_at: string;
  updated_at: string;
};

type HttpMessage = {
  id: string;
  conversation_id: string;
  sender_id: string;
  content: string;
  status: string;
  sent_at: string;
  is_edited: boolean;
  edited_at?: string | null;
};

type HttpConversationDetails = {
  conversation: HttpConversation;
  messages: HttpMessage[];
};

type HttpUser = {
  active?: boolean | number | string | null;
  connected?: boolean | number | string | null;
  id: string;
  is_active?: boolean | number | string | null;
  is_online?: boolean | number | string | null;
  isActive?: boolean | number | string | null;
  isOnline?: boolean | number | string | null;
  firstname: string;
  lastname: string;
  online?: boolean | number | string | null;
  presence?: boolean | number | string | null;
  presence_status?: boolean | number | string | null;
  presenceStatus?: boolean | number | string | null;
  status?: boolean | number | string | null;
  email?: string;

  photo_id?: string | null;
  photoId?: string | null;
  photoID?: string | null;
};

type HttpEnvelope<T> = {
  attached?: T;
  error?: string | null;
  message?: string;
};

type SocketEvent = {
  data?: unknown;
  message?: string;
  type?: string;
};

type SocketConnectionState = 'connected' | 'connecting' | 'disconnected';

function extractBooleanField(value: Record<string, unknown>, keys: string[]): boolean | null {
  for (const key of keys) {
    const current = value[key];
    if (typeof current === 'boolean') {
      return current;
    }

    if (typeof current === 'number') {
      if (current === 1) {
        return true;
      }

      if (current === 0) {
        return false;
      }
    }

    if (typeof current === 'string') {
      const normalized = current.trim().toLowerCase();
      if (['1', 'active', 'connected', 'online', 'true'].includes(normalized)) {
        return true;
      }

      if (['0', 'disconnected', 'false', 'inactive', 'offline'].includes(normalized)) {
        return false;
      }
    }
  }
  return null;
}

function extractNestedRecord(
  value: Record<string, unknown>,
  keys: string[],
): Record<string, unknown> | null {
  for (const key of keys) {
    const current = asRecord(value[key]);
    if (current) {
      return current;
    }
  }

  return null;
}

const PRESENCE_USER_ID_KEYS = ['user_id', 'userId', 'userID', 'id'];
const PRESENCE_STATE_KEYS = [
  'online',
  'is_online',
  'isOnline',
  'connected',
  'active',
  'is_active',
  'isActive',
  'status',
  'presence',
  'presence_status',
  'presenceStatus',
  'connection_status',
  'connectionStatus',
];

function extractPresenceUserId(payload: Record<string, unknown>) {
  return (
    extractStringField(payload, PRESENCE_USER_ID_KEYS) ??
    extractStringField(
      extractNestedRecord(payload, ['user', 'participant']) ?? {},
      PRESENCE_USER_ID_KEYS,
    )
  );
}

function extractPresenceState(payload: Record<string, unknown>) {
  return (
    extractBooleanField(payload, PRESENCE_STATE_KEYS) ??
    extractBooleanField(
      extractNestedRecord(payload, ['user', 'participant']) ?? {},
      PRESENCE_STATE_KEYS,
    )
  );
}

function isPresenceEventType(eventType: string) {
  return ['presence', 'presence_update', 'status_update', 'user_presence', 'user_status'].includes(
    eventType,
  );
}

function shouldRefreshThreadsForSocketEvent(eventType: string) {
  return [
    'conversation_updated',
    'delete_message',
    'deleted_message',
    'edit_message',
    'edited_message',
    'message_created',
    'message_deleted',
    'message_edited',
    'message_removed',
    'message_sent',
    'message_updated',
    'new_message',
    'remove_message',
    'marked_read',
    'mark_read',
    'marked_delivered',
    'mark_delivered',
  ].includes(eventType);
}

function getErrorMessage(error: unknown) {
  if (error instanceof Error && error.message.trim().length > 0) {
    return error.message;
  }

  if (typeof error === 'string' && error.trim().length > 0) {
    return error;
  }

  return 'Unknown error';
}

function isRecoverableChatError(error: unknown) {
  if (error instanceof TypeError) {
    return true;
  }

  const message = getErrorMessage(error).toLowerCase();
  return (
    message.includes('network request failed') ||
    message.includes('network error') ||
    message.includes('fetch') ||
    message.includes('socket') ||
    message.includes('realtime connection') ||
    message.includes('internet')
  );
}

function toChatStatus(status: string): ChatMessageStatus {
  if (status === 'read' || status === 'delivered') {
    return status;
  }
  return 'sent';
}

// The end of the id, because our ids are UUIDv7: they start with the time they were made,
// so users who signed up within hours of each other share the first characters.
function buildFallbackName(userId: string) {
  return `User ${userId.slice(-6)}`;
}

function buildParticipantName(
  user: Pick<HttpUser, 'firstname' | 'lastname'> | AuthUser,
  fallbackId: string,
) {
  const fullName = `${user.firstname} ${user.lastname}`.trim();
  if (fullName.length > 0) {
    return fullName;
  }
  return buildFallbackName(fallbackId);
}

function getLatestActivityTimestamp(thread: ChatThread, operations: PendingChatOperation[]) {
  const timestamps = [
    thread.conversation.createdAt,
    thread.conversation.updatedAt,
    thread.messages[thread.messages.length - 1]?.sentAt,
    ...operations.map((operation) => operation.createdAt),
  ].filter((value): value is string => typeof value === 'string' && value.length > 0);

  return timestamps.reduce((latest, current) => {
    if (new Date(current).getTime() > new Date(latest).getTime()) {
      return current;
    }
    return latest;
  });
}

export function extractUserPhotoId(user: HttpUser | null): string | null {
  if (!user) {
    return null;
  }

  return (
    extractStringField(user as unknown as Record<string, unknown>, [
      'photo_id',
      'photoId',
      'photoID',
    ]) ?? null
  );
}

export class HttpChatRepository implements ChatRepository {
  private readonly listeners = new Set<ChatRepositoryListener>();
  private readonly threadCache = new Map<string, ChatThread>();
  private readonly userCache = new Map<string, HttpUser>();
  private readonly presenceByUserId = new Map<string, boolean>();

  private pendingOperations: PendingChatOperation[] = [];
  private persistencePromise: Promise<void> | null = null;
  private persistenceUserId: string | null = null;
  private flushPromise: Promise<void> | null = null;
  private inboxFetchPromise: Promise<ChatThread[]> | null = null;
  private lastInboxFetchAt = 0;
  private readonly threadFetchPromises = new Map<string, Promise<ChatThread>>();
  private readonly olderMessageFetchPromises = new Map<string, Promise<ChatThread>>();

  private websocket: WebSocket | null = null;
  private websocketConnectPromise: Promise<void> | null = null;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private readonly reconnectBackoff = new ReconnectBackoff();
  private teardownTimer: ReturnType<typeof setTimeout> | null = null;
  private pingTimer: ReturnType<typeof setInterval> | null = null;
  private connectionState: SocketConnectionState = 'disconnected';

  constructor(private readonly getState: () => RootState) {}

  subscribe(listener: ChatRepositoryListener) {
    if (this.teardownTimer) {
      clearTimeout(this.teardownTimer);
      this.teardownTimer = null;
    }

    this.listeners.add(listener);
    listener({ type: 'connection_changed', state: this.connectionState });
    this.runBackgroundChatTask(this.ensurePersistenceReady(), 'Chat persistence setup failed.');
    this.runBackgroundChatTask(this.ensureSocketConnected(true), 'Chat socket connection failed.');
    this.runBackgroundChatTask(
      this.flushPendingOperations(),
      'Queued chat operations flush failed.',
    );

    return () => {
      this.listeners.delete(listener);
      if (this.listeners.size === 0) {
        this.scheduleSocketTeardown();
      }
    };
  }

  async listThreads(): Promise<ChatThread[]> {
    await this.ensurePersistenceReady();

    if (this.threadCache.size > 0 && Date.now() - this.lastInboxFetchAt < INBOX_FETCH_STALE_MS) {
      return cloneThreads(sortThreads([...this.threadCache.values()]));
    }

    if (this.inboxFetchPromise) {
      return cloneThreads(await this.inboxFetchPromise);
    }

    const fetchPromise = (async () => {
      try {
        const conversations = await this.requestAttached<HttpConversation[]>(
          '/api/chat/inbox?limit=50&offset=0',
          {
            method: 'GET',
          },
          'Inbox fetch failed',
        );

        const threads = await Promise.all(
          conversations.map((conversation) => this.fetchThreadFromConversation(conversation)),
        );

        this.lastInboxFetchAt = Date.now();
        await this.persistState();
        return cloneThreads(sortThreads(threads));
      } catch (error) {
        if (isRecoverableChatError(error) && this.threadCache.size > 0) {
          return cloneThreads(sortThreads([...this.threadCache.values()]));
        }

        throw error;
      }
    })();

    this.inboxFetchPromise = fetchPromise;

    try {
      return cloneThreads(await fetchPromise);
    } finally {
      this.inboxFetchPromise = null;
    }
  }

  async getOrCreateConversation(recipientId: string): Promise<ChatConversation> {
    const raw = await this.requestAttached<HttpConversation>(
      '/api/chat/conversations',
      {
        method: 'POST',
        body: JSON.stringify({ recipient_id: recipientId }),
      },
      'Failed to open conversation',
    );
    return this.mapConversation(raw);
  }

  async getThread(conversationId: string): Promise<ChatThread> {
    await this.ensurePersistenceReady();

    const existingFetch = this.threadFetchPromises.get(conversationId);
    if (existingFetch) {
      return cloneThread(await existingFetch);
    }

    const fetchPromise = (async () => {
      try {
        const remoteThread = await this.fetchRemoteThread(conversationId, 0);
        const mergedThread = this.mergeRemotePageWithCachedThread(
          remoteThread,
          0,
          this.threadCache.get(conversationId),
        );
        const nextThread = this.applyPendingOperationsToThread(mergedThread);
        this.threadCache.set(conversationId, cloneThread(nextThread));
        await this.persistState();
        return cloneThread(nextThread);
      } catch (error) {
        if (isRecoverableChatError(error) && this.threadCache.has(conversationId)) {
          return cloneThread(getCachedThreadOrThrow(this.threadCache, conversationId));
        }

        throw error;
      }
    })();

    this.threadFetchPromises.set(conversationId, fetchPromise);

    try {
      return cloneThread(await fetchPromise);
    } finally {
      this.threadFetchPromises.delete(conversationId);
    }
  }

  async loadOlderMessages(conversationId: string): Promise<ChatThread> {
    await this.ensurePersistenceReady();

    const existingFetch = this.olderMessageFetchPromises.get(conversationId);
    if (existingFetch) {
      return cloneThread(await existingFetch);
    }

    const fetchPromise = (async () => {
      const cachedThread = getCachedThreadOrThrow(this.threadCache, conversationId);
      if (!cachedThread.hasMoreMessages) {
        return cloneThread(cachedThread);
      }

      const offset = getLoadedMessageCount(cachedThread);

      try {
        const olderPage = await this.fetchRemoteThread(conversationId, offset);
        const mergedThread = this.mergeRemotePageWithCachedThread(olderPage, offset, cachedThread);
        const nextThread = this.applyPendingOperationsToThread(mergedThread);
        this.threadCache.set(conversationId, cloneThread(nextThread));
        await this.persistState();
        return cloneThread(nextThread);
      } catch (error) {
        if (isRecoverableChatError(error)) {
          return cloneThread(getCachedThreadOrThrow(this.threadCache, conversationId));
        }

        throw error;
      }
    })();

    this.olderMessageFetchPromises.set(conversationId, fetchPromise);

    try {
      return cloneThread(await fetchPromise);
    } finally {
      this.olderMessageFetchPromises.delete(conversationId);
    }
  }

  async sendMessage(
    conversationId: string,
    _senderId: string,
    content: string,
  ): Promise<ChatThread> {
    await this.ensurePersistenceReady();

    const trimmedContent = content.trim();
    const currentUserId = this.getCurrentUser()?.id;

    if (!currentUserId) {
      throw new Error('Chat is unavailable: missing authenticated user.');
    }

    return this.queueSendMessage(conversationId, currentUserId, trimmedContent);
  }

  async editMessage(
    conversationId: string,
    messageId: string,
    senderId: string,
    content: string,
  ): Promise<ChatThread> {
    await this.ensurePersistenceReady();

    const trimmedContent = content.trim();
    const thread = await this.getThread(conversationId);
    const message = thread.messages.find((candidate) => candidate.id === messageId);

    if (!message) {
      throw new Error('Message not found.');
    }

    if (message.senderId !== senderId) {
      throw new Error('Only the sender can edit this message.');
    }

    if (message.syncState === 'pending_send') {
      return this.updateQueuedPendingSendMessage(conversationId, messageId, trimmedContent);
    }

    if (this.pendingOperations.length > 0) {
      return this.queueEditMessage(conversationId, messageId, senderId, trimmedContent);
    }

    try {
      return await this.performEditMessageOnline(conversationId, messageId, trimmedContent);
    } catch (error) {
      if (!isRecoverableChatError(error)) {
        throw error;
      }

      return this.queueEditMessage(conversationId, messageId, senderId, trimmedContent);
    }
  }

  async deleteMessage(
    conversationId: string,
    messageId: string,
    senderId: string,
  ): Promise<ChatThread> {
    await this.ensurePersistenceReady();

    const thread = await this.getThread(conversationId);
    const message = thread.messages.find((candidate) => candidate.id === messageId);

    if (!message) {
      throw new Error('Message not found.');
    }

    if (message.senderId !== senderId) {
      throw new Error('Only the sender can remove this message.');
    }

    if (message.syncState === 'pending_send') {
      return this.removeQueuedPendingSendMessage(conversationId, messageId);
    }

    if (this.pendingOperations.length > 0) {
      return this.queueDeleteMessage(conversationId, messageId, senderId);
    }

    try {
      return await this.performDeleteMessageOnline(conversationId, messageId);
    } catch (error) {
      if (!isRecoverableChatError(error)) {
        throw error;
      }

      return this.queueDeleteMessage(conversationId, messageId, senderId);
    }
  }

  async markConversationRead(conversationId: string): Promise<void> {
    await this.ensurePersistenceReady();

    const currentUserId = this.getCurrentUser()?.id;
    if (!currentUserId) {
      throw new Error('Chat is unavailable: missing authenticated user.');
    }

    const thread = getCachedThreadOrThrow(this.threadCache, conversationId);
    const unreadIncomingMessages = thread.messages.filter(
      (message) => message.senderId !== currentUserId && message.status !== 'read',
    );

    if (unreadIncomingMessages.length === 0) {
      return;
    }

    if (this.pendingOperations.length > 0) {
      await this.queueMarkConversationRead(
        conversationId,
        unreadIncomingMessages.map((m) => m.id),
        false,
      );
      return;
    }

    try {
      await this.performMarkConversationReadOnline(
        conversationId,
        unreadIncomingMessages.map((m) => m.id),
      );
    } catch (error) {
      if (!isRecoverableChatError(error)) {
        throw error;
      }

      await this.queueMarkConversationRead(
        conversationId,
        unreadIncomingMessages.map((m) => m.id),
        false,
      );
    }
  }

  dispose() {
    this.listeners.clear();
    this.threadCache.clear();
    this.userCache.clear();
    this.presenceByUserId.clear();
    this.pendingOperations = [];
    this.persistencePromise = null;
    this.persistenceUserId = null;
    this.flushPromise = null;
    this.inboxFetchPromise = null;
    this.lastInboxFetchAt = 0;
    this.threadFetchPromises.clear();
    this.olderMessageFetchPromises.clear();
    this.teardownSocket();
  }

  private emit(event: ChatRepositoryEvent) {
    for (const listener of this.listeners) {
      listener(event);
    }
  }

  private getCurrentUser() {
    return this.getState().auth.user;
  }

  private getAccessToken() {
    return this.getState().auth.accessToken;
  }

  private getCurrentUserId() {
    return this.getCurrentUser()?.id ?? null;
  }

  private async ensurePersistenceReady() {
    const userId = this.getCurrentUserId();
    if (!userId) {
      return;
    }

    if (this.persistencePromise && this.persistenceUserId === userId) {
      return this.persistencePromise;
    }

    this.persistenceUserId = userId;
    this.persistencePromise = (async () => {
      const persistedState = await loadPersistedChatState(userId);
      this.threadCache.clear();
      this.pendingOperations = persistedState.pendingOperations.sort((left, right) =>
        left.createdAt.localeCompare(right.createdAt),
      );

      for (const thread of persistedState.threads) {
        const normalizedThread = this.applyPendingOperationsToThread(thread);
        this.threadCache.set(thread.conversation.id, normalizedThread);
      }
    })();

    return this.persistencePromise;
  }

  private async persistState() {
    const userId = this.getCurrentUserId();
    if (!userId) {
      return;
    }

    await savePersistedChatState(userId, {
      pendingOperations: this.pendingOperations,
      threads: sortThreads([...this.threadCache.values()]),
    });
  }

  private buildSocketUrl(accessToken: string) {
    return buildWebSocketUrl(
      '/api/chat/ws',
      accessToken,
      'Chat is unavailable: EXPO_PUBLIC_API_URL is not configured.',
    );
  }

  private async requestAttached<T>(
    path: string,
    init: RequestInit,
    fallbackMessage: string,
  ): Promise<T> {
    const accessToken = this.getAccessToken();
    if (!accessToken) {
      throw new Error('Chat is unavailable: missing access token.');
    }

    const headers = new Headers(init.headers);
    headers.set('Accept', 'application/json');
    headers.set('Authorization', `Bearer ${accessToken}`);
    if (init.body && !headers.has('Content-Type')) {
      headers.set('Content-Type', 'application/json');
    }

    const response = await fetchWithTimeout(
      buildApiUrl(path, 'Chat is unavailable: EXPO_PUBLIC_API_URL is not configured.'),
      {
        ...init,
        headers,
      },
    );

    const payload = await parseJsonResponse(response);

    if (!response.ok) {
      throw new Error(extractResponseMessage(payload, fallbackMessage));
    }

    const envelope = payload as HttpEnvelope<T> | null;
    if (envelope?.attached != null) {
      return envelope.attached;
    }

    throw new Error(extractResponseMessage(payload, fallbackMessage));
  }

  private async fetchThreadFromConversation(conversation: HttpConversation) {
    const remoteThread = await this.fetchRemoteThread(conversation.id, 0);
    const withInboxTimestamp =
      remoteThread.conversation.updatedAt === conversation.updated_at
        ? remoteThread
        : {
            ...remoteThread,
            conversation: {
              ...remoteThread.conversation,
              updatedAt: conversation.updated_at,
            },
          };

    const mergedThread = this.mergeRemotePageWithCachedThread(
      withInboxTimestamp,
      0,
      this.threadCache.get(conversation.id),
    );
    const nextThread = this.applyPendingOperationsToThread(mergedThread);
    this.threadCache.set(conversation.id, cloneThread(nextThread));
    return nextThread;
  }

  private async fetchRemoteThread(conversationId: string, offset = 0, limit = CHAT_PAGE_SIZE) {
    const details = await this.requestAttached<HttpConversationDetails>(
      `/api/chat/conversations/${conversationId}?limit=${limit}&offset=${offset}`,
      {
        method: 'GET',
      },
      'Conversation fetch failed',
    );

    return this.mapConversationDetailsToThread(details, offset, limit);
  }

  private async resolveParticipant(conversation: HttpConversation): Promise<ChatParticipant> {
    const currentUser = this.getCurrentUser();
    const currentUserId = currentUser?.id;
    const participantId = String(
      String(conversation.user1_id) === currentUserId
        ? conversation.user2_id
        : conversation.user1_id,
    );

    /* istanbul ignore next -- participantId is selected as the other conversation user. */
    const currentUserAsRemote =
      currentUser && currentUser.id === participantId
        ? {
            firstname: currentUser.firstname,
            id: currentUser.id,
            lastname: currentUser.lastname,
          }
        : null;

    // If no WebSocket presence event has arrived for this participant yet, bypass the
    // user cache and do a fresh fetch — the profile endpoint may return is_online.
    const hasLivePresence = this.presenceByUserId.has(participantId);
    const remoteUser =
      currentUserAsRemote ??
      (hasLivePresence
        ? (this.userCache.get(participantId) ?? (await this.fetchRemoteUser(participantId)))
        : await this.fetchRemoteUser(participantId));

    const name = remoteUser
      ? buildParticipantName(remoteUser, participantId)
      : buildFallbackName(participantId);

    const photoId = extractUserPhotoId(remoteUser);
    const avatarUrl = photoId ? await this.fetchUserAvatarUrl(participantId) : null;

    return {
      id: participantId,
      name,
      shortName: getShortDisplayName(name),
      initials: getInitials(name),
      avatarColor: getChatAvatarColor(participantId),
      avatarUrl,
      photoId,
      isOnline:
        this.presenceByUserId.get(participantId) ??
        (remoteUser
          ? extractPresenceState(remoteUser as unknown as Record<string, unknown>)
          : null) ??
        false,
    };
  }

  private async fetchRemoteUser(userId: string) {
    try {
      const user = await this.requestAttached<HttpUser>(
        `/api/users/${userId}`,
        {
          method: 'GET',
        },
        'User fetch failed',
      );
      this.userCache.set(userId, user);
      return user;
    } catch {
      return null;
    }
  }

  private mapConversation(conversation: HttpConversation): ChatConversation {
    return {
      id: String(conversation.id),
      user1Id: String(conversation.user1_id),
      user2Id: String(conversation.user2_id),
      createdAt: conversation.created_at,
      updatedAt: conversation.updated_at,
    };
  }

  private mapMessage(message: HttpMessage): ChatMessage {
    return {
      id: String(message.id),
      conversationId: String(message.conversation_id),
      senderId: String(message.sender_id),
      content: message.content,
      status: toChatStatus(message.status),
      sentAt: message.sent_at,
      isEdited: message.is_edited,
      editedAt: message.edited_at ?? undefined,
      syncState: 'synced',
    };
  }

  private async mapConversationDetailsToThread(
    details: HttpConversationDetails,
    offset: number,
    limit: number,
  ): Promise<ChatThread> {
    const rawMessages = sortMessages(details.messages.map((message) => this.mapMessage(message)));
    const currentUserId = this.getCurrentUser()?.id ?? '';

    return {
      conversation: this.mapConversation(details.conversation),
      participant: await this.resolveParticipant(details.conversation),
      location: '',
      unreadCount: rawMessages.filter((message) => isUnreadIncomingMessage(message, currentUserId))
        .length,
      messages: rawMessages,
      hasMoreMessages: details.messages.length === limit,
      loadedMessageCount: offset + details.messages.length,
    };
  }

  private mergeRemotePageWithCachedThread(
    remoteThread: ChatThread,
    offset: number,
    cachedThread?: ChatThread,
  ): ChatThread {
    if (!cachedThread) {
      return cloneThread(remoteThread);
    }

    const cachedLoadedCount = getLoadedMessageCount(cachedThread);
    const remoteLoadedCount = getLoadedMessageCount(remoteThread);
    const oldestRemoteMessageTime = remoteThread.messages[0]
      ? new Date(remoteThread.messages[0].sentAt).getTime()
      : null;

    const cachedMessagesToPreserve =
      offset === 0
        ? cachedThread.messages.filter(
            (message) =>
              message.syncState !== 'pending_send' &&
              oldestRemoteMessageTime != null &&
              new Date(message.sentAt).getTime() < oldestRemoteMessageTime,
          )
        : cachedThread.messages.filter((message) => message.syncState !== 'pending_send');

    const messages = mergeMessagesById(cachedMessagesToPreserve, remoteThread.messages);
    const currentUserId = this.getCurrentUser()?.id ?? '';
    const loadedMessageCount = countLoadedRemoteMessages(messages);

    return {
      ...remoteThread,
      location: remoteThread.location || cachedThread.location,
      unreadCount: messages.filter((message) => isUnreadIncomingMessage(message, currentUserId))
        .length,
      messages,
      hasMoreMessages:
        cachedLoadedCount > remoteLoadedCount
          ? cachedThread.hasMoreMessages
          : remoteThread.hasMoreMessages,
      loadedMessageCount,
    };
  }

  private applyPendingOperationsToThread(
    baseThread: ChatThread,
    excludedOperationIds: string[] = [],
  ): ChatThread {
    const excludedIds = new Set(excludedOperationIds);
    const relevantOperations = this.pendingOperations.filter(
      (operation) =>
        operation.conversationId === baseThread.conversation.id && !excludedIds.has(operation.id),
    );

    const nextThread = cloneThread(baseThread);

    for (const operation of relevantOperations) {
      if (operation.kind === 'send') {
        if (!nextThread.messages.some((message) => message.id === operation.clientMessageId)) {
          nextThread.messages.push({
            id: operation.clientMessageId,
            conversationId: operation.conversationId,
            senderId: operation.senderId,
            content: operation.content,
            status: 'sent',
            sentAt: operation.createdAt,
            isEdited: false,
            syncState: 'pending_send',
          });
        }
        continue;
      }

      if (operation.kind === 'edit') {
        const message = nextThread.messages.find(
          (candidate) => candidate.id === operation.messageId,
        );
        if (message) {
          message.content = operation.content;
          message.isEdited = true;
          message.editedAt = operation.createdAt;
          if (message.syncState !== 'pending_send') {
            message.syncState = 'pending_edit';
          }
        }
        continue;
      }

      if (operation.kind === 'delete') {
        nextThread.messages = nextThread.messages.filter(
          (candidate) => candidate.id !== operation.messageId,
        );
        continue;
      }

      if (operation.kind === 'mark_read') {
        const readIds = new Set(operation.messageIds);
        nextThread.messages = nextThread.messages.map((message) =>
          readIds.has(message.id)
            ? {
                ...message,
                status: 'read',
              }
            : message,
        );
      }
    }

    nextThread.messages = sortMessages(nextThread.messages);
    nextThread.conversation.updatedAt = getLatestActivityTimestamp(nextThread, relevantOperations);
    nextThread.unreadCount = nextThread.messages.filter((message) =>
      isUnreadIncomingMessage(message, this.getCurrentUser()?.id ?? ''),
    ).length;

    return nextThread;
  }

  private async resolveSenderName(conversationId: string, senderId: string) {
    const cachedThread = this.threadCache.get(conversationId);
    if (cachedThread?.participant.id === senderId) {
      return cachedThread.participant.name;
    }

    const cachedUser = this.userCache.get(senderId);
    if (cachedUser) {
      return buildParticipantName(cachedUser, senderId);
    }

    const remoteUser = await this.fetchRemoteUser(senderId);
    if (remoteUser) {
      return buildParticipantName(remoteUser, senderId);
    }

    return buildFallbackName(senderId);
  }

  private findConversationIdByMessageId(messageId: string) {
    for (const thread of this.threadCache.values()) {
      if (thread.messages.some((message) => message.id === messageId)) {
        return thread.conversation.id;
      }
    }

    return null;
  }

  private getMessagePageOffset(conversationId: string, messageId: string) {
    const cachedThread = this.threadCache.get(conversationId);
    if (!cachedThread) {
      return 0;
    }

    const newestFirstMessages = sortMessages(
      cachedThread.messages.filter((message) => !isPendingLocalMessage(message)),
    ).reverse();
    const messageIndex = newestFirstMessages.findIndex((message) => message.id === messageId);

    if (messageIndex < 0) {
      return 0;
    }

    return Math.floor(messageIndex / CHAT_PAGE_SIZE) * CHAT_PAGE_SIZE;
  }

  private async pollRemoteThread(
    conversationId: string,
    predicate: (thread: ChatThread) => boolean,
    fallbackMessage: string,
    offset = 0,
  ) {
    let lastThread: ChatThread | null = null;

    for (let attempt = 0; attempt < SOCKET_POLL_ATTEMPTS; attempt += 1) {
      lastThread = await this.fetchRemoteThread(conversationId, offset);
      if (predicate(lastThread)) {
        return lastThread;
      }

      /* istanbul ignore next -- unit tests avoid waiting through every socket poll retry delay. */
      if (attempt < SOCKET_POLL_ATTEMPTS - 1) {
        await sleep(SOCKET_POLL_INTERVAL_MS);
      }
    }

    /* istanbul ignore else -- a positive poll attempt count sets lastThread after a successful fetch. */
    if (lastThread) {
      return lastThread;
    }

    /* istanbul ignore next -- SOCKET_POLL_ATTEMPTS is positive, so a successful fetch always sets lastThread. */
    throw new Error(fallbackMessage);
  }

  private async cacheResolvedRemoteThread(
    remoteThread: ChatThread,
    excludedOperationIds: string[] = [],
    offset = 0,
  ) {
    const mergedThread = this.mergeRemotePageWithCachedThread(
      remoteThread,
      offset,
      this.threadCache.get(remoteThread.conversation.id),
    );
    const nextThread = this.applyPendingOperationsToThread(mergedThread, excludedOperationIds);
    this.threadCache.set(nextThread.conversation.id, cloneThread(nextThread));
    await this.persistState();
    return cloneThread(nextThread);
  }

  private async performSendMessageOnline(
    conversationId: string,
    senderId: string,
    content: string,
  ): Promise<ChatThread> {
    const startedAt = Date.now();

    await this.sendSocketEvent({
      type: 'send_message',
      conversation_id: conversationId,
      content,
    });

    const remoteThread = await this.pollRemoteThread(
      conversationId,
      (thread) => {
        const latestMessage = thread.messages[thread.messages.length - 1];
        if (!latestMessage) {
          return false;
        }

        return (
          latestMessage.senderId === senderId &&
          latestMessage.content === content &&
          new Date(latestMessage.sentAt).getTime() >= startedAt
        );
      },
      'Send message failed',
    );

    const nextThread = await this.cacheResolvedRemoteThread(remoteThread);
    this.emit({ type: 'threads_changed', conversationId });
    return nextThread;
  }

  private async performEditMessageOnline(
    conversationId: string,
    messageId: string,
    content: string,
  ) {
    const offset = this.getMessagePageOffset(conversationId, messageId);

    await this.sendSocketEvent({
      type: 'edit_message',
      message_id: messageId,
      content,
    });

    const remoteThread = await this.pollRemoteThread(
      conversationId,
      (thread) =>
        thread.messages.some(
          (message) => message.id === messageId && message.content === content && message.isEdited,
        ),
      'Edit message failed',
      offset,
    );

    const nextThread = await this.cacheResolvedRemoteThread(remoteThread, [], offset);
    this.emit({ type: 'threads_changed', conversationId });
    return nextThread;
  }

  private async performDeleteMessageOnline(conversationId: string, messageId: string) {
    const offset = this.getMessagePageOffset(conversationId, messageId);

    await this.sendSocketEvent({
      type: 'delete_message',
      message_id: messageId,
    });

    const remoteThread = await this.pollRemoteThread(
      conversationId,
      (thread) => !thread.messages.some((message) => message.id === messageId),
      'Remove message failed',
      offset,
    );

    const nextThread = await this.cacheResolvedRemoteThread(remoteThread, [], offset);
    this.emit({ type: 'threads_changed', conversationId });
    return nextThread;
  }

  private async performMarkConversationReadOnline(conversationId: string, messageIds: string[]) {
    if (messageIds.length === 0) {
      return;
    }

    await this.applyReadStateToCachedThread(conversationId, messageIds, false);

    for (const messageId of messageIds) {
      await this.sendSocketEvent({
        type: 'mark_read',
        conversation_id: conversationId,
        message_id: messageId,
      });
    }
  }

  private appendPendingOperation(operation: PendingChatOperation) {
    this.pendingOperations = [...this.pendingOperations, operation].sort((left, right) =>
      left.createdAt.localeCompare(right.createdAt),
    );
  }

  private replacePendingOperation(operationId: string, nextOperation: PendingChatOperation) {
    this.pendingOperations = this.pendingOperations.map((operation) =>
      operation.id === operationId ? nextOperation : operation,
    );
  }

  private removePendingOperations(predicate: (operation: PendingChatOperation) => boolean) {
    this.pendingOperations = this.pendingOperations.filter((operation) => !predicate(operation));
  }

  private findPendingSendOperation(clientMessageId: string) {
    return this.pendingOperations.find(
      (operation): operation is Extract<PendingChatOperation, { kind: 'send' }> =>
        operation.kind === 'send' && operation.clientMessageId === clientMessageId,
    );
  }

  private findPendingEditOperation(messageId: string) {
    return this.pendingOperations.find(
      (operation): operation is Extract<PendingChatOperation, { kind: 'edit' }> =>
        operation.kind === 'edit' && operation.messageId === messageId,
    );
  }

  private findPendingReadOperation(conversationId: string) {
    return this.pendingOperations.find(
      (operation): operation is Extract<PendingChatOperation, { kind: 'mark_read' }> =>
        operation.kind === 'mark_read' && operation.conversationId === conversationId,
    );
  }

  private async applyReadStateToCachedThread(
    conversationId: string,
    messageIds: string[],
    shouldEmit = true,
  ) {
    if (messageIds.length === 0) {
      return;
    }

    const nextThread = getCachedThreadOrThrow(this.threadCache, conversationId);
    const readSet = new Set(messageIds);

    nextThread.messages = nextThread.messages.map((message) =>
      readSet.has(message.id)
        ? {
            ...message,
            status: 'read',
          }
        : message,
    );
    const currentUserId = this.getCurrentUserId();
    nextThread.unreadCount = currentUserId
      ? nextThread.messages.filter(
          (message) => message.senderId !== currentUserId && message.status !== 'read',
        ).length
      : 0;

    this.threadCache.set(conversationId, cloneThread(nextThread));
    await this.persistState();

    if (shouldEmit) {
      this.emit({ type: 'threads_changed', conversationId });
    }
  }

  private async queueSendMessage(conversationId: string, senderId: string, content: string) {
    const nextThread = getCachedThreadOrThrow(this.threadCache, conversationId);
    const now = new Date().toISOString();
    const clientMessageId = createChatLocalId(CHAT_LOCAL_MESSAGE_ID_PREFIX);

    nextThread.messages.push({
      id: clientMessageId,
      conversationId,
      senderId,
      content,
      status: 'sent',
      sentAt: now,
      isEdited: false,
      syncState: 'pending_send',
    });
    nextThread.messages = sortMessages(nextThread.messages);
    nextThread.conversation.updatedAt = now;

    this.appendPendingOperation({
      id: createChatLocalId(CHAT_OPERATION_ID_PREFIX),
      kind: 'send',
      clientMessageId,
      content,
      conversationId,
      createdAt: now,
      senderId,
    });

    this.threadCache.set(conversationId, cloneThread(nextThread));
    await this.persistState();
    this.emit({ type: 'threads_changed', conversationId });
    this.runBackgroundChatTask(
      this.flushPendingOperations(),
      'Queued chat operations flush failed.',
    );
    return cloneThread(nextThread);
  }

  private async updateQueuedPendingSendMessage(
    conversationId: string,
    messageId: string,
    content: string,
  ) {
    const nextThread = getCachedThreadOrThrow(this.threadCache, conversationId);
    const now = new Date().toISOString();
    const pendingSend = this.findPendingSendOperation(messageId);

    if (!pendingSend) {
      throw new Error('Queued message could not be found.');
    }

    const message = nextThread.messages.find((candidate) => candidate.id === messageId);
    if (!message) {
      throw new Error('Message not found.');
    }

    message.content = content;
    message.isEdited = true;
    message.editedAt = now;
    message.syncState = 'pending_send';
    nextThread.conversation.updatedAt = now;

    this.replacePendingOperation(pendingSend.id, {
      ...pendingSend,
      content,
      createdAt: pendingSend.createdAt,
    });

    this.threadCache.set(conversationId, cloneThread(nextThread));
    await this.persistState();
    this.emit({ type: 'threads_changed', conversationId });
    return cloneThread(nextThread);
  }

  private async removeQueuedPendingSendMessage(conversationId: string, messageId: string) {
    const nextThread = getCachedThreadOrThrow(this.threadCache, conversationId);
    const now = new Date().toISOString();

    nextThread.messages = nextThread.messages.filter((candidate) => candidate.id !== messageId);
    nextThread.conversation.updatedAt = now;

    this.removePendingOperations(
      (operation) => operation.kind === 'send' && operation.clientMessageId === messageId,
    );

    this.threadCache.set(conversationId, cloneThread(nextThread));
    await this.persistState();
    this.emit({ type: 'threads_changed', conversationId });
    return cloneThread(nextThread);
  }

  private async queueEditMessage(
    conversationId: string,
    messageId: string,
    senderId: string,
    content: string,
  ) {
    const nextThread = getCachedThreadOrThrow(this.threadCache, conversationId);
    const message = nextThread.messages.find((candidate) => candidate.id === messageId);
    if (!message) {
      throw new Error('Message not found.');
    }

    const now = new Date().toISOString();
    message.content = content;
    message.isEdited = true;
    message.editedAt = now;
    message.syncState = message.syncState === 'pending_send' ? 'pending_send' : 'pending_edit';
    nextThread.conversation.updatedAt = now;

    const pendingEdit = this.findPendingEditOperation(messageId);
    if (pendingEdit) {
      this.replacePendingOperation(pendingEdit.id, {
        ...pendingEdit,
        content,
        createdAt: now,
      });
    } else {
      this.appendPendingOperation({
        id: createChatLocalId(CHAT_OPERATION_ID_PREFIX),
        kind: 'edit',
        content,
        conversationId,
        createdAt: now,
        messageId,
        senderId,
      });
    }

    this.threadCache.set(conversationId, cloneThread(nextThread));
    await this.persistState();
    this.emit({ type: 'threads_changed', conversationId });
    this.runBackgroundChatTask(
      this.flushPendingOperations(),
      'Queued chat operations flush failed.',
    );
    return cloneThread(nextThread);
  }

  private async queueDeleteMessage(conversationId: string, messageId: string, senderId: string) {
    const nextThread = getCachedThreadOrThrow(this.threadCache, conversationId);
    const now = new Date().toISOString();

    nextThread.messages = nextThread.messages.filter((candidate) => candidate.id !== messageId);
    nextThread.conversation.updatedAt = now;
    nextThread.unreadCount = nextThread.messages.filter((message) =>
      isUnreadIncomingMessage(message, this.getCurrentUser()?.id ?? ''),
    ).length;

    this.removePendingOperations(
      (operation) =>
        (operation.kind === 'edit' || operation.kind === 'delete') &&
        operation.messageId === messageId,
    );

    this.appendPendingOperation({
      id: createChatLocalId(CHAT_OPERATION_ID_PREFIX),
      kind: 'delete',
      conversationId,
      createdAt: now,
      messageId,
      senderId,
    });

    this.threadCache.set(conversationId, cloneThread(nextThread));
    await this.persistState();
    this.emit({ type: 'threads_changed', conversationId });
    this.runBackgroundChatTask(
      this.flushPendingOperations(),
      'Queued chat operations flush failed.',
    );
    return cloneThread(nextThread);
  }

  private async queueMarkConversationRead(
    conversationId: string,
    messageIds: string[],
    shouldEmit = true,
  ) {
    if (messageIds.length === 0) {
      return;
    }

    const nextThread = getCachedThreadOrThrow(this.threadCache, conversationId);
    const now = new Date().toISOString();
    const readSet = new Set(messageIds);

    nextThread.messages = nextThread.messages.map((message) =>
      readSet.has(message.id)
        ? {
            ...message,
            status: 'read',
          }
        : message,
    );
    nextThread.unreadCount = 0;
    nextThread.conversation.updatedAt = now;

    const pendingRead = this.findPendingReadOperation(conversationId);
    if (pendingRead) {
      const mergedMessageIds = Array.from(new Set([...pendingRead.messageIds, ...messageIds]));
      this.replacePendingOperation(pendingRead.id, {
        ...pendingRead,
        createdAt: now,
        messageIds: mergedMessageIds,
      });
    } else {
      this.appendPendingOperation({
        id: createChatLocalId(CHAT_OPERATION_ID_PREFIX),
        kind: 'mark_read',
        conversationId,
        createdAt: now,
        messageIds,
      });
    }

    this.threadCache.set(conversationId, cloneThread(nextThread));
    await this.persistState();
    if (shouldEmit) {
      this.emit({ type: 'threads_changed', conversationId });
    }
    this.runBackgroundChatTask(
      this.flushPendingOperations(),
      'Queued chat operations flush failed.',
    );
  }

  private async sendSocketEvent(payload: Record<string, unknown>) {
    await this.ensureSocketConnected(false);

    if (!this.websocket || this.websocket.readyState !== WebSocket.OPEN) {
      throw new Error('Chat realtime connection is unavailable.');
    }

    this.websocket.send(JSON.stringify(payload));
  }

  private async ensureSocketConnected(silent: boolean) {
    if (this.websocket?.readyState === WebSocket.OPEN) {
      return;
    }

    if (this.websocketConnectPromise) {
      return this.websocketConnectPromise;
    }

    const accessToken = this.getAccessToken();
    if (!accessToken) {
      if (silent) {
        return;
      }
      throw new Error('Chat realtime connection is unavailable: missing access token.');
    }

    this.connectionState = 'connecting';
    this.emit({ type: 'connection_changed', state: 'connecting' });

    this.websocketConnectPromise = new Promise<void>((resolve, reject) => {
      const websocket = new WebSocket(this.buildSocketUrl(accessToken));
      let settled = false;

      websocket.onopen = () => {
        this.websocket = websocket;
        this.connectionState = 'connected';
        this.reconnectBackoff.markOpen();
        this.startPingLoop();
        this.emit({ type: 'connection_changed', state: 'connected' });
        this.runBackgroundChatTask(
          this.flushPendingOperations(),
          'Queued chat operations flush failed.',
        );
        settled = true;
        resolve();
      };

      websocket.onmessage = (event) => {
        this.runBackgroundChatTask(
          this.handleSocketMessage(event.data),
          'Chat socket message handling failed.',
        );
      };

      websocket.onerror = () => {
        if (!settled) {
          settled = true;
          reject(new Error('Chat realtime connection failed.'));
        }
      };

      websocket.onclose = () => {
        if (this.websocket === websocket) {
          this.websocket = null;
        }

        this.stopPingLoop();
        this.connectionState = 'disconnected';
        this.emit({ type: 'connection_changed', state: 'disconnected' });

        if (!settled) {
          settled = true;
          reject(new Error('Chat realtime connection closed.'));
        }

        this.scheduleReconnect();
      };
    }).finally(() => {
      this.websocketConnectPromise = null;
    });

    return this.websocketConnectPromise;
  }

  private scheduleReconnect() {
    if (this.listeners.size === 0 || this.reconnectTimer) {
      return;
    }

    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      this.runBackgroundChatTask(this.ensureSocketConnected(true), 'Chat socket reconnect failed.');
    }, this.reconnectBackoff.nextDelay());
  }

  private runBackgroundChatTask(promise: Promise<unknown>, warning: string) {
    void promise.catch((error) => {
      if (!isRecoverableChatError(error)) {
        logger.warn(warning, error);
      }
    });
  }

  private scheduleSocketTeardown() {
    if (this.teardownTimer) {
      return;
    }

    this.teardownTimer = setTimeout(() => {
      this.teardownTimer = null;

      if (this.listeners.size === 0) {
        this.teardownSocket();
      }
    }, SOCKET_IDLE_TEARDOWN_DELAY_MS);
  }

  private teardownSocket() {
    this.reconnectBackoff.reset();

    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }

    if (this.teardownTimer) {
      clearTimeout(this.teardownTimer);
      this.teardownTimer = null;
    }

    this.stopPingLoop();

    if (this.websocket) {
      this.websocket.onclose = null;
      this.websocket.onerror = null;
      this.websocket.onmessage = null;
      this.websocket.onopen = null;
      this.websocket.close();
      this.websocket = null;
    }

    this.connectionState = 'disconnected';
  }

  private startPingLoop() {
    this.stopPingLoop();

    this.pingTimer = setInterval(() => {
      if (this.websocket?.readyState === WebSocket.OPEN) {
        this.websocket.send(JSON.stringify({ type: 'ping' }));
      }
    }, SOCKET_PING_INTERVAL_MS);
  }

  private stopPingLoop() {
    if (this.pingTimer) {
      clearInterval(this.pingTimer);
      this.pingTimer = null;
    }
  }

  private async flushPendingOperations() {
    await this.ensurePersistenceReady();

    if (this.pendingOperations.length === 0) {
      return;
    }

    if (this.flushPromise) {
      return this.flushPromise;
    }

    this.flushPromise = (async () => {
      if (!this.websocket || this.websocket.readyState !== WebSocket.OPEN) {
        try {
          await this.ensureSocketConnected(true);
        } catch {
          return;
        }
      }

      while (this.pendingOperations.length > 0) {
        const nextOperation = this.pendingOperations[0];

        try {
          await this.flushSinglePendingOperation(nextOperation);
          if (nextOperation.kind !== 'mark_read') {
            this.emit({ type: 'threads_changed', conversationId: nextOperation.conversationId });
          }
        } catch (error) {
          if (isRecoverableChatError(error)) {
            this.scheduleReconnect();
            return;
          }

          logger.warn('Queued chat operation failed and will be retried later.', error);
          return;
        }
      }
    })().finally(() => {
      this.flushPromise = null;
    });

    return this.flushPromise;
  }

  private async flushSinglePendingOperation(operation: PendingChatOperation) {
    if (operation.kind === 'send') {
      const operationCreatedAt = new Date(operation.createdAt).getTime();
      const earliestAcceptedSentAt = Number.isFinite(operationCreatedAt)
        ? operationCreatedAt - 1000
        : 0;

      await this.sendSocketEvent({
        type: 'send_message',
        conversation_id: operation.conversationId,
        client_message_id: operation.clientMessageId,
        content: operation.content,
      });

      const remoteThread = await this.pollRemoteThread(
        operation.conversationId,
        (thread) =>
          thread.messages.some(
            (message) =>
              message.senderId === operation.senderId &&
              message.content === operation.content &&
              new Date(message.sentAt).getTime() >= earliestAcceptedSentAt,
          ),
        'Queued send failed',
      );

      this.pendingOperations = this.pendingOperations.slice(1);
      await this.cacheResolvedRemoteThread(remoteThread);
      return;
    }

    if (operation.kind === 'edit') {
      const offset = this.getMessagePageOffset(operation.conversationId, operation.messageId);

      await this.sendSocketEvent({
        type: 'edit_message',
        message_id: operation.messageId,
        content: operation.content,
      });

      const remoteThread = await this.pollRemoteThread(
        operation.conversationId,
        (thread) =>
          thread.messages.some(
            (message) =>
              message.id === operation.messageId &&
              message.content === operation.content &&
              message.isEdited,
          ),
        'Queued edit failed',
        offset,
      );

      this.pendingOperations = this.pendingOperations.slice(1);
      await this.cacheResolvedRemoteThread(remoteThread, [], offset);
      return;
    }

    if (operation.kind === 'delete') {
      const offset = this.getMessagePageOffset(operation.conversationId, operation.messageId);

      await this.sendSocketEvent({
        type: 'delete_message',
        message_id: operation.messageId,
      });

      const remoteThread = await this.pollRemoteThread(
        operation.conversationId,
        (thread) => !thread.messages.some((message) => message.id === operation.messageId),
        'Queued delete failed',
        offset,
      );

      this.pendingOperations = this.pendingOperations.slice(1);
      await this.cacheResolvedRemoteThread(remoteThread, [], offset);
      return;
    }

    for (const messageId of operation.messageIds) {
      await this.sendSocketEvent({
        type: 'mark_read',
        conversation_id: operation.conversationId,
        message_id: messageId,
      });
    }

    this.pendingOperations = this.pendingOperations.slice(1);
    await this.applyReadStateToCachedThread(operation.conversationId, operation.messageIds, false);
  }

  private async handleSocketMessage(rawData: string | ArrayBuffer) {
    let event: SocketEvent | null = null;
    try {
      const text = typeof rawData === 'string' ? rawData : String(rawData);
      event = JSON.parse(text) as SocketEvent;
    } catch {
      return;
    }

    const eventType = event.type?.toLowerCase().trim();
    if (!eventType || eventType === 'pong') {
      return;
    }

    const payload = asRecord(event.data) ?? (event as Record<string, unknown>);

    if (isPresenceEventType(eventType) && payload) {
      const userId = extractPresenceUserId(payload);
      const isOnline = extractPresenceState(payload);

      if (userId && isOnline != null) {
        this.presenceByUserId.set(userId, isOnline);
        this.emit({ type: 'presence_changed', isOnline, userId });
      }
      return;
    }

    if (eventType === 'new_message' && payload) {
      const currentUserId = this.getCurrentUser()?.id;
      const conversationId = extractStringField(payload, ['conversation_id']);
      const senderId = extractStringField(payload, ['sender_id']);
      const messageId = extractStringField(payload, ['message_id', 'id']);
      const content = extractStringField(payload, ['content']) ?? '';
      const sentAt = extractStringField(payload, ['sent_at']);

      if (conversationId && messageId && senderId && currentUserId && senderId !== currentUserId) {
        // Receiving a message proves the sender is online right now.
        if (!this.presenceByUserId.get(senderId)) {
          this.presenceByUserId.set(senderId, true);
          this.emit({ type: 'presence_changed', isOnline: true, userId: senderId });
        }

        const senderName = await this.resolveSenderName(conversationId, senderId);
        this.emit({
          type: 'message_received',
          content,
          conversationId,
          messageId,
          senderId,
          senderName,
          sentAt: sentAt ?? undefined,
        });
      }
    }

    const messageId = extractStringField(payload, ['message_id', 'id']);
    const conversationId =
      extractStringField(payload, ['conversation_id']) ??
      (messageId ? this.findConversationIdByMessageId(messageId) : null) ??
      undefined;

    if ((eventType === 'marked_read' || eventType === 'mark_read') && messageId && conversationId) {
      if (this.threadCache.has(conversationId)) {
        await this.applyReadStateToCachedThread(conversationId, [messageId]);
      } else {
        this.emit({ type: 'threads_changed', conversationId });
      }
      return;
    }

    if (shouldRefreshThreadsForSocketEvent(eventType)) {
      this.emit({ type: 'threads_changed', conversationId });
    }
  }

  private async fetchUserAvatarUrl(userId: string): Promise<string | null> {
    try {
      const url = await this.requestAttached<
        string | { download_url?: string; downloadUrl?: string; url?: string }
      >(
        `/api/users/${userId}/avatar/url`,
        {
          method: 'GET',
        },
        'Avatar URL fetch failed',
      );

      if (typeof url === 'string') {
        return url;
      }

      if (url && typeof url === 'object') {
        return url.download_url ?? url.downloadUrl ?? url.url ?? null;
      }

      return null;
    } catch {
      return null;
    }
  }
}
