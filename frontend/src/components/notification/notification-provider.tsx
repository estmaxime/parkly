import { usePathname, useRouter } from 'expo-router';
import type { PropsWithChildren } from 'react';
import { useEffect, useRef } from 'react';

import { config } from '@/config/env';
import { getChatRepository } from '@/services/chat';
import {
  addChatNotificationResponseReceivedListener,
  getConversationIdFromNotificationResponse,
  getLastChatNotificationResponseAsync,
  getNotificationResponseIdentifier,
  registerDevicePushTokenAsync,
  scheduleChatMessageNotificationAsync,
} from '@/services/notifications';
import { useAppSelector } from '@/store/hooks';
import { logger } from '@/utils/logger';

function isConversationRoute(pathname: string, conversationId: string) {
  return pathname === `/chat/${conversationId}`;
}

export function NotificationProvider({ children }: PropsWithChildren) {
  const router = useRouter();
  const pathname = usePathname();
  const authStatus = useAppSelector((state) => state.auth.status);
  const isHydrated = useAppSelector((state) => state.auth.isHydrated);
  const currentUserId = useAppSelector((state) => state.auth.user?.id);
  const accessToken = useAppSelector((state) => state.auth.accessToken);

  const backendPushRegisteredRef = useRef(false);
  const readyToNavigateRef = useRef(false);
  const pathnameRef = useRef(pathname);
  const pendingConversationIdRef = useRef<string | null>(null);
  const handledResponseIdRef = useRef<string | null>(null);
  const notifiedMessageIdsRef = useRef(new Set<string>());

  pathnameRef.current = pathname;
  readyToNavigateRef.current = isHydrated && authStatus === 'authenticated';

  useEffect(() => {
    if (!readyToNavigateRef.current || !pendingConversationIdRef.current) {
      return;
    }

    const conversationId = pendingConversationIdRef.current;
    pendingConversationIdRef.current = null;

    if (isConversationRoute(pathnameRef.current, conversationId)) {
      return;
    }

    router.push({
      params: { conversationId },
      pathname: '/chat/[conversationId]',
    });
  }, [authStatus, isHydrated, router]);

  useEffect(() => {
    const handleResponse = (
      response: Parameters<typeof getConversationIdFromNotificationResponse>[0],
    ) => {
      const responseId = getNotificationResponseIdentifier(response);
      if (responseId && handledResponseIdRef.current === responseId) {
        return;
      }

      handledResponseIdRef.current = responseId;

      const conversationId = getConversationIdFromNotificationResponse(response);
      if (!conversationId) {
        return;
      }

      if (!readyToNavigateRef.current) {
        pendingConversationIdRef.current = conversationId;
        return;
      }

      if (isConversationRoute(pathnameRef.current, conversationId)) {
        return;
      }

      router.push({
        params: { conversationId },
        pathname: '/chat/[conversationId]',
      });
    };

    let isMounted = true;

    void getLastChatNotificationResponseAsync().then((response) => {
      if (response && isMounted) {
        handleResponse(response);
      }
    });

    const subscription = addChatNotificationResponseReceivedListener(handleResponse);

    return () => {
      isMounted = false;
      subscription?.remove();
    };
  }, [router]);

  useEffect(() => {
    if (authStatus !== 'authenticated') {
      backendPushRegisteredRef.current = false;
      pendingConversationIdRef.current = null;
      notifiedMessageIdsRef.current.clear();
      return;
    }

    if (!isHydrated || !currentUserId || !accessToken || config.EXPO_PUBLIC_CHAT_MODE !== 'http') {
      return;
    }

    backendPushRegisteredRef.current = false;
    void registerDevicePushTokenAsync(accessToken).then((isRegistered) => {
      backendPushRegisteredRef.current = isRegistered;
    });

    const unsubscribe = getChatRepository().subscribe((event) => {
      if (event.type !== 'message_received') {
        return;
      }

      if (event.senderId === currentUserId) {
        return;
      }

      if (notifiedMessageIdsRef.current.has(event.messageId)) {
        return;
      }

      notifiedMessageIdsRef.current.add(event.messageId);

      if (isConversationRoute(pathnameRef.current, event.conversationId)) {
        return;
      }

      if (backendPushRegisteredRef.current) {
        return;
      }

      void scheduleChatMessageNotificationAsync({
        content: event.content || 'Sent you a message',
        conversationId: event.conversationId,
        messageId: event.messageId,
        senderId: event.senderId,
        senderName: event.senderName,
      }).catch((error) => {
        logger.warn('Failed to schedule chat notification.', error);
      });
    });

    return unsubscribe;
  }, [accessToken, authStatus, currentUserId, isHydrated]);

  return children;
}
