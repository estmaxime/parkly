import { waitFor } from '@testing-library/react-native';
import { NativeModules, Platform } from 'react-native';

import {
  buildCallSignalingUrl,
  buildIceServersUrl,
  getCallService,
  resetCallService,
  type VoiceCallClientSignal,
  type VoiceCallSession,
  type VoiceCallStatus,
} from '@/services/calls';
import { HttpCallService } from '@/services/calls/http-call-service';
import type { RootState } from '@/store/store';
import { logger } from '@/utils/logger';

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_URL: 'https://api.parkly.test',
  },
}));

jest.mock('expo-crypto', () => ({
  randomUUID: jest.fn(() => 'call-1'),
}));

const CURRENT_USER_ID = 'user-1';
const PARTICIPANT_ID = 'user-2';
const CONVERSATION_ID = 'conversation-1';
const mockStoreGetState = jest.fn();
const originalPlatformOS = Platform.OS;
let debugSpy: jest.SpyInstance;
let warnSpy: jest.SpyInstance;

type MockMediaStreamTrack = {
  enabled?: boolean;
  kind: 'audio' | 'video';
  release: jest.Mock;
  stop: jest.Mock;
};

type MockMediaStream = {
  getTracks: jest.Mock<MockMediaStreamTrack[]>;
  getVideoTracks: jest.Mock<MockMediaStreamTrack[]>;
  release: jest.Mock;
  toURL: jest.Mock<string>;
};

type MockPeerConnection = {
  addIceCandidate: jest.Mock;
  close: jest.Mock;
  connectionState: string;
  createAnswer: jest.Mock;
  createOffer: jest.Mock;
  emit: (type: string, event: unknown) => void;
  removeTrack: jest.Mock;
  setLocalDescription: jest.Mock;
  setRemoteDescription: jest.Mock;
  signalingState: string;
};

type PrivateCallService = {
  appStateStatus: string;
  applySpeakerPreference: (isSpeakerOn: boolean) => void;
  audioEventSubscriptions: { remove: () => void }[];
  cleanupPeerResources: () => Promise<void>;
  clearAudioEventSubscriptions: () => void;
  clearReconnectTimer: () => void;
  createLocalStream: () => Promise<unknown>;
  disableLocalVideo: () => Promise<void>;
  enableLocalVideo: () => Promise<void>;
  finishSession: (
    status: Extract<VoiceCallStatus, 'ended' | 'failed'>,
    errorMessage?: string,
    reason?: string,
  ) => Promise<void>;
  flushPendingRemoteCandidates: () => Promise<void>;
  ensureSocketConnected: () => Promise<void>;
  handleAppStateChange: (status: string) => void;
  handleAudioFocusChange: (event: unknown) => void;
  handleCallAnswered: (data: Record<string, unknown>) => Promise<void>;
  handleCallEnded: (data: Record<string, unknown>) => Promise<void>;
  handleCallError: (data: Record<string, unknown>) => Promise<void>;
  handleCallRejected: (data: Record<string, unknown>) => Promise<void>;
  handleCallRinging: (data: Record<string, unknown>) => void;
  handleIncomingCall: (data: Record<string, unknown>) => void;
  handleNoisyAudio: () => void;
  handleRemoteIceCandidate: (data: Record<string, unknown>) => Promise<void>;
  handleRenegotiationAnswer: (data: Record<string, unknown>) => Promise<void>;
  handleRenegotiationOffer: (data: Record<string, unknown>) => Promise<void>;
  handleSocketMessage: (rawData: unknown) => void;
  handleWiredHeadsetChange: () => void;
  hangUp: (reason?: string) => Promise<void>;
  isInCallAudioActive: boolean;
  localStream: unknown;
  localVideoSender: unknown;
  localVideoStream: unknown;
  patchSession: (patch: Partial<VoiceCallSession>) => void;
  peerConnection: unknown;
  pendingIncomingOffer: string | null;
  prepareForNewSession: () => Promise<void>;
  reconnectTimer: ReturnType<typeof setTimeout> | null;
  registerAudioEventSubscriptions: () => void;
  releaseStream: (stream: unknown) => void;
  replaceSession: (session: VoiceCallSession | null) => void;
  requireAccessToken: () => string;
  requireSession: () => VoiceCallSession;
  safeSendSignal: (
    signal: Extract<VoiceCallClientSignal, { type: 'call_reject' | 'call_hangup' }>,
  ) => Promise<void>;
  scheduleReconnect: () => void;
  sendSignal: (signal: VoiceCallClientSignal) => Promise<void>;
  sendRenegotiationOffer: (videoEnabled: boolean) => Promise<void>;
  startInCallAudio: () => void;
  stopInCallAudio: () => void;
  syncNativeMuteState: (isMuted: boolean) => void;
  websocket: Pick<WebSocket, 'close' | 'readyState' | 'send'> | null;
  websocketConnectPromise: Promise<void> | null;
};

jest.mock('@/store/store', () => ({
  store: {
    getState: () => mockStoreGetState(),
  },
}));

class MockWebSocket {
  static OPEN = 1;
  static CLOSED = 3;
  static instances: MockWebSocket[] = [];

  readyState = 0;
  onclose: ((event: unknown) => void) | null = null;
  onerror: ((event: unknown) => void) | null = null;
  onmessage: ((event: { data: string }) => void) | null = null;
  onopen: (() => void) | null = null;

  close = jest.fn(() => {
    this.readyState = MockWebSocket.CLOSED;
  });
  send = jest.fn();

  constructor() {
    MockWebSocket.instances.push(this);

    Promise.resolve().then(() => {
      this.readyState = MockWebSocket.OPEN;
      this.onopen?.();
    });
  }
}

function createState(): RootState {
  return {
    api: {} as RootState['api'],
    auth: {
      _persist: {
        rehydrated: true,
        version: -1,
      },
      accessToken: 'access-token',
      error: null,
      isHydrated: true,
      refreshToken: 'refresh-token',
      status: 'authenticated',
      user: {
        email: 'user@parkly.app',
        firstname: 'Test',
        id: CURRENT_USER_ID,
        lastname: 'User',
        role: 'normal_user',
      },
      profileModePreferences: {},
    },
    bookingReviews: {
      _persist: {
        rehydrated: true,
        version: -1,
      },
      reviewedBookingIdsByUser: {},
    },
    theme: {
      _persist: {
        rehydrated: true,
        version: -1,
      },
      appearancePreference: 'dark',
      hasCustomAppearancePreference: false,
    },
  };
}

