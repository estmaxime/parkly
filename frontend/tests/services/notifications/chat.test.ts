describe('chat notifications', () => {
  beforeEach(() => {
    jest.resetModules();
    jest.clearAllMocks();
  });

  it('schedules local chat message notifications', async () => {
    const scheduleNotificationAsync = jest.fn(async () => 'notification-id');
    const initializeNotificationsAsync = jest.fn(async () => undefined);

    jest.doMock('@/services/notifications/native', () => ({
      getNotificationsModule: jest.fn(() => ({
        scheduleNotificationAsync,
      })),
      initializeNotificationsAsync,
    }));

    const { scheduleChatMessageNotificationAsync } = jest.requireActual(
      '@/services/notifications/chat',
    ) as typeof import('@/services/notifications/chat');

    await scheduleChatMessageNotificationAsync({
      content: 'Hello',
      conversationId: 'conversation-1',
      messageId: 'message-1',
      senderId: 'sender-1',
      senderName: 'Sarah Miller',
    });

    expect(initializeNotificationsAsync).toHaveBeenCalled();
    expect(scheduleNotificationAsync).toHaveBeenCalledWith({
      content: {
        title: 'Sarah Miller',
        body: 'Hello',
        data: {
          conversationId: 'conversation-1',
          messageId: 'message-1',
          senderId: 'sender-1',
          type: 'chat_message',
        },
        sound: 'default',
      },
      trigger: null,
    });
  });

  it('skips scheduling when notifications are unavailable', async () => {
    jest.doMock('@/services/notifications/native', () => ({
      getNotificationsModule: jest.fn(() => null),
      initializeNotificationsAsync: jest.fn(async () => undefined),
    }));

    const { scheduleChatMessageNotificationAsync } = jest.requireActual(
      '@/services/notifications/chat',
    ) as typeof import('@/services/notifications/chat');

    await expect(
      scheduleChatMessageNotificationAsync({
        content: 'Hello',
        conversationId: 'conversation-1',
        messageId: 'message-1',
        senderId: 'sender-1',
        senderName: 'Sarah Miller',
      }),
    ).resolves.toBeUndefined();
  });
});
