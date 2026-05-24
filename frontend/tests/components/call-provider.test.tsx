import { render, screen } from '@testing-library/react-native';
import React from 'react';
import { Text } from 'react-native';

import { CallProvider } from '@/components/call/call-provider';
import type { VoiceCallSession, VoiceCallSnapshot } from '@/services/calls';

type MockAuthState = {
  auth: {
    accessToken: string | null;
    isHydrated: boolean;
    status: 'idle' | 'loading' | 'authenticated' | 'error';
    user: { id: string } | null;
  };
};

const mockPush = jest.fn();
const mockReplace = jest.fn();
const mockSubscribe = jest.fn();
const mockDispose = jest.fn();
const mockUseAppSelector = jest.fn();

let mockPathname = '/explore';
let capturedListener: ((snapshot: VoiceCallSnapshot) => void) | null = null;

function incomingSession(overrides: Partial<VoiceCallSession> = {}): VoiceCallSession {
  return {
    audioOnly: true,
    conversationId: 'conversation-42',
    createdAt: '2026-04-20T10:00:00.000Z',
    direction: 'incoming',
    id: 'call-1',
    cameraFacing: 'front',
    isMuted: false,
    isLocalVideoEnabled: false,
    isRemoteVideoEnabled: false,
    isSpeakerOn: false,
    isVideoNegotiating: false,
    participantId: 'user-2',
    participantName: 'Sarah M.',
    status: 'ringing',
    ...overrides,
  };
}

jest.mock('expo-router', () => ({
  usePathname: () => mockPathname,
  useRouter: () => ({
    push: mockPush,
    replace: mockReplace,
  }),
}));

jest.mock('@/services/calls', () => ({
  getCallService: () => ({
    dispose: mockDispose,
    subscribe: mockSubscribe,
  }),
}));

jest.mock('@/store/hooks', () => ({
  useAppSelector: (selector: (state: MockAuthState) => unknown) => mockUseAppSelector(selector),
}));

describe('CallProvider', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockPathname = '/explore';
    capturedListener = null;
    mockSubscribe.mockImplementation((listener) => {
      capturedListener = listener;
      return jest.fn();
    });
    mockUseAppSelector.mockImplementation((selector) =>
      selector({
        auth: {
          accessToken: 'token-123',
          isHydrated: true,
          status: 'authenticated',
          user: {
            id: 'user-1',
          },
        },
      }),
    );
  });

  it('subscribes to the call service while authenticated', () => {
    render(
      <CallProvider>
        <Text testID="call-provider-child">Child</Text>
      </CallProvider>,
    );

    expect(screen.getByTestId('call-provider-child')).toBeTruthy();
    expect(mockSubscribe).toHaveBeenCalledTimes(1);
    expect(mockDispose).not.toHaveBeenCalled();
  });

  it('routes to the call screen when an incoming call starts on another screen', () => {
    render(
      <CallProvider>
        <Text>Child</Text>
      </CallProvider>,
    );

    expect(capturedListener).toBeTruthy();

    capturedListener?.({
      session: {
        audioOnly: true,
        conversationId: 'conversation-42',
        createdAt: '2026-04-20T10:00:00.000Z',
        direction: 'incoming',
        id: 'call-1',
        cameraFacing: 'front',
        isMuted: false,
        isLocalVideoEnabled: false,
        isRemoteVideoEnabled: false,
        isSpeakerOn: false,
        isVideoNegotiating: false,
        participantId: 'user-2',
        participantName: 'Sarah M.',
        status: 'ringing',
      },
      signalingState: 'connected',
    });

    expect(mockPush).toHaveBeenCalledWith({
      params: { conversationId: 'conversation-42' },
      pathname: '/call/[conversationId]',
    });
  });

  it('does not push when the user is already on that call screen', () => {
    mockPathname = '/call/conversation-42';

    render(
      <CallProvider>
        <Text>Child</Text>
      </CallProvider>,
    );

    capturedListener?.({
      session: {
        audioOnly: true,
        conversationId: 'conversation-42',
        createdAt: '2026-04-20T10:00:00.000Z',
        direction: 'incoming',
        id: 'call-1',
        cameraFacing: 'front',
        isMuted: false,
        isLocalVideoEnabled: false,
        isRemoteVideoEnabled: false,
        isSpeakerOn: false,
        isVideoNegotiating: false,
        participantId: 'user-2',
        participantName: 'Sarah M.',
        status: 'ringing',
      },
      signalingState: 'connected',
    });

    expect(mockPush).not.toHaveBeenCalled();
  });

  it('ignores non-ringing sessions and resets the duplicate guard after terminal sessions', () => {
    render(
      <CallProvider>
        <Text>Child</Text>
      </CallProvider>,
    );

    capturedListener?.({
      session: incomingSession({ direction: 'outgoing' }),
      signalingState: 'connected',
    });
    capturedListener?.({
      session: incomingSession({ id: 'call-connected', status: 'connected' }),
      signalingState: 'connected',
    });
    capturedListener?.({
      session: null,
      signalingState: 'connected',
    });
    capturedListener?.({
      session: incomingSession({ id: 'call-failed', status: 'failed' }),
      signalingState: 'connected',
    });

    expect(mockPush).not.toHaveBeenCalled();

    capturedListener?.({
      session: incomingSession(),
      signalingState: 'connected',
    });
    capturedListener?.({
      session: incomingSession(),
      signalingState: 'connected',
    });

    expect(mockPush).toHaveBeenCalledTimes(1);

    capturedListener?.({
      session: incomingSession({ status: 'ended' }),
      signalingState: 'connected',
    });
    capturedListener?.({
      session: incomingSession(),
      signalingState: 'connected',
    });

    expect(mockPush).toHaveBeenCalledTimes(2);
  });

  it('disposes the call service when auth is unavailable', () => {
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

    render(
      <CallProvider>
        <Text>Child</Text>
      </CallProvider>,
    );

    expect(mockDispose).toHaveBeenCalledTimes(1);
    expect(mockSubscribe).not.toHaveBeenCalled();
  });

  it('does not subscribe when stale credentials exist outside authenticated status', () => {
    mockUseAppSelector.mockImplementation((selector) =>
      selector({
        auth: {
          accessToken: 'stale-token',
          isHydrated: true,
          status: 'error',
          user: {
            id: 'user-1',
          },
        },
      }),
    );

    render(
      <CallProvider>
        <Text>Child</Text>
      </CallProvider>,
    );

    expect(mockDispose).toHaveBeenCalledTimes(1);
    expect(mockSubscribe).not.toHaveBeenCalled();
  });
});