function createUnauthenticatedState(): RootState {
  return {
    ...createState(),
    auth: {
      ...createState().auth,
      accessToken: null,
      user: null,
    },
  };
}

function createSession(
  overrides: Partial<NonNullable<ReturnType<HttpCallService['getSnapshot']>['session']>> = {},
) {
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
    status: 'dialing',
    ...overrides,
  } as NonNullable<ReturnType<HttpCallService['getSnapshot']>['session']>;
}

function asPrivate(service: HttpCallService) {
  return service as unknown as PrivateCallService;
}

function latestWebSocket() {
  return MockWebSocket.instances[MockWebSocket.instances.length - 1];
}

function latestPeerConnection() {
  const webRtcMock = jest.requireMock('react-native-webrtc').__mockWebRtc as {
    MockRTCPeerConnection: {
      instances: MockPeerConnection[];
    };
  };
  return webRtcMock.MockRTCPeerConnection.instances[
    webRtcMock.MockRTCPeerConnection.instances.length - 1
  ];
}

function mediaStream(tracks: MockMediaStreamTrack[] = []) {
  const webRtcMock = jest.requireMock('react-native-webrtc').__mockWebRtc as {
    MockMediaStream: new (tracks: MockMediaStreamTrack[]) => MockMediaStream;
  };
  return new webRtcMock.MockMediaStream(tracks);
}

function mediaTrack(kind: 'audio' | 'video') {
  const webRtcMock = jest.requireMock('react-native-webrtc').__mockWebRtc as {
    MockMediaStreamTrack: new (kind: 'audio' | 'video') => MockMediaStreamTrack;
  };
  return new webRtcMock.MockMediaStreamTrack(kind);
}

function emitSignal(websocket: MockWebSocket, type: string, data: Record<string, unknown>): void {
  websocket.onmessage?.({
    data: JSON.stringify({ data, type }),
  });
}

function mockPlatformOS(os: typeof Platform.OS) {
  Object.defineProperty(Platform, 'OS', {
    configurable: true,
    get: () => os,
  });
}

async function flushMicrotasks() {
  await Promise.resolve();
  await Promise.resolve();
  await Promise.resolve();
}

async function connectOutgoingCall(service: HttpCallService) {
  const session = await service.startOutgoingCall({
    conversationId: CONVERSATION_ID,
    participantId: PARTICIPANT_ID,
    participantName: 'Sarah M.',
  });

  const websocket = MockWebSocket.instances[MockWebSocket.instances.length - 1];
  websocket.onmessage?.({
    data: JSON.stringify({
      data: {
        answered_at: '2026-04-20T10:00:02.000Z',
        call_id: session.id,
        callee_id: PARTICIPANT_ID,
        conversation_id: CONVERSATION_ID,
        sdp_answer: 'initial-answer-sdp',
      },
      type: 'call_answered',
    }),
  });
  await flushMicrotasks();

  const webRtcMock = jest.requireMock('react-native-webrtc').__mockWebRtc as {
    MockRTCPeerConnection: {
      instances: {
        connectionState: string;
        emit: (type: string, event: unknown) => void;
      }[];
    };
  };
  const peerConnection =
    webRtcMock.MockRTCPeerConnection.instances[
      webRtcMock.MockRTCPeerConnection.instances.length - 1
    ];
  peerConnection.connectionState = 'connected';
  peerConnection.emit('connectionstatechange', {});

  return { session: service.getSnapshot().session, websocket };
}

beforeAll(() => {
  Object.assign(global, {
    WebSocket: MockWebSocket,
  });
});

beforeEach(() => {
  jest.useRealTimers();
  debugSpy = jest.spyOn(logger, 'debug').mockImplementation(() => undefined);
  warnSpy = jest.spyOn(logger, 'warn').mockImplementation(() => undefined);
  mockStoreGetState.mockImplementation(createState);
  (NativeModules as { InCallManager?: unknown }).InCallManager = {};
  Object.defineProperty(Platform, 'OS', {
    configurable: true,
    get: () => originalPlatformOS,
  });
  MockWebSocket.instances = [];
  Object.assign(global, {
    fetch: jest.fn(async () => ({
      json: jest.fn(async () => ({
        attached: [{ urls: ['stun:stun.parkly.test:19302'] }],
      })),
      ok: true,
    })),
  });

  jest.requireMock('react-native-webrtc').__mockWebRtc.reset();
});

afterEach(() => {
  debugSpy.mockRestore();
  warnSpy.mockRestore();
  Object.defineProperty(Platform, 'OS', {
    configurable: true,
    get: () => originalPlatformOS,
  });
  resetCallService();
});

describe('call service urls', () => {
  it('builds the authenticated WebSocket signaling url', () => {
    expect(buildCallSignalingUrl('token-123')).toBe(
      'wss://api.parkly.test/api/calls/ws?token=token-123',
    );
  });

  it('builds the ICE server endpoint url', () => {
    expect(buildIceServersUrl()).toBe('https://api.parkly.test/api/calls/ice-servers');
  });

  it('creates and resets the singleton call service', () => {
    const first = getCallService();
    const second = getCallService();

    expect(first).toBe(second);
    expect(first).toBeInstanceOf(HttpCallService);

    resetCallService();
    const third = getCallService();
    expect(third).not.toBe(first);

    resetCallService();
  });
});

