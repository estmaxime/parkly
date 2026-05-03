import AsyncStorage from '@react-native-async-storage/async-storage';

import { CHAT_STORAGE_PREFIX } from './constants';
import type { ChatThread } from './types';

export type PendingChatOperation =
  | {
      id: string;
      kind: 'send';
      clientMessageId: string;
      content: string;
      conversationId: string;
      createdAt: string;
      senderId: string;
    }
  | {
      id: string;
      kind: 'edit';
      content: string;
      conversationId: string;
      createdAt: string;
      messageId: string;
      senderId: string;
    }
  | {
      id: string;
      kind: 'delete';
      conversationId: string;
      createdAt: string;
      messageId: string;
      senderId: string;
    }
  | {
      id: string;
      kind: 'mark_read';
      conversationId: string;
      createdAt: string;
      messageIds: string[];
    };

export interface PersistedChatState {
  pendingOperations: PendingChatOperation[];
  threads: ChatThread[];
}

function buildStorageKey(userId: string) {
  return `${CHAT_STORAGE_PREFIX}.${userId}`;
}

function isPendingChatOperation(value: unknown): value is PendingChatOperation {
  if (!value || typeof value !== 'object') {
    return false;
  }

  const operation = value as Partial<PendingChatOperation>;
  if (
    typeof operation.id !== 'string' ||
    typeof operation.kind !== 'string' ||
    typeof operation.conversationId !== 'string' ||
    typeof operation.createdAt !== 'string'
  ) {
    return false;
  }

  if (operation.kind === 'send') {
    return (
      typeof operation.clientMessageId === 'string' &&
      typeof operation.content === 'string' &&
      typeof operation.senderId === 'string'
    );
  }

  if (operation.kind === 'edit') {
    return (
      typeof operation.messageId === 'string' &&
      typeof operation.content === 'string' &&
      typeof operation.senderId === 'string'
    );
  }

  if (operation.kind === 'delete') {
    return typeof operation.messageId === 'string' && typeof operation.senderId === 'string';
  }

  if (operation.kind === 'mark_read') {
    return (
      Array.isArray(operation.messageIds) &&
      operation.messageIds.every((id) => typeof id === 'string')
    );
  }

  return false;
}

export async function loadPersistedChatState(userId: string): Promise<PersistedChatState> {
  try {
    const raw = await AsyncStorage.getItem(buildStorageKey(userId));
    if (!raw) {
      return {
        pendingOperations: [],
        threads: [],
      };
    }

    const parsed = JSON.parse(raw) as Partial<PersistedChatState>;
    const pendingOperations = Array.isArray(parsed.pendingOperations)
      ? parsed.pendingOperations.filter(isPendingChatOperation)
      : [];
    const threads = Array.isArray(parsed.threads)
      ? (parsed.threads as ChatThread[]).map((thread) => {
          const messages = thread.messages.map((message) => ({
            ...message,
            id: String(message.id),
            conversationId: String(message.conversationId),
            senderId: String(message.senderId),
          }));

          return {
            ...thread,
            conversation: {
              ...thread.conversation,
              id: String(thread.conversation.id),
              user1Id: String(thread.conversation.user1Id),
              user2Id: String(thread.conversation.user2Id),
            },
            messages,
            hasMoreMessages: Boolean(thread.hasMoreMessages),
            loadedMessageCount: Number.isFinite(thread.loadedMessageCount)
              ? Math.max(0, thread.loadedMessageCount)
              : messages.length,
          };
        })
      : [];

    return {
      pendingOperations,
      threads,
    };
  } catch {
    return {
      pendingOperations: [],
      threads: [],
    };
  }
}

export async function savePersistedChatState(
  userId: string,
  state: PersistedChatState,
): Promise<void> {
  await AsyncStorage.setItem(buildStorageKey(userId), JSON.stringify(state));
}
