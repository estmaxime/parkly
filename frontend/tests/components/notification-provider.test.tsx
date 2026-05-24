import { act, render, waitFor } from '@testing-library/react-native';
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
const mockWarn = jest.fn();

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
      type: string;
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

jest.mock('@/utils/logger', () => ({
  logger: {
    warn: (...args: unknown[]) => mockWarn(...args),
  },
}));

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

  it('ignores duplicate, empty, and current-route notification responses', async () => {
    mockPathname = '/chat/conversation-42';
    renderNotificationProvider({
      auth: {
        accessToken: 'access-token',
        isHydrated: true,
        status: 'authenticated',
        user: { id: 'user-1' },
      },
    });

    await waitFor(() => {
      expect(mockNotificationResponseListener).toBeTruthy();
    });

    act(() => {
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
            identifier: 'same-route-chat',
          },
        },
      });
      mockNotificationResponseListener?.({
        notification: {
          request: {
            content: {
              data: {
                type: 'chat_message',
                conversationId: 'conversation-99',
                messageId: 'message-8',
                senderId: 'sender-3',
              },
            },
            identifier: 'same-route-chat',
          },
        },
      });
      mockNotificationResponseListener?.({
        notification: {
          request: {
            content: {
              data: {
                type: 'unknown',
              },
            },
            identifier: 'unknown-response',
          },
        },
      });
    });

    expect(mockPush).not.toHaveBeenCalled();
  });

  it('drops pending notification navigation when hydrated unauthenticated state renders', async () => {
    const view = renderNotificationProvider({
      auth: {
        accessToken: null,
        isHydrated: false,
        status: 'idle',
        user: null,
      },
    });

    act(() => {
      mockNotificationResponseListener?.({
        notification: {
          request: {
            content: {
              data: {
                type: 'booking_over_review',
                bookingId: 'booking-3',
                parkingId: 'parking-3',
              },
            },
            identifier: 'queued-then-cleared',
          },
        },
      });
    });

    mockUseAppSelector.mockImplementation((selector) =>
      selector({
        auth: {
          accessToken: null,
          isHydrated: true,
          status: 'idle',
          user: null,
        },
      }),
    );

    view.rerender(
      <NotificationProvider>
        <Text>Child</Text>
      </NotificationProvider>,
    );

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
      expect(mockRegisterDevicePushTokenAsync).toHaveBeenCalledWith('access-token');
    });
    expect(mockPush).not.toHaveBeenCalled();
  });

  it('drops queued navigation when hydration finishes on the target route', async () => {
    const view = renderNotificationProvider({
      auth: {
        accessToken: null,
        isHydrated: false,
        status: 'idle',
        user: null,
      },
    });

    act(() => {
      mockNotificationResponseListener?.({
        notification: {
          request: {
            content: {
              data: {
                type: 'booking_over_review',
                bookingId: 'booking-4',
                parkingId: 'parking-4',
              },
            },
            identifier: 'queued-same-route',
          },
        },
      });
    });

    mockPathname = '/parking/reviews/leave/parking-4';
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
      expect(mockRegisterDevicePushTokenAsync).toHaveBeenCalledWith('access-token');
    });
    expect(mockPush).not.toHaveBeenCalled();
  });

  it('skips push registration until auth has a token and user', async () => {
    renderNotificationProvider({
      auth: {
        accessToken: null,
        isHydrated: true,
        status: 'authenticated',
        user: { id: 'user-1' },
      },
    });

    expect(mockRegisterDevicePushTokenAsync).not.toHaveBeenCalled();
  });

  it('ignores backend registration results after unmount', async () => {
    let resolveRegistration: (isRegistered: boolean) => void = () => undefined;
    mockRegisterDevicePushTokenAsync.mockReturnValueOnce(
      new Promise<boolean>((resolve) => {
        resolveRegistration = resolve;
      }),
    );

    const view = renderNotificationProvider({
      auth: {
        accessToken: 'access-token',
        isHydrated: true,
        status: 'authenticated',
        user: { id: 'user-1' },
      },
    });

    await waitFor(() => {
      expect(mockRegisterDevicePushTokenAsync).toHaveBeenCalledWith('access-token');
    });

    view.unmount();

    await act(async () => {
      resolveRegistration(true);
      await Promise.resolve();
    });
  });

  it('filters chat events that should not create local notifications', async () => {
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

    act(() => {
      mockChatRepositoryListener?.({
        type: 'typing_started',
        conversationId: 'conversation-42',
        messageId: 'typing-1',
        senderId: 'sender-3',
        senderName: 'Sarah M.',
        content: '',
      });
      mockChatRepositoryListener?.({
        type: 'message_received',
        conversationId: 'conversation-42',
        messageId: 'message-self',
        senderId: 'user-1',
        senderName: 'Me',
        content: 'Self message',
      });
      mockChatRepositoryListener?.({
        type: 'message_received',
        conversationId: 'conversation-42',
        messageId: 'message-dup',
        senderId: 'sender-3',
        senderName: 'Sarah M.',
        content: 'First copy',
      });
      mockChatRepositoryListener?.({
        type: 'message_received',
        conversationId: 'conversation-42',
        messageId: 'message-dup',
        senderId: 'sender-3',
        senderName: 'Sarah M.',
        content: 'Second copy',
      });
    });

    await waitFor(() => {
      expect(mockScheduleChatMessageNotificationAsync).toHaveBeenCalledTimes(1);
    });
  });

  it('does not schedule local notifications for the open chat or backend-registered devices', async () => {
    mockPathname = '/chat/conversation-42';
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

    act(() => {
      mockChatRepositoryListener?.({
        type: 'message_received',
        conversationId: 'conversation-42',
        messageId: 'message-open-chat',
        senderId: 'sender-3',
        senderName: 'Sarah M.',
        content: 'Open chat',
      });
    });
    expect(mockScheduleChatMessageNotificationAsync).not.toHaveBeenCalled();

    mockPathname = '/explore';
    mockRegisterDevicePushTokenAsync.mockResolvedValueOnce(true);
    const view = renderNotificationProvider({
      auth: {
        accessToken: 'access-token',
        isHydrated: true,
        status: 'authenticated',
        user: { id: 'user-1' },
      },
    });

    await waitFor(() => {
      expect(mockRegisterDevicePushTokenAsync).toHaveBeenCalledWith('access-token');
    });

    act(() => {
      mockChatRepositoryListener?.({
        type: 'message_received',
        conversationId: 'conversation-99',
        messageId: 'message-backend',
        senderId: 'sender-3',
        senderName: 'Sarah M.',
        content: 'Backend handles this',
      });
    });
    expect(mockScheduleChatMessageNotificationAsync).not.toHaveBeenCalled();
    view.unmount();
  });

  it('logs local notification scheduling failures and falls back empty content', async () => {
    mockScheduleChatMessageNotificationAsync.mockRejectedValueOnce(new Error('schedule failed'));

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

    act(() => {
      mockChatRepositoryListener?.({
        type: 'message_received',
        conversationId: 'conversation-42',
        messageId: 'message-error',
        senderId: 'sender-3',
        senderName: 'Sarah M.',
        content: '',
      });
    });

    await waitFor(() => {
      expect(mockScheduleChatMessageNotificationAsync).toHaveBeenCalledWith(
        expect.objectContaining({
          content: 'Sent you a message',
          messageId: 'message-error',
        }),
      );
      expect(mockWarn).toHaveBeenCalledWith(
        'Failed to schedule chat notification.',
        expect.any(Error),
      );
    });
  });
});
