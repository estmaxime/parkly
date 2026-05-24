import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import React from 'react';

import CallScreen from '@/app/call/[conversationId]';
import type { VoiceCallSession, VoiceCallSnapshot } from '@/services/calls';
import type { ChatThread } from '@/services/chat';

const CONVERSATION_ID = 'conversation-1';
const CURRENT_USER_ID = 'user-1';
const PARTICIPANT_ID = 'user-2';

const mockBack = jest.fn();
const mockCanGoBack = jest.fn(() => true);
const mockReplace = jest.fn();
const mockGetThread = jest.fn();
const mockSubscribeChat = jest.fn();
const mockGetSnapshot = jest.fn();
const mockSubscribeCall = jest.fn();
const mockStartOutgoingCall = jest.fn();
const mockSetMuted = jest.fn();
const mockSetSpeakerOn = jest.fn();
const mockSetVideoEnabled = jest.fn();
const mockSwitchCamera = jest.fn();
const mockHangUp = jest.fn();
const mockAcceptIncomingCall = jest.fn();
const mockRejectIncomingCall = jest.fn();

let mockConversationId: string | string[] | undefined = CONVERSATION_ID;
let mockCurrentUserId: string | undefined = CURRENT_USER_ID;
let mockChatListener: ((event: { conversationId?: string; type: string }) => void) | null = null;
let mockCallListener: ((snapshot: VoiceCallSnapshot) => void) | null = null;
let mockSnapshot: VoiceCallSnapshot;

jest.mock('expo-router', () => ({
  Stack: {
    Screen: () => null,
  },
  useLocalSearchParams: () => ({ conversationId: mockConversationId }),
  useRouter: () => ({
    back: mockBack,
    canGoBack: mockCanGoBack,
    replace: mockReplace,
  }),
}));

jest.mock('@react-navigation/native', () => ({
  useFocusEffect: (callback: () => void | (() => void)) => {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    const React = require('react');
    React.useEffect(() => callback(), [callback]);
  },
}));

jest.mock('@/services/chat', () => ({
  getChatRepository: () => ({
    getThread: mockGetThread,
    subscribe: mockSubscribeChat,
  }),
}));

jest.mock('@/services/calls', () => ({
  getCallService: () => ({
    acceptIncomingCall: mockAcceptIncomingCall,
    getSnapshot: mockGetSnapshot,
    hangUp: mockHangUp,
    rejectIncomingCall: mockRejectIncomingCall,
    setMuted: mockSetMuted,
    setSpeakerOn: mockSetSpeakerOn,
    setVideoEnabled: mockSetVideoEnabled,
    startOutgoingCall: mockStartOutgoingCall,
    subscribe: mockSubscribeCall,
    switchCamera: mockSwitchCamera,
  }),
}));

jest.mock('@/components/ui/screen-error-state', () => {
  const React = jest.requireActual('react') as typeof import('react');
  const { Pressable, Text, View } = jest.requireActual(
    'react-native',
  ) as typeof import('react-native');

  return {
    ScreenErrorState: ({
      actionLabel,
      actionTestID,
      message,
      onAction,
      onSecondaryAction,
      secondaryActionLabel,
      secondaryActionTestID,
      testID,
      title,
    }: {
      actionLabel?: string;
      actionTestID?: string;
      message: string;
      onAction?: () => void;
      onSecondaryAction?: () => void;
      secondaryActionLabel?: string;
      secondaryActionTestID?: string;
      testID?: string;
      title: string;
    }) => (
      <View testID={testID}>
        <Text>{title}</Text>
        <Text>{message}</Text>
        {actionLabel && onAction ? (
          <Pressable testID={actionTestID} onPress={onAction}>
            <Text>{actionLabel}</Text>
          </Pressable>
        ) : null}
        {secondaryActionLabel && onSecondaryAction ? (
          <Pressable testID={secondaryActionTestID} onPress={onSecondaryAction}>
            <Text>{secondaryActionLabel}</Text>
          </Pressable>
        ) : null}
      </View>
    ),
  };
});

jest.mock('@/store/hooks', () => ({
  useAppSelector: (selector: (state: { auth: { user: { id: string } | null } }) => unknown) =>
    selector({
      auth: {
        user: mockCurrentUserId
          ? {
              id: mockCurrentUserId,
            }
          : null,
      },
    }),
}));

