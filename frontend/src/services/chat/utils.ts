import {
  CHAT_CONVERSATION_NOT_FOUND_MESSAGE,
  CHAT_MESSAGE_NOT_FOUND_MESSAGE,
  CHAT_OFFLINE_CONVERSATION_UNAVAILABLE_MESSAGE,
} from './constants';
import type { ChatMessage, ChatThread } from './types';

export function sleep(ms: number) {
  return new Promise<void>((resolve) => {
    setTimeout(resolve, ms);
  });
}

export function createChatLocalId(prefix: string) {
  return `${prefix}-${Date.now()}-${Math.random().toString(16).slice(2, 10)}`;
}

export function isPendingLocalMessage(message: ChatMessage) {
  return message.syncState != null && message.syncState !== 'synced';
}

export function countLoadedRemoteMessages(messages: ChatMessage[]) {
  return messages.filter((message) => !isPendingLocalMessage(message)).length;
}

export function getLoadedMessageCount(thread: ChatThread) {
  return Number.isFinite(thread.loadedMessageCount)
    ? Math.max(0, thread.loadedMessageCount)
    : countLoadedRemoteMessages(thread.messages);
}

export function cloneThread(thread: ChatThread): ChatThread {
  return {
    ...thread,
    conversation: { ...thread.conversation },
    participant: { ...thread.participant },
    hasMoreMessages: Boolean(thread.hasMoreMessages),
    loadedMessageCount: getLoadedMessageCount(thread),
    messages: thread.messages.map((message) => ({ ...message })),
  };
}

export function cloneThreads(threads: ChatThread[]): ChatThread[] {
  return threads.map(cloneThread);
}

export function sortMessages(messages: ChatMessage[]) {
  return [...messages].sort(
    (left, right) => new Date(left.sentAt).getTime() - new Date(right.sentAt).getTime(),
  );
}

export function sortThreads(threads: ChatThread[]) {
  return [...threads].sort((left, right) => {
    const leftTimestamp =
      left.messages[left.messages.length - 1]?.sentAt ?? left.conversation.updatedAt;
    const rightTimestamp =
      right.messages[right.messages.length - 1]?.sentAt ?? right.conversation.updatedAt;

    return new Date(rightTimestamp).getTime() - new Date(leftTimestamp).getTime();
  });
}

export function mergeMessagesById(baseMessages: ChatMessage[], overridingMessages: ChatMessage[]) {
  const messagesById = new Map<string, ChatMessage>();

  for (const message of baseMessages) {
    messagesById.set(message.id, { ...message });
  }

  for (const message of overridingMessages) {
    messagesById.set(message.id, { ...message });
  }

  return sortMessages([...messagesById.values()]);
}

export function getThreadFromListOrThrow(threads: ChatThread[], conversationId: string) {
  const thread = threads.find((candidate) => candidate.conversation.id === conversationId);
  if (!thread) {
    throw new Error(CHAT_CONVERSATION_NOT_FOUND_MESSAGE);
  }

  return thread;
}

export function getCachedThreadOrThrow(threads: Map<string, ChatThread>, conversationId: string) {
  const cachedThread = threads.get(conversationId);
  if (!cachedThread) {
    throw new Error(CHAT_OFFLINE_CONVERSATION_UNAVAILABLE_MESSAGE);
  }

  return cloneThread(cachedThread);
}

export function getMessageOrThrow(thread: ChatThread, messageId: string) {
  const message = thread.messages.find((candidate) => candidate.id === messageId);
  if (!message) {
    throw new Error(CHAT_MESSAGE_NOT_FOUND_MESSAGE);
  }

  return message;
}

export function isUnreadIncomingMessage(message: ChatMessage, currentUserId: string) {
  return message.senderId !== currentUserId && message.status !== 'read';
}
