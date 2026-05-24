import type { NotificationResponseLike } from '@/services/notifications';
import {
  getNotificationNavigationTarget,
  getNotificationResponseIdentifier,
  parseNotificationData,
} from '@/services/notifications';

describe('notification response parsing', () => {
  it('parses chat notification payloads', () => {
    expect(
      parseNotificationData({
        type: 'chat_message',
        conversationId: 'conversation-1',
        messageId: 'message-1',
        senderId: 'sender-1',
      }),
    ).toEqual({
      type: 'chat_message',
      conversationId: 'conversation-1',
      messageId: 'message-1',
      senderId: 'sender-1',
    });
  });

  it('parses booking review notification payloads', () => {
    expect(
      parseNotificationData({
        type: 'booking_over_review',
        bookingId: 'booking-1',
        parkingId: 'parking-1',
        photoUrl: 'https://cdn.parkly.test/parking.jpg',
        title: 'Central Garage',
      }),
    ).toEqual({
      type: 'booking_over_review',
      bookingId: 'booking-1',
      parkingId: 'parking-1',
      photoUrl: 'https://cdn.parkly.test/parking.jpg',
      title: 'Central Garage',
    });
  });

  it('maps booking review notification taps to the leave-review route', () => {
    const response: NotificationResponseLike = {
      notification: {
        request: {
          content: {
            data: {
              type: 'booking_over_review',
              bookingId: 'booking-1',
              parkingId: 'parking-1',
              photoUrl: 'https://cdn.parkly.test/parking.jpg',
              title: 'Central Garage',
            },
          },
          identifier: 'booking-response-1',
        },
      },
    };

    expect(getNotificationNavigationTarget(response)).toEqual({
      type: 'booking_over_review',
      pathname: '/parking/reviews/leave/[id]',
      params: {
        bookingId: 'booking-1',
        id: 'parking-1',
        photoUrl: 'https://cdn.parkly.test/parking.jpg',
        title: 'Central Garage',
      },
    });
  });

  it('maps chat notification taps to the chat route', () => {
    const response: NotificationResponseLike = {
      notification: {
        request: {
          content: {
            data: {
              type: 'chat_message',
              conversationId: 'conversation-1',
              messageId: 'message-1',
              senderId: 'sender-1',
            },
          },
          identifier: 'chat-response-1',
        },
      },
    };

    expect(getNotificationNavigationTarget(response)).toEqual({
      type: 'chat_message',
      pathname: '/chat/[conversationId]',
      params: {
        conversationId: 'conversation-1',
      },
    });
  });

  it('rejects malformed booking review notification payloads', () => {
    expect(
      parseNotificationData({
        type: 'booking_over_review',
        bookingId: 'booking-1',
      }),
    ).toBeNull();
  });

  it('rejects malformed and unknown notification payloads', () => {
    expect(parseNotificationData(null)).toBeNull();
    expect(parseNotificationData({ type: 'chat_message', conversationId: ' ' })).toBeNull();
    expect(
      parseNotificationData({
        type: 'booking_over_review',
        bookingId: 'booking-1',
        parkingId: 'parking-1',
        title: ' ',
      }),
    ).toBeNull();
    expect(
      parseNotificationData({
        type: 'booking_over_review',
        bookingId: 'booking-1',
        parkingId: 'parking-1',
        photoUrl: ' ',
      }),
    ).toBeNull();
    expect(parseNotificationData({ type: 'unknown' })).toBeNull();
  });

  it('returns null navigation targets and extracts response identifiers', () => {
    expect(getNotificationNavigationTarget(null)).toBeNull();
    expect(
      getNotificationNavigationTarget({
        notification: {
          request: {
            content: {
              data: {
                type: 'unknown',
              },
            },
            identifier: 'unknown-response-1',
          },
        },
      }),
    ).toBeNull();
    expect(
      getNotificationResponseIdentifier({
        notification: {
          request: {
            content: { data: {} },
            identifier: 'response-1',
          },
        },
      }),
    ).toBe('response-1');
    expect(getNotificationResponseIdentifier(undefined)).toBeNull();
  });

  it('normalizes blank optional booking metadata to undefined', () => {
    expect(
      parseNotificationData({
        type: 'booking_over_review',
        bookingId: 'booking-1',
        parkingId: 'parking-1',
      }),
    ).toEqual({
      type: 'booking_over_review',
      bookingId: 'booking-1',
      parkingId: 'parking-1',
      photoUrl: undefined,
      title: undefined,
    });
  });

  it('proxies notification response listeners when the native module is available', async () => {
    jest.resetModules();
    const remove = jest.fn();
    const listener = jest.fn();
    const response: NotificationResponseLike = {
      notification: {
        request: {
          content: { data: {} },
          identifier: 'last-response',
        },
      },
    };
    const notifications = {
      addNotificationResponseReceivedListener: jest.fn(() => ({ remove })),
      getLastNotificationResponseAsync: jest.fn(async () => response),
    };

    jest.doMock('@/services/notifications/native', () => ({
      getNotificationsModule: jest.fn(() => notifications),
    }));

    const responseModule = jest.requireActual(
      '@/services/notifications/response',
    ) as typeof import('@/services/notifications/response');

    expect(responseModule.addPushNotificationResponseReceivedListener(listener)).toEqual({
      remove,
    });
    await expect(responseModule.getLastPushNotificationResponseAsync()).resolves.toBe(response);
  });

  it('returns null response helpers when the native notification module is unavailable', async () => {
    jest.resetModules();
    jest.doMock('@/services/notifications/native', () => ({
      getNotificationsModule: jest.fn(() => null),
    }));

    const responseModule = jest.requireActual(
      '@/services/notifications/response',
    ) as typeof import('@/services/notifications/response');

    expect(responseModule.addPushNotificationResponseReceivedListener(jest.fn())).toBeNull();
    await expect(responseModule.getLastPushNotificationResponseAsync()).resolves.toBeNull();
  });
});