describe('HttpCallService video renegotiation', () => {
  it('sends a renegotiation offer when local video is enabled', async () => {
    const service = new HttpCallService(createState);
    const { websocket } = await connectOutgoingCall(service);

    await service.setVideoEnabled(true);

    const payload = JSON.parse(
      websocket.send.mock.calls[websocket.send.mock.calls.length - 1][0] as string,
    );

    expect(payload).toMatchObject({
      call_id: service.getSnapshot().session?.id,
      sdp_offer: 'mock-offer-2',
      type: 'call_renegotiate_offer',
      video_enabled: true,
    });
    expect(service.getSnapshot().session?.isLocalVideoEnabled).toBe(true);

    service.dispose();
  });

  it('answers a remote renegotiation offer and marks remote video as enabled', async () => {
    const service = new HttpCallService(createState);
    const { session, websocket } = await connectOutgoingCall(service);

    websocket.onmessage?.({
      data: JSON.stringify({
        data: {
          call_id: session?.id,
          conversation_id: CONVERSATION_ID,
          created_at: '2026-04-20T10:00:04.000Z',
          sdp_offer: 'remote-video-offer-sdp',
          sender_id: PARTICIPANT_ID,
          video_enabled: true,
        },
        type: 'call_renegotiate_offer',
      }),
    });

    await waitFor(() => {
      expect(
        websocket.send.mock.calls.some(([rawPayload]) => {
          const payload = JSON.parse(rawPayload as string);
          return (
            payload.type === 'call_renegotiate_answer' &&
            payload.call_id === session?.id &&
            payload.sdp_answer === 'mock-answer-1' &&
            payload.video_enabled === false
          );
        }),
      ).toBe(true);
    });
    expect(service.getSnapshot().session?.isRemoteVideoEnabled).toBe(true);

    service.dispose();
  });
});

