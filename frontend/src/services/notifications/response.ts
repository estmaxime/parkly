import { getNotificationsModule } from './native';
import type {
  BookingOverReviewNotificationData,
  ChatNotificationData,
  NotificationData,
  NotificationNavigationTarget,
  NotificationResponseLike,
} from './types';

function isNonEmptyString(value: unknown): value is string {
  return typeof value === 'string' && value.trim().length > 0;
}

function readOptionalString(value: unknown) {
  return isNonEmptyString(value) ? value : undefined;
}

function isChatNotificationData(value: unknown): value is ChatNotificationData {
  if (!value || typeof value !== 'object') {
    return false;
  }

  const data = value as Partial<ChatNotificationData>;
  return (
    data.type === 'chat_message' &&
    isNonEmptyString(data.conversationId) &&
    isNonEmptyString(data.messageId) &&
    isNonEmptyString(data.senderId)
  );
}

function isBookingOverReviewNotificationData(
  value: unknown,
): value is BookingOverReviewNotificationData {
  if (!value || typeof value !== 'object') {
    return false;
  }

  const data = value as Partial<BookingOverReviewNotificationData>;
  return (
    data.type === 'booking_over_review' &&
    isNonEmptyString(data.bookingId) &&
    isNonEmptyString(data.parkingId) &&
    (data.title === undefined || isNonEmptyString(data.title)) &&
    (data.photoUrl === undefined || isNonEmptyString(data.photoUrl))
  );
}

export function parseNotificationData(value: unknown): NotificationData | null {
  if (isChatNotificationData(value)) {
    return value;
  }

  if (isBookingOverReviewNotificationData(value)) {
    return {
      ...value,
      photoUrl: readOptionalString(value.photoUrl),
      title: readOptionalString(value.title),
    };
  }

  return null;
}

export function getNotificationNavigationTarget(
  response: NotificationResponseLike | null | undefined,
): NotificationNavigationTarget | null {
  const data = parseNotificationData(response?.notification.request.content.data);
  if (!data) {
    return null;
  }

  switch (data.type) {
    case 'chat_message':
      return {
        type: 'chat_message',
        pathname: '/chat/[conversationId]',
        params: {
          conversationId: data.conversationId,
        },
      };
    case 'booking_over_review':
      return {
        type: 'booking_over_review',
        pathname: '/parking/reviews/leave/[id]',
        params: {
          bookingId: data.bookingId,
          id: data.parkingId,
          photoUrl: data.photoUrl,
          title: data.title,
        },
      };
    /* istanbul ignore next -- parseNotificationData only returns the discriminated union handled above. */
    default:
      return null;
  }
}

export function getNotificationResponseIdentifier(
  response: NotificationResponseLike | null | undefined,
) {
  return response?.notification.request.identifier ?? null;
}

export function addPushNotificationResponseReceivedListener(
  listener: (response: NotificationResponseLike) => void,
) {
  const notifications = getNotificationsModule();
  if (!notifications) {
    return null;
  }

  return notifications.addNotificationResponseReceivedListener(listener);
}

export async function getLastPushNotificationResponseAsync() {
  const notifications = getNotificationsModule();
  if (!notifications) {
    return null;
  }

  return notifications.getLastNotificationResponseAsync();
}
