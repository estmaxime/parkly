import { config } from '@/config/env';

import { HttpChatRepository } from './http-chat-repository';
import { MockChatRepository } from './mock-chat-repository';
import type { ChatRepository } from './types';

export type {
  ChatConversation,
  ChatMessage,
  ChatMessageStatus,
  ChatMessageSyncState,
  ChatParticipant,
  ChatRepository,
  ChatRepositoryEvent,
  ChatRepositoryListener,
  ChatThread,
} from './types';

type ManagedChatRepository = ChatRepository & {
  dispose?: () => void;
};

let repository: ManagedChatRepository | null = null;

export function getChatRepository(): ChatRepository {
  if (!repository) {
    if (config.EXPO_PUBLIC_CHAT_MODE === 'http') {
      // Lazy require breaks the store → services → store circular module reference.
      // By the time any chat screen calls getChatRepository(), the store is already initialised.
      // eslint-disable-next-line @typescript-eslint/no-require-imports
      const { store } = require('@/store/store') as typeof import('@/store/store');
      repository = new HttpChatRepository(store.getState);
    } else {
      repository = new MockChatRepository();
    }
  }

  return repository;
}

export function resetChatRepository() {
  repository?.dispose?.();
  repository = null;
}
