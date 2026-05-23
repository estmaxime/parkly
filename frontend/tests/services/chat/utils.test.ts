import type { ChatThread } from '@/services/chat';
import {
  cloneThread,
  countLoadedRemoteMessages,
  createChatLocalId,
  getCachedThreadOrThrow,
  getLoadedMessageCount,
  getMessageOrThrow,
  getThreadFromListOrThrow,
  isPendingLocalMessage,
  isUnreadIncomingMessage,
  mergeMessagesById,
  sleep,
  sortThreads,
} from '@/services/chat/utils';

const BASE_THREAD: ChatThread = {
  conversation: {
    id: 'conversation-1',
    user1Id: 'user-1',
    user2Id: 'user-2',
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
  unreadCount: 1,
  hasMoreMessages: false,
  loadedMessageCount: Number.NaN,
  messages: [
    {
      id: 'message-1',
      conversationId: 'conversation-1',
      senderId: 'user-2',
      content: 'Hello',
      status: 'sent',
      sentAt: '2026-04-18T09:30:00.000Z',
      isEdited: false,
    },
    {
      id: 'local-message-1',
      conversationId: 'conversation-1',
      senderId: 'user-1',
      content: 'Queued',
      status: 'sent',
      sentAt: '2026-04-18T09:31:00.000Z',
      isEdited: false,
      syncState: 'pending_send',
    },
  ],
};

describe('chat utility helpers', () => {
  afterEach(() => {
    jest.useRealTimers();
    jest.restoreAllMocks();
  });

  it('sleeps for the requested duration', async () => {
    jest.useFakeTimers();
    const promise = sleep(25);

    jest.advanceTimersByTime(24);
    let resolved = false;
    void promise.then(() => {
      resolved = true;
    });
    await Promise.resolve();
    expect(resolved).toBe(false);

    jest.advanceTimersByTime(1);
    await expect(promise).resolves.toBeUndefined();
  });

  it('creates deterministic local ids from timestamp and random suffix', () => {
    jest.spyOn(Date, 'now').mockReturnValue(123456789);
    jest.spyOn(Math, 'random').mockReturnValue(0.5);

    expect(createChatLocalId('local')).toBe('local-123456789-8');
  });

  it('counts only loaded remote messages and clamps explicit loaded counts', () => {
    expect(isPendingLocalMessage(BASE_THREAD.messages[0]!)).toBe(false);
    expect(isPendingLocalMessage(BASE_THREAD.messages[1]!)).toBe(true);
    expect(countLoadedRemoteMessages(BASE_THREAD.messages)).toBe(1);
    expect(getLoadedMessageCount(BASE_THREAD)).toBe(1);
    expect(getLoadedMessageCount({ ...BASE_THREAD, loadedMessageCount: -5 })).toBe(0);
    expect(getLoadedMessageCount({ ...BASE_THREAD, loadedMessageCount: 4 })).toBe(4);
  });

  it('clones threads deeply and normalizes hasMoreMessages', () => {
    const cloned = cloneThread({ ...BASE_THREAD, hasMoreMessages: 1 as never });

    cloned.conversation.updatedAt = 'changed';
    cloned.participant.name = 'Changed';
    cloned.messages[0]!.content = 'Changed';

    expect(BASE_THREAD.conversation.updatedAt).toBe('2026-04-18T10:00:00.000Z');
    expect(BASE_THREAD.participant.name).toBe('Sarah Miller');
    expect(BASE_THREAD.messages[0]!.content).toBe('Hello');
    expect(cloned.hasMoreMessages).toBe(true);
  });

  it('sorts threads by latest message or conversation timestamp', () => {
    const threadWithMessage = {
      ...BASE_THREAD,
      conversation: { ...BASE_THREAD.conversation, id: 'conversation-with-message' },
      messages: [
        {
          ...BASE_THREAD.messages[0]!,
          sentAt: '2026-04-18T12:00:00.000Z',
        },
      ],
    };
    const threadWithoutMessages = {
      ...BASE_THREAD,
      conversation: {
        ...BASE_THREAD.conversation,
        id: 'conversation-without-message',
        updatedAt: '2026-04-18T13:00:00.000Z',
      },
      messages: [],
    };

    expect(
      sortThreads([threadWithMessage, threadWithoutMessages]).map(
        (thread) => thread.conversation.id,
      ),
    ).toEqual(['conversation-without-message', 'conversation-with-message']);
    expect(
      sortThreads([threadWithoutMessages, threadWithMessage]).map(
        (thread) => thread.conversation.id,
      ),
    ).toEqual(['conversation-without-message', 'conversation-with-message']);
  });

  it('merges messages by id with overriding values sorted chronologically', () => {
    expect(
      mergeMessagesById(
        [
          {
            ...BASE_THREAD.messages[0]!,
            content: 'Old',
            sentAt: '2026-04-18T09:00:00.000Z',
          },
        ],
        [
          {
            ...BASE_THREAD.messages[0]!,
            content: 'New',
            sentAt: '2026-04-18T09:10:00.000Z',
          },
        ],
      ),
    ).toEqual([
      expect.objectContaining({
        content: 'New',
      }),
    ]);
  });

  it('throws for missing threads and messages', () => {
    expect(getThreadFromListOrThrow([BASE_THREAD], 'conversation-1')).toBe(BASE_THREAD);
    expect(() => getThreadFromListOrThrow([], 'missing')).toThrow('Conversation not found');
    expect(
      getCachedThreadOrThrow(new Map([['conversation-1', BASE_THREAD]]), 'conversation-1'),
    ).toEqual(
      expect.objectContaining({
        conversation: BASE_THREAD.conversation,
        loadedMessageCount: 1,
      }),
    );
    expect(() => getCachedThreadOrThrow(new Map(), 'missing')).toThrow(
      'Conversation is unavailable offline',
    );
    expect(getMessageOrThrow(BASE_THREAD, 'message-1')).toBe(BASE_THREAD.messages[0]);
    expect(() => getMessageOrThrow(BASE_THREAD, 'missing')).toThrow('Message not found');
  });

  it('detects unread incoming messages', () => {
    expect(isUnreadIncomingMessage(BASE_THREAD.messages[0]!, 'user-1')).toBe(true);
    expect(isUnreadIncomingMessage({ ...BASE_THREAD.messages[0]!, status: 'read' }, 'user-1')).toBe(
      false,
    );
    expect(
      isUnreadIncomingMessage({ ...BASE_THREAD.messages[0]!, senderId: 'user-1' }, 'user-1'),
    ).toBe(false);
  });
});
