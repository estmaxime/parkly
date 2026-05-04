import { usePathname, useRouter } from 'expo-router';
import type { PropsWithChildren } from 'react';
import { useEffect, useRef } from 'react';

import { config } from '@/config/env';
import { getChatRepository } from '@/services/chat';
import type { NotificationNavigationTarget } from '@/services/notifications';
import {
  addPushNotificationResponseReceivedListener,
  getLastPushNotificationResponseAsync,
  getNotificationNavigationTarget,
  getNotificationResponseIdentifier,
  registerDevicePushTokenAsync,
  scheduleChatMessageNotificationAsync,
} from '@/services/notifications';
import { useAppSelector } from '@/store/hooks';
import { logger } from '@/utils/logger';

function isConversationRoute(pathname: string, conversationId: string) {
  return pathname === `/chat/${conversationId}`;
}

function isLeaveReviewRoute(pathname: string, parkingId: string) {
  return pathname === `/parking/reviews/leave/${parkingId}`;
}

function isNotificationTargetRoute(pathname: string, target: NotificationNavigationTarget) {
  if (target.type === 'chat_message') {
    return isConversationRoute(pathname, target.params.conversationId);
  }

  return isLeaveReviewRoute(pathname, target.params.id);
}

function pushNotificationTarget(
  router: ReturnType<typeof useRouter>,
  target: NotificationNavigationTarget,
) {
  if (target.type === 'chat_message') {
    router.push({
      pathname: target.pathname,
      params: {
        conversationId: target.params.conversationId,
      },
    });
    return;
  }

  router.push({
    pathname: target.pathname,
    params: {
      bookingId: target.params.bookingId,
      id: target.params.id,
      ...(target.params.title ? { title: target.params.title } : {}),
      ...(target.params.photoUrl ? { photoUrl: target.params.photoUrl } : {}),
    },
  });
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
  const pendingNavigationTargetRef = useRef<NotificationNavigationTarget | null>(null);
  const handledResponseIdRef = useRef<string | null>(null);
  const notifiedMessageIdsRef = useRef(new Set<string>());

  pathnameRef.current = pathname;
  readyToNavigateRef.current = isHydrated && authStatus === 'authenticated';

  useEffect(() => {
    if (!readyToNavigateRef.current || !pendingNavigationTargetRef.current) {
      return;
    }

    const target = pendingNavigationTargetRef.current;
    pendingNavigationTargetRef.current = null;

    if (isNotificationTargetRoute(pathnameRef.current, target)) {
      return;
    }

    pushNotificationTarget(router, target);
  }, [authStatus, isHydrated, router]);

  useEffect(() => {
    const handleResponse = (response: Parameters<typeof getNotificationNavigationTarget>[0]) => {
      const responseId = getNotificationResponseIdentifier(response);
      if (responseId && handledResponseIdRef.current === responseId) {
        return;
      }

      handledResponseIdRef.current = responseId;

      const target = getNotificationNavigationTarget(response);
      if (!target) {
        return;
      }

      if (!readyToNavigateRef.current) {
        pendingNavigationTargetRef.current = target;
        return;
      }

      if (isNotificationTargetRoute(pathnameRef.current, target)) {
        return;
      }

      pushNotificationTarget(router, target);
    };

    let isMounted = true;

    void getLastPushNotificationResponseAsync().then((response) => {
      if (response && isMounted) {
        handleResponse(response);
      }
    });

    const subscription = addPushNotificationResponseReceivedListener(handleResponse);

    return () => {
      isMounted = false;
      subscription?.remove();
    };
  }, [router]);

  useEffect(() => {
    if (authStatus !== 'authenticated') {
      backendPushRegisteredRef.current = false;
      if (isHydrated) {
        pendingNavigationTargetRef.current = null;
      }
      notifiedMessageIdsRef.current.clear();
      return;
    }

    if (!isHydrated || !currentUserId || !accessToken) {
      return;
    }

    let isCancelled = false;

    backendPushRegisteredRef.current = false;
    void registerDevicePushTokenAsync(accessToken).then((isRegistered) => {
      if (!isCancelled) {
        backendPushRegisteredRef.current = isRegistered;
      }
    });

    return () => {
      isCancelled = true;
    };
  }, [accessToken, authStatus, currentUserId, isHydrated]);

  useEffect(() => {
    if (
      !isHydrated ||
      authStatus !== 'authenticated' ||
      !currentUserId ||
      !accessToken ||
      config.EXPO_PUBLIC_CHAT_MODE !== 'http'
    ) {
      return;
    }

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
