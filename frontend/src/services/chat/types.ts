export type ChatMessageStatus = 'sent' | 'delivered' | 'read';
export type ChatMessageSyncState = 'synced' | 'pending_send' | 'pending_edit';

export interface ChatParticipant {
  id: string;
  name: string;
  shortName: string;
  initials: string;
  avatarColor: string;
  avatarUrl: string | null;
  photoId: string | null;
  isOnline: boolean;
}

export interface ChatConversation {
  id: string;
  user1Id: string;
  user2Id: string;
  createdAt: string;
  updatedAt: string;
}

export interface ChatMessage {
  id: string;
  conversationId: string;
  senderId: string;
  content: string;
  status: ChatMessageStatus;
  sentAt: string;
  isEdited: boolean;
  editedAt?: string;
  syncState?: ChatMessageSyncState;
}

export interface ChatThread {
  conversation: ChatConversation;
  participant: ChatParticipant;
  location: string;
  unreadCount: number;
  messages: ChatMessage[];
  hasMoreMessages: boolean;
  loadedMessageCount: number;
}

export type ChatRepositoryEvent =
  | {
      type: 'connection_changed';
      state: 'connected' | 'connecting' | 'disconnected';
    }
  | {
      type: 'message_received';
      conversationId: string;
      messageId: string;
      senderId: string;
      senderName: string;
      content: string;
      sentAt?: string;
    }
  | {
      type: 'presence_changed';
      conversationId?: string;
      isOnline?: boolean;
      userId?: string;
    }
  | {
      type: 'threads_changed';
      conversationId?: string;
    };

export type ChatRepositoryListener = (event: ChatRepositoryEvent) => void;

export interface ChatRepository {
  listThreads(): Promise<ChatThread[]>;
  getThread(conversationId: string): Promise<ChatThread>;
  getOrCreateConversation(recipientId: string): Promise<ChatConversation>;
  loadOlderMessages(conversationId: string): Promise<ChatThread>;
  sendMessage(conversationId: string, senderId: string, content: string): Promise<ChatThread>;
  editMessage(
    conversationId: string,
    messageId: string,
    senderId: string,
    content: string,
  ): Promise<ChatThread>;
  deleteMessage(conversationId: string, messageId: string, senderId: string): Promise<ChatThread>;
  markConversationRead(conversationId: string): Promise<void>;
  subscribe(listener: ChatRepositoryListener): () => void;
}
