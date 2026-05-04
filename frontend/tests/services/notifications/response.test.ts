import type { NotificationResponseLike } from '@/services/notifications';
import { getNotificationNavigationTarget, parseNotificationData } from '@/services/notifications';

describe('notification response parsing', () => {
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

  it('rejects malformed booking review notification payloads', () => {
    expect(
      parseNotificationData({
        type: 'booking_over_review',
        bookingId: 'booking-1',
      }),
    ).toBeNull();
  });
});