function createThread(patch: Partial<ChatThread> = {}): ChatThread {
  return {
    conversation: {
      createdAt: '2026-04-20T10:00:00.000Z',
      id: CONVERSATION_ID,
      updatedAt: '2026-04-20T10:00:00.000Z',
      user1Id: CURRENT_USER_ID,
      user2Id: PARTICIPANT_ID,
    },
    hasMoreMessages: false,
    loadedMessageCount: 0,
    location: 'Downtown garage',
    messages: [],
    participant: {
      avatarColor: '#F3C5B1',
      avatarUrl: null,
      id: PARTICIPANT_ID,
      initials: 'SM',
      isOnline: true,
      name: 'Sarah Miller',
      photoId: null,
      shortName: 'Sarah M.',
    },
    unreadCount: 0,
    ...patch,
  };
}

function createSession(patch: Partial<VoiceCallSession> = {}): VoiceCallSession {
  return {
    audioOnly: true,
    cameraFacing: 'front',
    conversationId: CONVERSATION_ID,
    createdAt: '2026-04-20T10:00:00.000Z',
    direction: 'outgoing',
    id: 'call-1',
    isLocalVideoEnabled: false,
    isMuted: false,
    isRemoteVideoEnabled: false,
    isSpeakerOn: false,
    isVideoNegotiating: false,
    participantId: PARTICIPANT_ID,
    participantName: 'Sarah M.',
    startedAt: '2026-04-20T10:00:02.000Z',
    status: 'connected',
    ...patch,
  };
}

type RenderCallScreenOptions = {
  canGoBack?: boolean;
  conversationId?: string | string[] | undefined;
  currentUserId?: string | undefined;
  getThread?: () => Promise<ChatThread>;
  session?: VoiceCallSession | null;
  signalingState?: VoiceCallSnapshot['signalingState'];
};

function hasOption(options: RenderCallScreenOptions, key: keyof RenderCallScreenOptions) {
  return Object.prototype.hasOwnProperty.call(options, key);
}

function renderCallScreen(options: RenderCallScreenOptions = {}) {
  const session = hasOption(options, 'session') ? options.session : createSession();

  mockConversationId = hasOption(options, 'conversationId')
    ? options.conversationId
    : CONVERSATION_ID;
  mockCurrentUserId = hasOption(options, 'currentUserId') ? options.currentUserId : CURRENT_USER_ID;
  mockCanGoBack.mockReturnValue(options.canGoBack ?? true);
  mockSnapshot = {
    session: session ?? null,
    signalingState: options.signalingState ?? 'connected',
  };
  mockGetSnapshot.mockReturnValue(mockSnapshot);
  mockSubscribeCall.mockImplementation((listener: (snapshot: VoiceCallSnapshot) => void) => {
    mockCallListener = listener;
    listener(mockSnapshot);
    return jest.fn();
  });
  mockSubscribeChat.mockImplementation(
    (listener: (event: { conversationId?: string; type: string }) => void) => {
      mockChatListener = listener;
      return jest.fn();
    },
  );
  mockGetThread.mockImplementation(options.getThread ?? (() => Promise.resolve(createThread())));

  return render(<CallScreen />);
}

async function expectStatusText(text: string) {
  await waitFor(() => {
    expect(screen.getByText(text)).toBeTruthy();
  });
}

