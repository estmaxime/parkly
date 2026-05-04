import { getNotificationsModule, initializeNotificationsAsync } from './native';
import type { ChatNotificationData, ChatNotificationPayload } from './types';

export async function scheduleChatMessageNotificationAsync(payload: ChatNotificationPayload) {
  await initializeNotificationsAsync();
  const notifications = getNotificationsModule();
  if (!notifications) {
    return;
  }

  await notifications.scheduleNotificationAsync({
    content: {
      title: payload.senderName,
      body: payload.content,
      data: {
        conversationId: payload.conversationId,
        messageId: payload.messageId,
        senderId: payload.senderId,
        type: 'chat_message',
      } satisfies ChatNotificationData,
      sound: 'default',
    },
    trigger: null,
  });
}
