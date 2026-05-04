import { render, waitFor } from '@testing-library/react-native';
import { Text } from 'react-native';

import { NotificationProvider } from '@/components/notification/notification-provider';
import type { NotificationResponseLike } from '@/services/notifications';

type MockAuthState = {
  auth: {
    accessToken: string | null;
    isHydrated: boolean;
    status: 'idle' | 'loading' | 'authenticated' | 'error';
    user: { id: string } | null;
  };
};

const mockPush = jest.fn();
const mockSubscribe = jest.fn();
const mockUseAppSelector = jest.fn();
const mockRegisterDevicePushTokenAsync = jest.fn();
const mockScheduleChatMessageNotificationAsync = jest.fn();

let mockPathname = '/explore';
let mockLastNotificationResponse: NotificationResponseLike | null = null;
let mockNotificationResponseListener: ((response: NotificationResponseLike) => void) | null = null;
let mockChatRepositoryListener:
  | ((event: {
      content: string;
      conversationId: string;
      messageId: string;
      senderId: string;
      senderName: string;
      type: 'message_received';
    }) => void)
  | null = null;

jest.mock('expo-router', () => ({
  usePathname: () => mockPathname,
  useRouter: () => ({
    push: mockPush,
  }),
}));

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_CHAT_MODE: 'http',
  },
}));

jest.mock('@/store/hooks', () => ({
  useAppSelector: (selector: (state: MockAuthState) => unknown) => mockUseAppSelector(selector),
}));

jest.mock('@/services/chat', () => ({
  getChatRepository: () => ({
    subscribe: mockSubscribe,
  }),
}));

jest.mock('@/services/notifications', () => {
  const actual = jest.requireActual('@/services/notifications');

  return {
    ...actual,
    addPushNotificationResponseReceivedListener: jest.fn((listener) => {
      mockNotificationResponseListener = listener;
      return { remove: jest.fn() };
    }),
    getLastPushNotificationResponseAsync: jest.fn(async () => mockLastNotificationResponse),
    registerDevicePushTokenAsync: (...args: unknown[]) => mockRegisterDevicePushTokenAsync(...args),
    scheduleChatMessageNotificationAsync: (...args: unknown[]) =>
      mockScheduleChatMessageNotificationAsync(...args),
  };
});

function renderNotificationProvider(state: MockAuthState) {
  mockUseAppSelector.mockImplementation((selector) => selector(state));

  return render(
    <NotificationProvider>
      <Text>Child</Text>
    </NotificationProvider>,
  );
}

describe('NotificationProvider', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockPathname = '/explore';
    mockLastNotificationResponse = null;
    mockNotificationResponseListener = null;
    mockChatRepositoryListener = null;
    mockRegisterDevicePushTokenAsync.mockResolvedValue(false);
    mockScheduleChatMessageNotificationAsync.mockResolvedValue(undefined);
    mockSubscribe.mockImplementation((listener) => {
      mockChatRepositoryListener = listener;
      return jest.fn();
    });
  });

  it('navigates to leave-review on cold start from a booking review notification tap', async () => {
    mockLastNotificationResponse = {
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

    renderNotificationProvider({
      auth: {
        accessToken: 'access-token',
        isHydrated: true,
        status: 'authenticated',
        user: { id: 'user-1' },
      },
    });

    await waitFor(() => {
      expect(mockPush).toHaveBeenCalledWith({
        pathname: '/parking/reviews/leave/[id]',
        params: {
          bookingId: 'booking-1',
          id: 'parking-1',
          photoUrl: 'https://cdn.parkly.test/parking.jpg',
          title: 'Central Garage',
        },
      });
    });

    expect(mockRegisterDevicePushTokenAsync).toHaveBeenCalledWith('access-token');
  });

  it('queues booking review navigation until auth hydration completes', async () => {
    const view = renderNotificationProvider({
      auth: {
        accessToken: null,
        isHydrated: false,
        status: 'idle',
        user: null,
      },
    });

    expect(mockNotificationResponseListener).toBeTruthy();

    mockNotificationResponseListener?.({
      notification: {
        request: {
          content: {
            data: {
              type: 'booking_over_review',
              bookingId: 'booking-2',
              parkingId: 'parking-2',
            },
          },
          identifier: 'booking-response-2',
        },
      },
    });

    mockUseAppSelector.mockImplementation((selector) =>
      selector({
        auth: {
          accessToken: 'access-token',
          isHydrated: true,
          status: 'authenticated',
          user: { id: 'user-1' },
        },
      }),
    );

    view.rerender(
      <NotificationProvider>
        <Text>Child</Text>
      </NotificationProvider>,
    );

    await waitFor(() => {
      expect(mockPush).toHaveBeenCalledWith({
        pathname: '/parking/reviews/leave/[id]',
        params: {
          bookingId: 'booking-2',
          id: 'parking-2',
        },
      });
    });
  });

  it('preserves chat notification tap navigation', async () => {
    renderNotificationProvider({
      auth: {
        accessToken: 'access-token',
        isHydrated: true,
        status: 'authenticated',
        user: { id: 'user-1' },
      },
    });

    mockNotificationResponseListener?.({
      notification: {
        request: {
          content: {
            data: {
              type: 'chat_message',
              conversationId: 'conversation-42',
              messageId: 'message-7',
              senderId: 'sender-3',
            },
          },
          identifier: 'chat-response-1',
        },
      },
    });

    await waitFor(() => {
      expect(mockPush).toHaveBeenCalledWith({
        pathname: '/chat/[conversationId]',
        params: {
          conversationId: 'conversation-42',
        },
      });
    });
  });

  it('still schedules local chat notifications when backend push registration is unavailable', async () => {
    renderNotificationProvider({
      auth: {
        accessToken: 'access-token',
        isHydrated: true,
        status: 'authenticated',
        user: { id: 'user-1' },
      },
    });

    await waitFor(() => {
      expect(mockSubscribe).toHaveBeenCalledTimes(1);
    });

    mockChatRepositoryListener?.({
      type: 'message_received',
      conversationId: 'conversation-42',
      messageId: 'message-7',
      senderId: 'sender-3',
      senderName: 'Sarah M.',
      content: 'Sent you a message',
    });

    await waitFor(() => {
      expect(mockScheduleChatMessageNotificationAsync).toHaveBeenCalledWith({
        content: 'Sent you a message',
        conversationId: 'conversation-42',
        messageId: 'message-7',
        senderId: 'sender-3',
        senderName: 'Sarah M.',
      });
    });
  });
});