describe('HttpCallService lifecycle and signaling', () => {
  it('subscribes to snapshots, connects when authenticated, and disconnects when idle', async () => {
    const service = new HttpCallService(createState);
    const listener = jest.fn();

    const unsubscribe = service.subscribe(listener);
    await flushMicrotasks();

    expect(listener).toHaveBeenCalledWith({
      session: null,
      signalingState: 'disconnected',
    });
    expect(listener).toHaveBeenCalledWith({
      session: null,
      signalingState: 'connecting',
    });
    expect(listener).toHaveBeenCalledWith({
      session: null,
      signalingState: 'connected',
    });

    unsubscribe();
    expect(latestWebSocket().close).toHaveBeenCalled();

    service.dispose();
  });

  it('does not connect on subscribe without an access token', () => {
    const service = new HttpCallService(createUnauthenticatedState);
    const unsubscribe = service.subscribe(jest.fn());

    expect(MockWebSocket.instances).toHaveLength(0);
    unsubscribe();
    service.dispose();
  });

  it('validates outgoing call preconditions', async () => {
    const missingUserService = new HttpCallService(createUnauthenticatedState);
    await expect(
      missingUserService.startOutgoingCall({
        conversationId: CONVERSATION_ID,
        participantId: PARTICIPANT_ID,
        participantName: 'Sarah M.',
      }),
    ).rejects.toThrow('missing authenticated user');

    const service = new HttpCallService(createState);
    await expect(
      service.startOutgoingCall({
        conversationId: CONVERSATION_ID,
        participantId: CURRENT_USER_ID,
        participantName: 'Me',
      }),
    ).rejects.toThrow('Calling yourself is not allowed');

    asPrivate(service).replaceSession(createSession({ conversationId: CONVERSATION_ID }));
    await expect(
      service.startOutgoingCall({
        conversationId: CONVERSATION_ID,
        participantId: PARTICIPANT_ID,
        participantName: 'Sarah M.',
      }),
    ).resolves.toMatchObject({ id: 'call-1' });

    await expect(
      service.startOutgoingCall({
        conversationId: 'conversation-2',
        participantId: PARTICIPANT_ID,
        participantName: 'Sarah M.',
      }),
    ).rejects.toThrow('Another call is already active');

    service.dispose();
  });

  it('starts an outgoing call, sends ICE candidates, receives media, and hangs up', async () => {
    const service = new HttpCallService(createState);
    const session = await service.startOutgoingCall({
      conversationId: CONVERSATION_ID,
      participantId: PARTICIPANT_ID,
      participantName: 'Sarah M.',
    });
    const websocket = latestWebSocket();
    const peerConnection = latestPeerConnection();

    expect(JSON.parse(websocket.send.mock.calls[0][0] as string)).toMatchObject({
      audio_only: true,
      call_id: session.id,
      type: 'call_invite',
    });

    peerConnection.emit('icecandidate', { candidate: null });
    peerConnection.emit('icecandidate', {
      candidate: {
        candidate: 'candidate-1',
      },
    });
    await flushMicrotasks();
    expect(JSON.parse(websocket.send.mock.calls[1][0] as string)).toMatchObject({
      candidate: {
        candidate: 'candidate-1',
        sdpMLineIndex: null,
        sdpMid: null,
      },
      type: 'ice_candidate',
    });

    peerConnection.emit('track', { streams: [] });
    peerConnection.emit('track', {
      streams: [mediaStream()],
      track: mediaTrack('audio'),
    });
    expect(service.getSnapshot().session?.remoteStreamUrl).toBeTruthy();

    peerConnection.emit('track', {
      streams: [mediaStream()],
      track: mediaTrack('video'),
    });
    expect(service.getSnapshot().session?.isRemoteVideoEnabled).toBe(true);

    peerConnection.connectionState = 'connecting';
    peerConnection.emit('connectionstatechange', {});
    expect(service.getSnapshot().session?.status).toBe('connecting');

    peerConnection.connectionState = 'connected';
    peerConnection.emit('connectionstatechange', {});
    expect(service.getSnapshot().session?.status).toBe('connected');
    expect(service.getSnapshot().session?.startedAt).toBeTruthy();

    service.setMuted(true);
    service.setSpeakerOn(true);
    expect(service.getSnapshot().session).toMatchObject({
      isMuted: true,
      isSpeakerOn: true,
    });

    await service.hangUp();
    expect(JSON.parse(websocket.send.mock.calls[websocket.send.mock.calls.length - 1][0])).toEqual({
      call_id: session.id,
      reason: 'completed',
      type: 'call_hangup',
    });
    expect(service.getSnapshot().session?.status).toBe('ended');

    service.dispose();
  });

  it('cancels unconnected outgoing calls through call_reject', async () => {
    const service = new HttpCallService(createState);
    const session = await service.startOutgoingCall({
      conversationId: CONVERSATION_ID,
      participantId: PARTICIPANT_ID,
      participantName: 'Sarah M.',
    });
    const websocket = latestWebSocket();

    await service.hangUp();

    expect(JSON.parse(websocket.send.mock.calls[websocket.send.mock.calls.length - 1][0])).toEqual({
      call_id: session.id,
      reason: 'cancelled',
      type: 'call_reject',
    });
    service.dispose();
  });

  it('handles incoming call accept, reject, and queued remote ICE candidates', async () => {
    const service = new HttpCallService(createState);
    service.subscribe(jest.fn());
    await flushMicrotasks();
    const websocket = latestWebSocket();

    emitSignal(websocket, 'incoming_call', {
      call_id: 'incoming-1',
      caller_id: PARTICIPANT_ID,
      conversation_id: CONVERSATION_ID,
      sdp_offer: 'incoming-offer',
    });
    await flushMicrotasks();

    expect(service.getSnapshot().session).toMatchObject({
      direction: 'incoming',
      participantName: 'Incoming caller',
      status: 'ringing',
    });

    emitSignal(websocket, 'ice_candidate', {
      call_id: 'incoming-1',
      candidate: { candidate: 'candidate-before-answer', sdpMLineIndex: 0, sdpMid: '0' },
    });
    await flushMicrotasks();

    await service.acceptIncomingCall();
    const peerConnection = latestPeerConnection();
    expect(peerConnection.addIceCandidate).toHaveBeenCalledTimes(1);
    expect(JSON.parse(websocket.send.mock.calls[websocket.send.mock.calls.length - 1][0])).toEqual({
      call_id: 'incoming-1',
      sdp_answer: 'mock-answer-1',
      type: 'call_answer',
    });

    await service.rejectIncomingCall('declined');
    expect(service.getSnapshot().session?.reason).toBe('declined');

    service.dispose();
  });

  it('ignores malformed or conflicting incoming and signaling events', async () => {
    const service = new HttpCallService(createState);
    service.subscribe(jest.fn());
    await flushMicrotasks();
    const websocket = latestWebSocket();

    websocket.onmessage?.({ data: '{bad json' });
    websocket.onmessage?.({ data: JSON.stringify({ data: {}, type: '' }) });
    websocket.onmessage?.({ data: JSON.stringify({ data: {}, type: 'unknown_type' }) });
    emitSignal(websocket, 'incoming_call', {
      call_id: 'incoming-1',
      conversation_id: CONVERSATION_ID,
    });
    await flushMicrotasks();
    expect(service.getSnapshot().session).toBeNull();

    asPrivate(service).replaceSession(createSession({ id: 'busy-call' }));
    emitSignal(websocket, 'incoming_call', {
      call_id: 'incoming-2',
      caller_id: PARTICIPANT_ID,
      conversation_id: CONVERSATION_ID,
      sdp_offer: 'offer',
    });
    await flushMicrotasks();
    expect(service.getSnapshot().session?.id).toBe('busy-call');

    emitSignal(websocket, 'call_ringing', { call_id: 'other-call' });
    expect(service.getSnapshot().session?.status).toBe('dialing');
    emitSignal(websocket, 'call_ringing', { call_id: 'busy-call' });
    expect(service.getSnapshot().session?.status).toBe('ringing');

    service.dispose();
  });

  it('handles answered, rejected, ended, error, and remote ICE signaling events', async () => {
    const service = new HttpCallService(createState);
    const { session, websocket } = await connectOutgoingCall(service);
    const peerConnection = latestPeerConnection();

    emitSignal(websocket, 'ice_candidate', {
      call_id: session?.id,
      candidate: { candidate: 'candidate-after-answer' },
    });
    await flushMicrotasks();
    expect(peerConnection.addIceCandidate).toHaveBeenCalledTimes(1);

    emitSignal(websocket, 'call_renegotiate_answer', {
      call_id: session?.id,
      sdp_answer: 'video-answer',
      sender_id: PARTICIPANT_ID,
      video_enabled: true,
    });
    await flushMicrotasks();
    expect(service.getSnapshot().session).toMatchObject({
      isRemoteVideoEnabled: true,
      status: 'connected',
    });

    emitSignal(websocket, 'call_rejected', {
      call_id: session?.id,
      reason: 'declined',
    });
    await flushMicrotasks();
    expect(service.getSnapshot().session).toMatchObject({
      reason: 'declined',
      status: 'ended',
    });

    asPrivate(service).replaceSession(createSession({ id: 'call-error' }));
    emitSignal(websocket, 'call_error', {
      call_id: 'call-error',
      code: 'setup_failed',
      message: 'Setup failed',
    });
    await flushMicrotasks();
    expect(service.getSnapshot().session).toMatchObject({
      errorMessage: 'Setup failed',
      reason: 'setup_failed',
      status: 'failed',
    });

    asPrivate(service).replaceSession(createSession({ id: 'call-ended' }));
    emitSignal(websocket, 'call_ended', {
      call_id: 'call-ended',
    });
    await flushMicrotasks();
    expect(service.getSnapshot().session).toMatchObject({
      reason: 'completed',
      status: 'ended',
    });

    service.dispose();
  });

  it('handles socket connection failures, closure, and reconnect scheduling', async () => {
    jest.useFakeTimers();
    const service = new HttpCallService(createState);
    const listener = jest.fn();
    service.subscribe(listener);
    const websocket = latestWebSocket();

    websocket.onerror?.({});
    await flushMicrotasks();
    expect(listener).toHaveBeenCalledWith({
      session: null,
      signalingState: 'disconnected',
    });

    asPrivate(service).replaceSession(createSession({ status: 'connected' }));
    websocket.onclose?.({});
    await flushMicrotasks();
    expect(service.getSnapshot().session?.status).toBe('failed');

    await jest.runOnlyPendingTimersAsync();
    expect(MockWebSocket.instances.length).toBeGreaterThan(1);

    latestWebSocket().onerror?.({});
    asPrivate(service).websocket = null;
    latestWebSocket().onclose?.({});

    service.dispose();
    jest.useRealTimers();
  });

  it('waits longer when the server drops each new connection, and starts over once one lasted', async () => {
    jest.useFakeTimers();
    const random = jest.spyOn(Math, 'random').mockReturnValue(1);
    const service = new HttpCallService(createState);
    service.subscribe(jest.fn());
    await jest.advanceTimersByTimeAsync(0);
    const count = () => MockWebSocket.instances.length;
    const first = count();

    latestWebSocket().onclose?.({});
    await jest.advanceTimersByTimeAsync(2_000);
    expect(count()).toBe(first + 1);

    latestWebSocket().onclose?.({});
    await jest.advanceTimersByTimeAsync(3_999);
    expect(count()).toBe(first + 1);
    await jest.advanceTimersByTimeAsync(1);
    expect(count()).toBe(first + 2);

    await jest.advanceTimersByTimeAsync(10_000);
    latestWebSocket().onclose?.({});
    await jest.advanceTimersByTimeAsync(2_000);
    expect(count()).toBe(first + 3);

    random.mockRestore();
    service.dispose();
    jest.useRealTimers();
  });

  it('surfaces fetch, media, and socket send failures while starting calls', async () => {
    const service = new HttpCallService(createState);
    (global.fetch as jest.Mock).mockResolvedValueOnce({
      json: jest.fn(async () => ({ message: 'No ICE' })),
      ok: false,
    });

    await expect(
      service.startOutgoingCall({
        conversationId: CONVERSATION_ID,
        participantId: PARTICIPANT_ID,
        participantName: 'Sarah M.',
      }),
    ).rejects.toThrow('No ICE');
    expect(service.getSnapshot().session).toMatchObject({
      reason: 'start_failed',
      status: 'failed',
    });

    service.dispose();

    const sendFailureService = new HttpCallService(createState);
    asPrivate(sendFailureService).websocket = {
      close: jest.fn(),
      readyState: MockWebSocket.CLOSED,
      send: jest.fn(),
    };
    asPrivate(sendFailureService).websocketConnectPromise = Promise.resolve();
    await expect(
      asPrivate(sendFailureService).sendSignal({
        call_id: 'call-1',
        reason: 'completed',
        type: 'call_hangup',
      }),
    ).rejects.toThrow('Call signaling socket is unavailable');
    sendFailureService.dispose();
  });

  it('validates video updates and recovers from failed renegotiation', async () => {
    const service = new HttpCallService(createState);
    await service.startOutgoingCall({
      conversationId: CONVERSATION_ID,
      participantId: PARTICIPANT_ID,
      participantName: 'Sarah M.',
    });
    await expect(service.setVideoEnabled(true)).rejects.toThrow(
      'Video can be changed after the call connects',
    );

    latestPeerConnection().connectionState = 'connected';
    latestPeerConnection().emit('connectionstatechange', {});
    const connected = service.getSnapshot().session;
    await expect(service.setVideoEnabled(false)).resolves.toEqual(connected);

    asPrivate(service).patchSession({ isVideoNegotiating: true });
    await expect(service.setVideoEnabled(true)).rejects.toThrow('Video is already updating');
    asPrivate(service).patchSession({ isVideoNegotiating: false });

    const peerConnection = latestPeerConnection();
    peerConnection.createOffer.mockRejectedValueOnce(new Error('offer failed'));
    await expect(service.setVideoEnabled(true)).rejects.toThrow('offer failed');
    expect(service.getSnapshot().session).toMatchObject({
      errorMessage: 'offer failed',
      isLocalVideoEnabled: false,
      isVideoNegotiating: false,
    });

    asPrivate(service).patchSession({
      errorMessage: undefined,
      isLocalVideoEnabled: true,
      isVideoNegotiating: false,
      status: 'connected',
    });
    peerConnection.createOffer.mockRejectedValueOnce(new Error('disable failed'));
    await expect(service.setVideoEnabled(false)).rejects.toThrow('disable failed');
    expect(service.getSnapshot().session).toMatchObject({
      errorMessage: 'disable failed',
      isVideoNegotiating: false,
    });

    service.dispose();
  });

  it('switches and disables local video', async () => {
    const service = new HttpCallService(createState);
    const { websocket } = await connectOutgoingCall(service);

    service.switchCamera();
    await service.setVideoEnabled(true);
    expect(service.getSnapshot().session?.cameraFacing).toBe('front');

    emitSignal(websocket, 'call_renegotiate_answer', {
      call_id: service.getSnapshot().session?.id,
      sdp_answer: 'video-enabled-answer',
      sender_id: PARTICIPANT_ID,
      video_enabled: false,
    });
    await flushMicrotasks();

    service.switchCamera();
    expect(service.getSnapshot().session?.cameraFacing).toBe('back');
    asPrivate(service).patchSession({ cameraFacing: 'back' });
    service.switchCamera();
    expect(service.getSnapshot().session?.cameraFacing).toBe('front');

    await service.setVideoEnabled(false);
    expect(JSON.parse(websocket.send.mock.calls[websocket.send.mock.calls.length - 1][0])).toEqual({
      call_id: service.getSnapshot().session?.id,
      sdp_offer: 'mock-offer-3',
      type: 'call_renegotiate_offer',
      video_enabled: false,
    });
    expect(service.getSnapshot().session?.isLocalVideoEnabled).toBe(false);

    service.dispose();
  });

  it('handles renegotiation offer collisions and failures', async () => {
    const service = new HttpCallService(createState);
    const { session, websocket } = await connectOutgoingCall(service);
    const peerConnection = latestPeerConnection();

    peerConnection.signalingState = 'have-local-offer';
    emitSignal(websocket, 'call_renegotiate_offer', {
      call_id: session?.id,
      sdp_offer: 'colliding-offer',
      sender_id: PARTICIPANT_ID,
      video_enabled: true,
    });
    await flushMicrotasks();
    expect(
      websocket.send.mock.calls.some(([payload]) =>
        (payload as string).includes('call_renegotiate_answer'),
      ),
    ).toBe(false);

    asPrivate(service).replaceSession(
      createSession({ direction: 'incoming', id: session?.id, status: 'connected' }),
    );
    peerConnection.signalingState = 'have-local-offer';
    emitSignal(websocket, 'call_renegotiate_offer', {
      call_id: session?.id,
      sdp_offer: 'polite-colliding-offer',
      sender_id: PARTICIPANT_ID,
      video_enabled: false,
    });
    await waitFor(() => {
      expect(peerConnection.setLocalDescription).toHaveBeenCalledWith({
        sdp: '',
        type: 'rollback',
      });
    });

    peerConnection.createAnswer.mockRejectedValueOnce(new Error('answer failed'));
    emitSignal(websocket, 'call_renegotiate_offer', {
      call_id: session?.id,
      sdp_offer: 'bad-offer',
      sender_id: PARTICIPANT_ID,
      video_enabled: true,
    });
    await flushMicrotasks();
    expect(service.getSnapshot().session).toMatchObject({
      errorMessage: 'answer failed',
      isVideoNegotiating: false,
    });

    peerConnection.setRemoteDescription.mockRejectedValueOnce(new Error('remote answer failed'));
    emitSignal(websocket, 'call_renegotiate_answer', {
      call_id: session?.id,
      sdp_answer: 'bad-answer',
      sender_id: PARTICIPANT_ID,
      video_enabled: true,
    });
    await flushMicrotasks();
    expect(service.getSnapshot().session?.errorMessage).toBe('remote answer failed');

    service.dispose();
  });

  it('terminates calls on app background and audio interruptions', async () => {
    const service = new HttpCallService(createState);
    await connectOutgoingCall(service);

    asPrivate(service).appStateStatus = 'active';
    asPrivate(service).handleAppStateChange('background');
    await flushMicrotasks();
    expect(service.getSnapshot().session).toMatchObject({
      reason: 'backgrounded',
      status: 'ended',
    });

    asPrivate(service).replaceSession(createSession({ status: 'connected' }));
    asPrivate(service).handleAudioFocusChange({ eventText: 'AUDIOFOCUS_LOSS' });
    await waitFor(() => {
      expect(service.getSnapshot().session).toMatchObject({
        reason: 'interrupted',
        status: 'ended',
      });
    });

    asPrivate(service).replaceSession(createSession({ status: 'connected' }));
    asPrivate(service).handleAudioFocusChange({ eventText: 'AUDIOFOCUS_UNKNOWN' });
    asPrivate(service).handleAudioFocusChange({ eventText: 'AUDIOFOCUS_GAIN' });
    asPrivate(service).handleWiredHeadsetChange();
    asPrivate(service).handleNoisyAudio();

    service.dispose();
  });

  it('supports Android audio routing calls', async () => {
    mockPlatformOS('android');
    const inCallManager = jest.requireMock('react-native-incall-manager').default as {
      setForceSpeakerphoneOn: jest.Mock;
      setMicrophoneMute: jest.Mock;
      setSpeakerphoneOn: jest.Mock;
    };
    const service = new HttpCallService(createState);

    await service.startOutgoingCall({
      conversationId: CONVERSATION_ID,
      participantId: PARTICIPANT_ID,
      participantName: 'Sarah M.',
    });
    service.setMuted(true);
    service.setSpeakerOn(true);

    expect(inCallManager.setMicrophoneMute).toHaveBeenCalledWith(true);
    expect(inCallManager.setSpeakerphoneOn).toHaveBeenCalledWith(true);
    expect(inCallManager.setForceSpeakerphoneOn).toHaveBeenCalledWith(true);

    service.dispose();
  });

  it('rejects native call setup on web', async () => {
    mockPlatformOS('web');
    const service = new HttpCallService(createState);

    await expect(
      service.startOutgoingCall({
        conversationId: CONVERSATION_ID,
        participantId: PARTICIPANT_ID,
        participantName: 'Sarah M.',
      }),
    ).rejects.toThrow('Voice calling is unavailable on web');

    asPrivate(service).replaceSession(createSession());
    await expect(asPrivate(service).createLocalStream()).rejects.toThrow(
      'Voice calling is unavailable on web',
    );

    service.dispose();
  });

  it('covers defensive private branches for inactive or failing media state', async () => {
    const webRtcMock = jest.requireMock('react-native-webrtc').__mockWebRtc as {
      MockRTCPeerConnection: new () => MockPeerConnection;
      mediaDevices: { getUserMedia: jest.Mock };
    };
    const service = new HttpCallService(createState);

    expect(() => asPrivate(service).requireSession()).toThrow('There is no active call');
    expect(() => asPrivate(service).startInCallAudio()).not.toThrow();
    const streamWithoutSessionService = new HttpCallService(createState);
    await asPrivate(streamWithoutSessionService).createLocalStream();
    streamWithoutSessionService.dispose();
    const unauthenticatedService = new HttpCallService(createUnauthenticatedState);
    expect(() => asPrivate(unauthenticatedService).requireAccessToken()).toThrow(
      'missing access token',
    );
    unauthenticatedService.dispose();
    expect(() => asPrivate(service).patchSession({ isMuted: true })).not.toThrow();
    asPrivate(service).replaceSession(createSession({ direction: 'outgoing', status: 'ringing' }));
    await expect(service.acceptIncomingCall()).rejects.toThrow(
      'There is no incoming call waiting to be answered',
    );
    await expect(service.rejectIncomingCall()).resolves.toBeUndefined();
    expect(service.getSnapshot().session?.reason).toBe('declined');

    asPrivate(service).reconnectTimer = setTimeout(() => undefined, 1000);
    asPrivate(service).clearReconnectTimer();
    expect(asPrivate(service).reconnectTimer).toBeNull();

    asPrivate(service).replaceSession(createSession({ status: 'ended' }));
    await asPrivate(service).prepareForNewSession();
    expect(service.getSnapshot().session).toBeNull();

    await expect(asPrivate(service).finishSession('failed')).resolves.toBeUndefined();
    await expect(asPrivate(service).flushPendingRemoteCandidates()).resolves.toBeUndefined();
    await expect(asPrivate(service).enableLocalVideo()).rejects.toThrow(
      'Call media connection is unavailable',
    );
    await expect(asPrivate(service).disableLocalVideo()).resolves.toBeUndefined();
    await expect(asPrivate(service).sendRenegotiationOffer(true)).rejects.toThrow(
      'Call media connection is unavailable',
    );

    asPrivate(service).replaceSession(createSession());
    await asPrivate(service).createLocalStream();
    await expect(asPrivate(service).createLocalStream()).resolves.toBe(
      asPrivate(service).localStream,
    );

    asPrivate(service).peerConnection = new webRtcMock.MockRTCPeerConnection();
    webRtcMock.mediaDevices.getUserMedia.mockResolvedValueOnce(mediaStream([]));
    await expect(asPrivate(service).enableLocalVideo()).rejects.toThrow(
      'Camera did not provide a video track',
    );

    const localVideoStream = mediaStream([mediaTrack('video')]);
    const localVideoSender = { track: mediaTrack('video') };
    const peerConnection = new webRtcMock.MockRTCPeerConnection();
    peerConnection.removeTrack.mockImplementationOnce(() => {
      throw new Error('remove failed');
    });
    asPrivate(service).peerConnection = peerConnection;
    asPrivate(service).localVideoSender = localVideoSender;
    asPrivate(service).localVideoStream = localVideoStream;
    await asPrivate(service).enableLocalVideo();
    expect(service.getSnapshot().session?.isLocalVideoEnabled).toBe(true);

    await asPrivate(service).disableLocalVideo();
    expect(asPrivate(service).localVideoStream).toBeNull();

    peerConnection.close.mockImplementationOnce(() => {
      throw new Error('close failed');
    });
    asPrivate(service).peerConnection = peerConnection;
    await asPrivate(service).cleanupPeerResources();

    const throwingTrack = {
      release: jest.fn(() => {
        throw new Error('release track failed');
      }),
      stop: jest.fn(() => {
        throw new Error('stop track failed');
      }),
    };
    const throwingStream = {
      getTracks: jest.fn(() => [throwingTrack]),
      release: jest.fn(() => {
        throw new Error('release stream failed');
      }),
    };
    asPrivate(service).releaseStream(throwingStream);

    expect(() => asPrivate(service).startInCallAudio()).not.toThrow();
    const inCallManager = jest.requireMock('react-native-incall-manager').default as {
      setForceSpeakerphoneOn: jest.Mock;
      setMicrophoneMute: jest.Mock;
      start: jest.Mock;
      stop: jest.Mock;
    };
    asPrivate(service).replaceSession(createSession());
    asPrivate(service).isInCallAudioActive = false;
    inCallManager.start.mockImplementationOnce(() => {
      throw new Error('start failed');
    });
    expect(() => asPrivate(service).startInCallAudio()).toThrow('start failed');
    inCallManager.start.mockReset();

    asPrivate(service).isInCallAudioActive = true;
    expect(() => asPrivate(service).startInCallAudio()).not.toThrow();
    inCallManager.stop.mockImplementationOnce(() => {
      throw new Error('stop failed');
    });
    expect(() => asPrivate(service).stopInCallAudio()).not.toThrow();
    mockPlatformOS('android');
    asPrivate(service).isInCallAudioActive = true;
    inCallManager.setMicrophoneMute.mockImplementationOnce(() => {
      throw new Error('mute failed');
    });
    asPrivate(service).syncNativeMuteState(true);
    inCallManager.setForceSpeakerphoneOn.mockImplementationOnce(() => {
      throw new Error('speaker failed');
    });
    asPrivate(service).applySpeakerPreference(true);
    mockPlatformOS(originalPlatformOS);

    asPrivate(service).audioEventSubscriptions = [{ remove: jest.fn() }];
    asPrivate(service).registerAudioEventSubscriptions();
    expect(asPrivate(service).audioEventSubscriptions).toHaveLength(1);
    asPrivate(service).clearAudioEventSubscriptions();

    service.dispose();
  });

  it('covers defensive signaling guards', async () => {
    const service = new HttpCallService(createState);
    asPrivate(service).replaceSession(createSession({ id: 'call-1', status: 'connected' }));

    asPrivate(service).handleCallRinging({});
    await asPrivate(service).handleCallAnswered({});
    await asPrivate(service).handleRenegotiationOffer({});
    await asPrivate(service).handleRenegotiationAnswer({});
    await asPrivate(service).handleRemoteIceCandidate({});
    await asPrivate(service).handleCallRejected({});
    await asPrivate(service).handleCallEnded({});
    await asPrivate(service).handleCallError({ call_id: 'other-call', message: 'Wrong call' });
    await asPrivate(service).handleCallError({ call_id: 'call-1' });

    asPrivate(service).handleSocketMessage({ data: { call_id: 'call-1' }, type: 'call_ringing' });
    asPrivate(service).handleSocketMessage(null);
    asPrivate(service).handleSocketMessage({ type: 'call_ringing' });

    asPrivate(service).handleIncomingCall({
      call_id: 'incoming-prepare-fails',
      caller_id: PARTICIPANT_ID,
      conversation_id: CONVERSATION_ID,
      sdp_offer: 'offer',
    });
    await flushMicrotasks();

    asPrivate(service).handleAppStateChange('active');
    asPrivate(service).replaceSession(null);
    asPrivate(service).handleAppStateChange('background');
    asPrivate(service).handleAudioFocusChange(null);
    asPrivate(service).handleAudioFocusChange({});
    asPrivate(service).handleWiredHeadsetChange();
    asPrivate(service).handleNoisyAudio();

    service.dispose();
  });

  it('handles incoming answer setup failures', async () => {
    const webRtcMock = jest.requireMock('react-native-webrtc').__mockWebRtc as {
      mediaDevices: { getUserMedia: jest.Mock };
    };
    const service = new HttpCallService(createState);
    asPrivate(service).replaceSession(
      createSession({ direction: 'incoming', id: 'incoming-1', status: 'ringing' }),
    );
    asPrivate(service).pendingIncomingOffer = 'incoming-offer';
    webRtcMock.mediaDevices.getUserMedia.mockRejectedValueOnce(new Error('microphone denied'));

    await expect(service.acceptIncomingCall()).rejects.toThrow('microphone denied');
    expect(service.getSnapshot().session).toMatchObject({
      errorMessage: 'microphone denied',
      reason: 'answer_failed',
      status: 'failed',
    });

    service.dispose();
  });

  it('covers peer connection and socket defensive events', async () => {
    const service = new HttpCallService(createState);
    await service.startOutgoingCall({
      conversationId: CONVERSATION_ID,
      participantId: PARTICIPANT_ID,
      participantName: 'Sarah M.',
    });
    const peerConnection = latestPeerConnection();

    asPrivate(service).replaceSession(createSession({ id: 'different-call' }));
    peerConnection.emit('connectionstatechange', {});
    peerConnection.emit('track', { streams: [mediaStream()], track: mediaTrack('audio') });

    asPrivate(service).replaceSession(createSession({ id: 'call-1', status: 'connected' }));
    peerConnection.connectionState = 'failed';
    peerConnection.emit('connectionstatechange', {});
    await flushMicrotasks();
    expect(service.getSnapshot().session?.reason).toBe('failed');

    asPrivate(service).replaceSession(createSession({ id: 'call-1', status: 'connected' }));
    peerConnection.connectionState = 'disconnected';
    peerConnection.emit('connectionstatechange', {});
    await flushMicrotasks();
    expect(service.getSnapshot().session?.reason).toBe('disconnected');

    asPrivate(service).replaceSession(createSession({ id: 'call-1', status: 'connected' }));
    peerConnection.connectionState = 'closed';
    peerConnection.emit('connectionstatechange', {});
    expect(service.getSnapshot().session?.status).toBe('connected');

    asPrivate(service).ensureSocketConnected = jest.fn(async () => undefined);
    asPrivate(service).websocket = {
      close: jest.fn(),
      readyState: MockWebSocket.CLOSED,
      send: jest.fn(),
    };
    peerConnection.emit('icecandidate', {
      candidate: {
        candidate: 'candidate-send-fails',
      },
    });
    await flushMicrotasks();

    service.dispose();
  });

  it('covers socket close rejection and safe terminal send failures', async () => {
    const service = new HttpCallService(createState);
    const connectPromise = asPrivate(service).ensureSocketConnected();
    latestWebSocket().onclose?.({});
    await expect(connectPromise).rejects.toThrow('Call signaling connection closed');

    const unauthenticatedService = new HttpCallService(createUnauthenticatedState);
    asPrivate(unauthenticatedService).replaceSession(createSession());
    await expect(
      asPrivate(unauthenticatedService).safeSendSignal({
        call_id: 'call-1',
        reason: 'declined',
        type: 'call_reject',
      }),
    ).resolves.toBeUndefined();

    service.dispose();
    unauthenticatedService.dispose();
  });

  it('falls back to failed state when background or audio interruption cleanup fails', async () => {
    const service = new HttpCallService(createState);

    asPrivate(service).replaceSession(createSession({ status: 'connected' }));
    asPrivate(service).appStateStatus = 'active';
    asPrivate(service).hangUp = jest.fn(async () => {
      throw new Error('hangup failed');
    });
    asPrivate(service).handleAppStateChange('background');
    await waitFor(() => {
      expect(service.getSnapshot().session).toMatchObject({
        errorMessage: 'The call ended because the app left the foreground.',
        reason: 'backgrounded',
        status: 'failed',
      });
    });

    asPrivate(service).replaceSession(createSession({ status: 'connected' }));
    asPrivate(service).hangUp = jest.fn(async () => {
      throw new Error('interrupt failed');
    });
    asPrivate(service).handleAudioFocusChange({ eventText: 'AUDIOFOCUS_LOSS_TRANSIENT' });
    await waitFor(() => {
      expect(service.getSnapshot().session).toMatchObject({
        errorMessage: 'The call audio was interrupted by another app or system event.',
        reason: 'interrupted',
        status: 'failed',
      });
    });

    service.dispose();
  });

  it('covers scheduled reconnect failure and incoming prepare failure', async () => {
    jest.useFakeTimers();
    const service = new HttpCallService(createState);

    service.subscribe(jest.fn());
    asPrivate(service).ensureSocketConnected = jest.fn(async () => {
      throw new Error('reconnect failed');
    });
    asPrivate(service).scheduleReconnect();
    await jest.runOnlyPendingTimersAsync();

    asPrivate(service).replaceSession(null);
    asPrivate(service).prepareForNewSession = jest.fn(async () => {
      throw new Error('prepare failed');
    });
    asPrivate(service).handleIncomingCall({
      call_id: 'incoming-1',
      caller_id: PARTICIPANT_ID,
      conversation_id: CONVERSATION_ID,
      sdp_offer: 'offer',
    });
    await flushMicrotasks();

    service.dispose();
    jest.useRealTimers();
  });

  it('covers switch camera failures', async () => {
    const service = new HttpCallService(createState);
    const throwingVideoTrack = {
      _switchCamera: jest.fn(() => {
        throw new Error('switch failed');
      }),
      kind: 'video',
    };
    asPrivate(service).localVideoStream = {
      getTracks: jest.fn(() => [throwingVideoTrack]),
      getVideoTracks: jest.fn(() => [throwingVideoTrack]),
      release: jest.fn(),
    };
    asPrivate(service).replaceSession(createSession({ status: 'connected' }));

    service.switchCamera();
    expect(service.getSnapshot().session?.errorMessage).toBe('switch failed');

    service.dispose();
  });

  it('covers isolated native module failure paths', async () => {
    jest.resetModules();
    jest.doMock('react-native-webrtc', () => {
      throw new Error('webrtc missing');
    });

    const { HttpCallService: IsolatedHttpCallService } = jest.requireActual(
      '@/services/calls/http-call-service',
    ) as typeof import('@/services/calls/http-call-service');
    const service = new IsolatedHttpCallService(createState);
    asPrivate(service).replaceSession(createSession());

    await expect(asPrivate(service).createLocalStream()).rejects.toThrow('webrtc missing');
    service.dispose();

    jest.resetModules();
  });
});
