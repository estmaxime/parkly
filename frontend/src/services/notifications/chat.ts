import { getNotificationsModule, initializeNotificationsAsync } from './native';
import type {
  ChatNotificationData,
  ChatNotificationPayload,
  NotificationResponseLike,
} from './types';

function isChatNotificationData(value: unknown): value is ChatNotificationData {
  if (!value || typeof value !== 'object') {
    return false;
  }

  const data = value as Partial<ChatNotificationData>;
  return (
    data.type === 'chat_message' &&
    typeof data.conversationId === 'string' &&
    typeof data.messageId === 'string' &&
    typeof data.senderId === 'string'
  );
}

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

export function getConversationIdFromNotificationResponse(
  response: NotificationResponseLike | null | undefined,
) {
  const data = response?.notification.request.content.data;
  if (!isChatNotificationData(data)) {
    return null;
  }

  return data.conversationId;
}

export function getNotificationResponseIdentifier(
  response: NotificationResponseLike | null | undefined,
) {
  return response?.notification.request.identifier ?? null;
}

export function addChatNotificationResponseReceivedListener(
  listener: (response: NotificationResponseLike) => void,
) {
  const notifications = getNotificationsModule();
  if (!notifications) {
    return null;
  }

  return notifications.addNotificationResponseReceivedListener(listener);
}

export async function getLastChatNotificationResponseAsync() {
  const notifications = getNotificationsModule();
  if (!notifications) {
    return null;
  }

  return notifications.getLastNotificationResponseAsync();
}
