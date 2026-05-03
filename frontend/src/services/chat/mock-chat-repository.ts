import { MOCK_USER } from '@/services/auth/constants';

import { CHAT_MOCK_MESSAGE_ID_PREFIX, MOCK_CHAT_DELAY_MS } from './constants';
import type {
  ChatMessage,
  ChatRepository,
  ChatRepositoryEvent,
  ChatRepositoryListener,
  ChatThread,
} from './types';
import {
  cloneThread,
  cloneThreads,
  createChatLocalId,
  getMessageOrThrow,
  getThreadFromListOrThrow,
  sleep,
  sortThreads,
} from './utils';

const CURRENT_YEAR = new Date().getFullYear();

function buildDate(month: number, day: number, hour: number, minute: number) {
  return new Date(CURRENT_YEAR, month, day, hour, minute).toISOString();
}

function createMessageId() {
  return createChatLocalId(CHAT_MOCK_MESSAGE_ID_PREFIX);
}

let mockThreads: ChatThread[] = [
  {
    conversation: {
      id: '8a2f7f22-ff7b-47ea-8bf0-741f0e4db111',
      user1Id: MOCK_USER.id,
      user2Id: 'c0d6ef97-6ef3-4067-bc69-c0c9eeec6101',
      createdAt: buildDate(3, 18, 9, 0),
      updatedAt: buildDate(3, 19, 10, 43),
    },
    participant: {
      id: 'c0d6ef97-6ef3-4067-bc69-c0c9eeec6101',
      name: 'Sarah Jenkins',
      shortName: 'Sarah M.',
      initials: 'SJ',
      avatarColor: '#e7b8a0',
      avatarUrl: null,
      photoId: null,
      isOnline: true,
    },
    location: 'Downtown Secure Garage #42',
    unreadCount: 2,
    hasMoreMessages: false,
    loadedMessageCount: 2,
    messages: [
      {
        id: '67fc2b48-4280-4cf4-91af-9488f76db001',
        conversationId: '8a2f7f22-ff7b-47ea-8bf0-741f0e4db111',
        senderId: MOCK_USER.id,
        content: 'Hi, where exactly should I park?',
        status: 'read',
        sentAt: buildDate(3, 19, 10, 42),
        isEdited: false,
      },
      {
        id: '8622f49d-41bc-4c86-a6b6-2c93b68a4002',
        conversationId: '8a2f7f22-ff7b-47ea-8bf0-741f0e4db111',
        senderId: 'c0d6ef97-6ef3-4067-bc69-c0c9eeec6101',
        content: 'Right by the blue garage door. I left the gate open for you!',
        status: 'read',
        sentAt: buildDate(3, 19, 10, 43),
        isEdited: false,
      },
    ],
  },
  {
    conversation: {
      id: '0d4ea028-0175-47f4-bdd3-b17f269f7222',
      user1Id: MOCK_USER.id,
      user2Id: 'd10a8143-4bde-4970-bbb0-40638ae6b501',
      createdAt: buildDate(3, 15, 11, 0),
      updatedAt: buildDate(3, 18, 14, 0),
    },
    participant: {
      id: 'd10a8143-4bde-4970-bbb0-40638ae6b501',
      name: 'Michael Chen',
      shortName: 'Michael C.',
      initials: 'MC',
      avatarColor: '#e9c888',
      avatarUrl: null,
      photoId: null,
      isOnline: false,
    },
    location: 'Driveway on Maple St.',
    unreadCount: 0,
    hasMoreMessages: false,
    loadedMessageCount: 1,
    messages: [
      {
        id: 'b76a0d0f-2e60-4239-a9d0-cd5fcb6c3301',
        conversationId: '0d4ea028-0175-47f4-bdd3-b17f269f7222',
        senderId: 'd10a8143-4bde-4970-bbb0-40638ae6b501',
        content: "Thanks, I'll arrive around 2 PM.",
        status: 'delivered',
        sentAt: buildDate(3, 18, 14, 0),
        isEdited: false,
      },
    ],
  },
  {
    conversation: {
      id: 'db17f689-df87-4a32-aa92-b91e4b3f2333',
      user1Id: MOCK_USER.id,
      user2Id: '78f476c4-f7bf-46bf-9ea0-ef8093764501',
      createdAt: buildDate(3, 14, 9, 30),
      updatedAt: buildDate(3, 14, 9, 45),
    },
    participant: {
      id: '78f476c4-f7bf-46bf-9ea0-ef8093764501',
      name: 'Emma Wilson',
      shortName: 'Emma W.',
      initials: 'EW',
      avatarColor: '#f0c9a2',
      avatarUrl: null,
      photoId: null,
      isOnline: true,
    },
    location: 'Plaza Lot Spot B4',
    unreadCount: 0,
    hasMoreMessages: false,
    loadedMessageCount: 1,
    messages: [
      {
        id: 'ce4fae16-528a-4fe0-b6f8-7253f8d64101',
        conversationId: 'db17f689-df87-4a32-aa92-b91e4b3f2333',
        senderId: '78f476c4-f7bf-46bf-9ea0-ef8093764501',
        content: 'Can I extend for another hour?',
        status: 'sent',
        sentAt: buildDate(3, 14, 9, 45),
        isEdited: false,
      },
    ],
  },
  {
    conversation: {
      id: '7ae68e16-cf0b-448a-934f-7496d24be444',
      user1Id: MOCK_USER.id,
      user2Id: '93775b34-95f7-49c7-9205-95785c66ec01',
      createdAt: buildDate(3, 13, 17, 0),
      updatedAt: buildDate(3, 13, 17, 18),
    },
    participant: {
      id: '93775b34-95f7-49c7-9205-95785c66ec01',
      name: 'David Kim',
      shortName: 'David K.',
      initials: 'DK',
      avatarColor: '#d9e1ec',
      avatarUrl: null,
      photoId: null,
      isOnline: false,
    },
    location: 'Private Garage - Unit 12',
    unreadCount: 0,
    hasMoreMessages: false,
    loadedMessageCount: 1,
    messages: [
      {
        id: 'f4d6b5c9-1c53-4cbc-b8d0-e54db6f1d701',
        conversationId: '7ae68e16-cf0b-448a-934f-7496d24be444',
        senderId: '93775b34-95f7-49c7-9205-95785c66ec01',
        content: 'The gate code worked perfectly.',
        status: 'read',
        sentAt: buildDate(3, 13, 17, 18),
        isEdited: false,
      },
    ],
  },
];

