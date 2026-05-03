import { usePathname, useRouter } from 'expo-router';
import { type PropsWithChildren, useEffect, useMemo, useRef } from 'react';

import { getCallService } from '@/services/calls';
import { useAppSelector } from '@/store/hooks';

function isCallRoute(pathname: string | null, conversationId: string) {
  return pathname === `/call/${conversationId}`;
}

export function CallProvider({ children }: PropsWithChildren) {
  const router = useRouter();
  const pathname = usePathname();
  const callService = useMemo(() => getCallService(), []);
  const isAuthenticated = useAppSelector(
    (state) =>
      state.auth.isHydrated &&
      state.auth.status === 'authenticated' &&
      !!state.auth.user &&
      !!state.auth.accessToken,
  );
  const lastHandledIncomingCallIdRef = useRef<string | null>(null);

  const contextRef = useRef({ router, pathname });
  contextRef.current = { router, pathname };

  useEffect(() => {
    if (!isAuthenticated) {
      callService.dispose();
      lastHandledIncomingCallIdRef.current = null;
      return;
    }

    return callService.subscribe((snapshot) => {
      const session = snapshot.session;

      if (!session || session.status === 'ended' || session.status === 'failed') {
        lastHandledIncomingCallIdRef.current = null;
        return;
      }

      if (
        session.direction !== 'incoming' ||
        session.status !== 'ringing' ||
        lastHandledIncomingCallIdRef.current === session.id ||
        isCallRoute(contextRef.current.pathname, session.conversationId)
      ) {
        return;
      }

      lastHandledIncomingCallIdRef.current = session.id;
      contextRef.current.router.push({
        params: { conversationId: session.conversationId },
        pathname: '/call/[conversationId]',
      });
    });
  }, [callService, isAuthenticated]);

  return children;
}