describe('CallScreen', () => {
  beforeEach(() => {
    cleanup();
    jest.useRealTimers();
    [
      mockAcceptIncomingCall,
      mockBack,
      mockCanGoBack,
      mockGetSnapshot,
      mockGetThread,
      mockHangUp,
      mockRejectIncomingCall,
      mockReplace,
      mockSetMuted,
      mockSetSpeakerOn,
      mockSetVideoEnabled,
      mockStartOutgoingCall,
      mockSubscribeCall,
      mockSubscribeChat,
      mockSwitchCamera,
    ].forEach((mockFn) => {
      mockFn.mockReset();
    });
    mockChatListener = null;
    mockCallListener = null;
    mockStartOutgoingCall.mockResolvedValue(createSession({ status: 'dialing' }));
    mockSetVideoEnabled.mockResolvedValue(createSession({ isLocalVideoEnabled: true }));
    mockHangUp.mockResolvedValue(undefined);
    mockAcceptIncomingCall.mockResolvedValue(createSession({ status: 'connected' }));
    mockRejectIncomingCall.mockResolvedValue(undefined);
  });

  afterEach(() => {
    cleanup();
    jest.useRealTimers();
  });

  it('controls an active audio call', async () => {
    const view = renderCallScreen({
      session: createSession({ startedAt: '2026-04-20T10:00:00.000Z' }),
    });

    expect(await screen.findByTestId('call-camera-toggle-button')).toBeTruthy();
    expect(screen.getByText('On call')).toBeTruthy();

    fireEvent.press(screen.getByTestId('call-mute-button'));
    fireEvent.press(screen.getByTestId('call-speaker-button'));
    fireEvent.press(screen.getByTestId('call-camera-toggle-button'));
    fireEvent.press(screen.getByTestId('call-hangup-button'));

    await waitFor(() => {
      expect(mockSetMuted).toHaveBeenCalledWith(true);
      expect(mockSetSpeakerOn).toHaveBeenCalledWith(true);
      expect(mockSetVideoEnabled).toHaveBeenCalledWith(true);
      expect(mockHangUp).toHaveBeenCalledTimes(1);
    });

    view.unmount();
  });

  it('renders active local-video controls and toggles enabled call settings off', async () => {
    const view = renderCallScreen({
      session: createSession({
        isLocalVideoEnabled: true,
        isMuted: true,
        isSpeakerOn: true,
        isVideoNegotiating: true,
        localStreamUrl: 'local-video-stream',
      }),
    });

    expect(await screen.findByTestId('call-local-video')).toBeTruthy();
    expect(screen.getByText('Unmute')).toBeTruthy();
    expect(screen.getByText('Video On')).toBeTruthy();
    expect(screen.getByText('Speaker On')).toBeTruthy();

    fireEvent.press(screen.getByTestId('call-mute-button'));
    fireEvent.press(screen.getByTestId('call-speaker-button'));
    fireEvent.press(screen.getByTestId('call-switch-camera-button'));

    expect(mockSetMuted).toHaveBeenCalledWith(false);
    expect(mockSetSpeakerOn).toHaveBeenCalledWith(false);
    expect(mockSwitchCamera).toHaveBeenCalledTimes(1);
    view.unmount();
  });

  it('renders remote video and overlays camera errors on the video status panel', async () => {
    mockSetVideoEnabled.mockRejectedValueOnce(new Error('Camera permission denied'));
    const view = renderCallScreen({
      session: createSession({
        isRemoteVideoEnabled: true,
        remoteStreamUrl: 'remote-video-stream',
      }),
    });

    expect(await screen.findByTestId('call-remote-video')).toBeTruthy();
    expect(screen.getByText('On call')).toBeTruthy();

    fireEvent.press(screen.getByTestId('call-camera-toggle-button'));

    await waitFor(() => {
      expect(screen.getByText('Camera permission denied')).toBeTruthy();
    });
    view.unmount();
  });

  it('starts an outgoing call when only a conversation thread is loaded', async () => {
    const view = renderCallScreen({ session: null });

    await expectStatusText('Preparing call...');
    expect(screen.getByText('Setting up a call with Sarah M.')).toBeTruthy();

    await waitFor(() => {
      expect(mockStartOutgoingCall).toHaveBeenCalledWith({
        conversationId: CONVERSATION_ID,
        participantId: PARTICIPANT_ID,
        participantName: 'Sarah M.',
      });
    });

    await act(async () => {
      mockChatListener?.({ conversationId: CONVERSATION_ID, type: 'message_created' });
    });

    await waitFor(() => {
      expect(mockGetThread.mock.calls.length).toBeGreaterThanOrEqual(2);
      expect(mockStartOutgoingCall).toHaveBeenCalledTimes(1);
    });

    fireEvent.press(screen.getByTestId('call-cancel-button'));

    await waitFor(() => {
      expect(mockHangUp).toHaveBeenCalledTimes(1);
    });
    view.unmount();
  });

  it('shows outgoing setup errors without leaving the call screen', async () => {
    mockStartOutgoingCall.mockRejectedValueOnce(new Error('Invite failed'));

    const view = renderCallScreen({ session: null });

    await waitFor(() => {
      expect(screen.getByText('Invite failed')).toBeTruthy();
    });
    view.unmount();
  });

  it('handles missing conversations and an empty navigation stack', async () => {
    const view = renderCallScreen({
      canGoBack: false,
      conversationId: undefined,
      currentUserId: undefined,
      session: null,
    });

    await waitFor(() => {
      expect(mockGetThread).not.toHaveBeenCalled();
      expect(screen.getByTestId('call-unavailable-state')).toBeTruthy();
    });

    expect(screen.queryByTestId('call-retry-button')).toBeNull();

    await act(async () => {
      mockChatListener?.({ conversationId: 'any-conversation', type: 'message_created' });
    });

    fireEvent.press(screen.getAllByTestId('call-back-button')[0]);

    expect(mockBack).not.toHaveBeenCalled();
    expect(mockReplace).not.toHaveBeenCalled();
    view.unmount();
  });

  it('retries thread load failures and replaces with chat when no back stack exists', async () => {
    const getThread = jest
      .fn()
      .mockRejectedValueOnce(new Error('Thread offline'))
      .mockResolvedValueOnce(createThread());

    const view = renderCallScreen({ canGoBack: false, getThread, session: null });

    await waitFor(() => {
      expect(screen.getByText('Thread offline')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('call-retry-button'));

    await waitFor(() => {
      expect(screen.getByText('Sarah M.')).toBeTruthy();
    });

    fireEvent.press(screen.getByTestId('call-back-button'));

    expect(mockReplace).toHaveBeenCalledWith({
      params: { conversationId: CONVERSATION_ID },
      pathname: '/chat/[conversationId]',
    });
    view.unmount();
  });

  it('reloads the thread for relevant chat repository events only', async () => {
    const view = renderCallScreen();

    await screen.findByTestId('call-camera-toggle-button');

    await act(async () => {
      mockChatListener?.({ conversationId: 'other-conversation', type: 'message_created' });
      mockChatListener?.({ type: 'message_created' });
      mockChatListener?.({ conversationId: CONVERSATION_ID, type: 'message_created' });
      mockChatListener?.({ conversationId: 'other-conversation', type: 'connection_changed' });
    });

    await waitFor(() => {
      expect(mockGetThread).toHaveBeenCalledTimes(4);
    });
    view.unmount();
  });

  it('hangs up before navigating back from an active call', async () => {
    const view = renderCallScreen();

    fireEvent.press(await screen.findByTestId('call-back-button'));

    await waitFor(() => {
      expect(mockHangUp).toHaveBeenCalledTimes(1);
      expect(mockBack).toHaveBeenCalledTimes(1);
    });
    view.unmount();
  });

  it('stays on the call screen when hanging up from back navigation fails', async () => {
    mockHangUp.mockRejectedValueOnce(new Error('Hangup failed'));
    const view = renderCallScreen();

    fireEvent.press(await screen.findByTestId('call-back-button'));

    await waitFor(() => {
      expect(screen.getByText('Hangup failed')).toBeTruthy();
    });
    expect(mockBack).not.toHaveBeenCalled();
    view.unmount();
  });

  it('answers incoming calls and surfaces accept errors', async () => {
    const view = renderCallScreen({
      session: createSession({
        direction: 'incoming',
        status: 'ringing',
      }),
    });

    expect(await screen.findByText('Incoming call')).toBeTruthy();
    expect(screen.getByText('Sarah M. is calling you')).toBeTruthy();

    fireEvent.press(screen.getByTestId('call-accept-button'));

    await waitFor(() => {
      expect(mockAcceptIncomingCall).toHaveBeenCalledTimes(1);
    });

    mockAcceptIncomingCall.mockRejectedValueOnce(new Error('Accept failed'));
    fireEvent.press(screen.getByTestId('call-accept-button'));

    await waitFor(() => {
      expect(screen.getByText('Accept failed')).toBeTruthy();
    });
    view.unmount();
  });

  it('declines incoming calls and navigates even when rejection fails', async () => {
    const view = renderCallScreen({
      session: createSession({
        direction: 'incoming',
        status: 'ringing',
      }),
    });

    fireEvent.press(await screen.findByTestId('call-decline-button'));

    await waitFor(() => {
      expect(mockRejectIncomingCall).toHaveBeenCalledTimes(1);
      expect(mockBack).toHaveBeenCalledTimes(1);
    });

    mockBack.mockClear();
    mockRejectIncomingCall.mockRejectedValueOnce(new Error('Reject failed'));
    fireEvent.press(screen.getByTestId('call-decline-button'));

    await waitFor(() => {
      expect(screen.getByText('Reject failed')).toBeTruthy();
      expect(mockBack).toHaveBeenCalledTimes(1);
    });
    view.unmount();
  });

  it('shows a hangup error from connected call controls', async () => {
    mockHangUp.mockRejectedValueOnce(new Error('Network hangup failed'));
    const view = renderCallScreen();

    fireEvent.press(await screen.findByTestId('call-hangup-button'));

    await waitFor(() => {
      expect(screen.getByText('Network hangup failed')).toBeTruthy();
    });
    view.unmount();
  });

  it.each([
    {
      detail: 'Connecting to Sarah M.',
      session: createSession({ status: 'dialing' }),
      title: 'Calling...',
    },
    {
      detail: "Sarah M.'s device is ringing",
      session: createSession({ direction: 'outgoing', status: 'ringing' }),
      title: 'Ringing...',
    },
    {
      detail: 'Signaling connecting. Negotiating audio',
      session: createSession({ status: 'connecting' }),
      signalingState: 'connecting' as const,
      title: 'Connecting...',
    },
    {
      detail: 'This runtime cannot place calls.',
      session: createSession({ status: 'preflight_blocked' }),
      title: 'Calling unavailable',
    },
    {
      detail: 'Signaling disconnected',
      session: createSession({ status: 'idle' }),
      signalingState: 'disconnected' as const,
      title: 'Preparing call...',
    },
  ])('renders $title status copy', async ({ detail, session, signalingState, title }) => {
    const view = renderCallScreen({ session, signalingState });

    await expectStatusText(title);
    expect(screen.getByText(detail)).toBeTruthy();

    view.unmount();
  });

  it('renders final call states and exits after the delay', async () => {
    const endedView = renderCallScreen({
      session: createSession({
        endedAt: '2026-04-20T10:03:05.000Z',
        reason: 'remote ended',
        status: 'ended',
      }),
    });

    await expectStatusText('Call ended');
    expect(screen.getByText('Reason: remote ended')).toBeTruthy();
    expect(screen.getByText('Closing call screen...')).toBeTruthy();

    await waitFor(
      () => {
        expect(mockBack).toHaveBeenCalledTimes(1);
      },
      { timeout: 2000 },
    );
    endedView.unmount();

    const failedView = renderCallScreen({
      session: createSession({
        errorMessage: 'Peer connection failed',
        status: 'failed',
      }),
    });

    await expectStatusText('Call failed');
    expect(screen.getByText('Peer connection failed')).toBeTruthy();
    failedView.unmount();

    const fallbackView = renderCallScreen({
      session: createSession({
        endedAt: '2026-04-20T10:00:00.000Z',
        startedAt: '2026-04-20T10:01:00.000Z',
        status: 'ended',
      }),
    });

    await expectStatusText('Call ended');
    expect(screen.getAllByText('Closing call screen...').length).toBeGreaterThan(0);
    fallbackView.unmount();

    const failedFallbackView = renderCallScreen({
      session: createSession({ errorMessage: undefined, status: 'failed' }),
    });

    await expectStatusText('Call failed');
    expect(screen.getAllByText('Closing call screen...').length).toBeGreaterThan(0);
    failedFallbackView.unmount();
  });

  it('shows the self-call authorization warning without starting a call', async () => {
    const view = renderCallScreen({
      currentUserId: PARTICIPANT_ID,
      session: null,
    });

    await waitFor(() => {
      expect(
        screen.getByText('Calling yourself is blocked by backend authorization.'),
      ).toBeTruthy();
    });

    expect(mockStartOutgoingCall).not.toHaveBeenCalled();
    view.unmount();
  });

  it('uses fallback avatar initials when thread initials are unavailable', async () => {
    const view = renderCallScreen({
      getThread: () =>
        Promise.resolve(
          createThread({
            participant: {
              ...createThread().participant,
              initials: undefined as unknown as string,
            },
          }),
        ),
      session: null,
    });

    await waitFor(() => {
      expect(screen.getByText('Sarah M.')).toBeTruthy();
    });
    view.unmount();
  });

  it('accepts call service subscription updates', async () => {
    const view = renderCallScreen({ session: createSession({ status: 'dialing' }) });

    await expectStatusText('Calling...');

    act(() => {
      mockCallListener?.({
        session: createSession({ status: 'connected' }),
        signalingState: 'connected',
      });
    });

    await expectStatusText('On call');
    view.unmount();
  });
});