export class MockChatRepository implements ChatRepository {
  private readonly listeners = new Set<ChatRepositoryListener>();

  subscribe(listener: ChatRepositoryListener) {
    this.listeners.add(listener);

    return () => {
      this.listeners.delete(listener);
    };
  }

  async listThreads(): Promise<ChatThread[]> {
    await sleep(MOCK_CHAT_DELAY_MS);
    return cloneThreads(sortThreads(mockThreads));
  }

  async getThread(conversationId: string): Promise<ChatThread> {
    await sleep(MOCK_CHAT_DELAY_MS);
    return cloneThread(getThreadFromListOrThrow(mockThreads, conversationId));
  }

  async getOrCreateConversation(_recipientId: string) {
    await sleep(MOCK_CHAT_DELAY_MS);
    return cloneThread(mockThreads[0]!).conversation;
  }

  async loadOlderMessages(conversationId: string): Promise<ChatThread> {
    await sleep(MOCK_CHAT_DELAY_MS);
    return cloneThread(getThreadFromListOrThrow(mockThreads, conversationId));
  }

  async sendMessage(
    conversationId: string,
    senderId: string,
    content: string,
  ): Promise<ChatThread> {
    await sleep(MOCK_CHAT_DELAY_MS);

    const thread = getThreadFromListOrThrow(mockThreads, conversationId);
    const now = new Date().toISOString();
    const nextMessage: ChatMessage = {
      id: createMessageId(),
      conversationId,
      senderId,
      content: content.trim(),
      status: thread.participant.isOnline ? 'read' : 'sent',
      sentAt: now,
      isEdited: false,
    };

    thread.messages.push(nextMessage);
    thread.conversation.updatedAt = now;
    thread.loadedMessageCount = thread.messages.length;

    this.emit({ type: 'threads_changed', conversationId });
    return cloneThread(thread);
  }

  async editMessage(
    conversationId: string,
    messageId: string,
    senderId: string,
    content: string,
  ): Promise<ChatThread> {
    await sleep(MOCK_CHAT_DELAY_MS);

    const thread = getThreadFromListOrThrow(mockThreads, conversationId);
    const message = getMessageOrThrow(thread, messageId);
    if (message.senderId !== senderId) {
      throw new Error('Only the sender can edit this message.');
    }

    const now = new Date().toISOString();
    message.content = content.trim();
    message.isEdited = true;
    message.editedAt = now;
    thread.conversation.updatedAt = now;

    this.emit({ type: 'threads_changed', conversationId });
    return cloneThread(thread);
  }

  async deleteMessage(
    conversationId: string,
    messageId: string,
    senderId: string,
  ): Promise<ChatThread> {
    await sleep(MOCK_CHAT_DELAY_MS);

    const thread = getThreadFromListOrThrow(mockThreads, conversationId);
    const message = getMessageOrThrow(thread, messageId);
    if (message.senderId !== senderId) {
      throw new Error('Only the sender can remove this message.');
    }

    thread.messages = thread.messages.filter((candidate) => candidate.id !== messageId);
    thread.conversation.updatedAt = new Date().toISOString();
    thread.loadedMessageCount = thread.messages.length;

    this.emit({ type: 'threads_changed', conversationId });
    return cloneThread(thread);
  }

  async markConversationRead(conversationId: string): Promise<void> {
    await sleep(MOCK_CHAT_DELAY_MS);

    const thread = getThreadFromListOrThrow(mockThreads, conversationId);
    thread.messages = thread.messages.map((message) => {
      if (message.senderId !== MOCK_USER.id) {
        return {
          ...message,
          status: 'read',
        };
      }

      return message;
    });
    thread.unreadCount = 0;

    this.emit({ type: 'threads_changed', conversationId });
  }

  private emit(event: ChatRepositoryEvent) {
    for (const listener of this.listeners) {
      listener(event);
    }
  }
}
