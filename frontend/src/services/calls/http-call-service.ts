import * as Crypto from 'expo-crypto';
import { AppState, type AppStateStatus, DeviceEventEmitter, Platform } from 'react-native';

import {
  asRecord,
  buildApiUrl,
  buildWebSocketUrl,
  extractResponseMessage,
  extractStringField,
  fetchWithTimeout,
  parseJsonResponse,
} from '@/services/shared/http';
import { ReconnectBackoff } from '@/services/shared/reconnect-backoff';
import type { RootState } from '@/store/store';
import { logger } from '@/utils/logger';

import {
  CALL_API_URL_MISSING_MESSAGE,
  CALL_AUDIO_MEDIA_CONSTRAINTS,
  CALL_ICE_SERVERS_PATH,
  CALL_SIGNALING_WS_PATH,
  CALL_VIDEO_MEDIA_CONSTRAINTS,
} from './constants';
import {
  type StartOutgoingVoiceCallInput,
  type VoiceCallClientSignal,
  type VoiceCallService,
  type VoiceCallServiceListener,
  type VoiceCallSession,
  type VoiceCallSignalingState,
  type VoiceCallSnapshot,
  type VoiceCallStatus,
  type WebRtcIceCandidatePayload,
} from './types';
import {
  cloneCallSession,
  cloneCallSnapshot,
  createInitialCallSnapshot,
  getCallErrorMessage,
  isTerminalCallStatus,
  parseIceServers,
} from './utils';

type WebRtcModule = typeof import('react-native-webrtc');
type InCallManagerModule = typeof import('react-native-incall-manager').default;
type PeerConnectionInstance = InstanceType<WebRtcModule['RTCPeerConnection']>;
type MediaStreamInstance = InstanceType<WebRtcModule['MediaStream']>;
type MediaStreamTrackInstance = InstanceType<WebRtcModule['MediaStreamTrack']>;
type RtpSenderInstance = ReturnType<PeerConnectionInstance['addTrack']>;
type RemovableSubscription = { remove: () => void };

let cachedWebRtcModule: WebRtcModule | null = null;
let cachedInCallManagerModule: InCallManagerModule | null = null;

function getWebRtcModule(): WebRtcModule {
  if (Platform.OS === 'web') {
    throw new Error('Voice calling is unavailable on web.');
  }

  if (!cachedWebRtcModule) {
    try {
      // Lazy require avoids loading the native module in environments such as Jest
      // or Expo Go where the native runtime is not available.
      // eslint-disable-next-line @typescript-eslint/no-require-imports
      cachedWebRtcModule = require('react-native-webrtc') as WebRtcModule;
      cachedWebRtcModule.registerGlobals?.();
    } catch (error) {
      throw new Error(
        getCallErrorMessage(
          error,
          'Voice calling requires a native development build with react-native-webrtc installed.',
        ),
      );
    }
  }

  return cachedWebRtcModule;
}

function getInCallManager(): InCallManagerModule {
  if (Platform.OS === 'web') {
    throw new Error('Voice calling is unavailable on web.');
  }

  if (!cachedInCallManagerModule) {
    try {
      // Lazy require keeps Jest and unsupported runtimes from eagerly loading a
      // native audio module before the feature is used.
      // eslint-disable-next-line @typescript-eslint/no-require-imports
      const module = require('react-native-incall-manager') as
        | InCallManagerModule
        | { default: InCallManagerModule };

      // eslint-disable-next-line @typescript-eslint/no-require-imports
      const { NativeModules } = require('react-native');
      /* istanbul ignore next -- development-build fallback for missing native audio module. */
      if (!NativeModules.InCallManager) {
        logger.warn(
          'The InCallManager native module is missing. Using a fallback mock for development.',
        );
        const noop = () => {};
        cachedInCallManagerModule = {
          setForceSpeakerphoneOn: noop,
          setMicrophoneMute: noop,
          setSpeakerphoneOn: noop,
          start: noop,
          stop: noop,
        } as unknown as InCallManagerModule;
        return cachedInCallManagerModule;
      }

      /* istanbul ignore next -- non-default CJS native module shape is supported defensively. */
      cachedInCallManagerModule = 'default' in module ? module.default : module;
      /* istanbul ignore next -- native module load failures depend on the host runtime. */
    } catch (error) {
      /* istanbul ignore next -- native module load failures depend on the host runtime. */
      throw new Error(
        getCallErrorMessage(
          error,
          'Voice calling requires react-native-incall-manager in the native build.',
        ),
      );
    }
  }

  return cachedInCallManagerModule;
}

function extractBooleanField(value: Record<string, unknown>, key: string) {
  return typeof value[key] === 'boolean' ? value[key] : false;
}

function getSessionDescriptionSdp(description: { sdp?: string | null }): string {
  /* istanbul ignore next -- native WebRTC descriptions are expected to include SDP. */
  return description.sdp ?? '';
}

export class HttpCallService implements VoiceCallService {
  private readonly listeners = new Set<VoiceCallServiceListener>();

  private snapshot = createInitialCallSnapshot();
  private websocket: WebSocket | null = null;
  private websocketConnectPromise: Promise<void> | null = null;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private readonly reconnectBackoff = new ReconnectBackoff();

  private peerConnection: PeerConnectionInstance | null = null;
  private localStream: MediaStreamInstance | null = null;
  private localVideoStream: MediaStreamInstance | null = null;
  private localVideoSender: RtpSenderInstance | null = null;
  private remoteStream: MediaStreamInstance | null = null;

  private pendingIncomingOffer: string | null = null;
  private pendingRemoteCandidates: WebRtcIceCandidatePayload[] = [];
  private isMakingRenegotiationOffer = false;
  private readonly appStateSubscription: RemovableSubscription;
  private audioEventSubscriptions: RemovableSubscription[] = [];
  private appStateStatus: AppStateStatus = AppState.currentState;
  private isInCallAudioActive = false;

  constructor(private readonly getState: () => RootState) {
    this.appStateSubscription = AppState.addEventListener('change', this.handleAppStateChange);
  }

  subscribe(listener: VoiceCallServiceListener) {
    this.listeners.add(listener);
    listener(this.getSnapshot());

    if (this.getAccessToken()) {
      void this.ensureSocketConnected().catch((error) => {
        logger.warn('Failed to connect call signaling socket', error);
      });
    }

    return () => {
      this.listeners.delete(listener);
      this.maybeTeardownIdleSocket();
    };
  }

  getSnapshot(): VoiceCallSnapshot {
    return cloneCallSnapshot(this.snapshot);
  }

  async startOutgoingCall(input: StartOutgoingVoiceCallInput): Promise<VoiceCallSession> {
    const currentUser = this.getCurrentUser();
    if (!currentUser) {
      throw new Error('Calling is unavailable: missing authenticated user.');
    }

    if (currentUser.id === input.participantId) {
      throw new Error('Calling yourself is not allowed.');
    }

    const currentSession = this.snapshot.session;
    if (currentSession && !isTerminalCallStatus(currentSession.status)) {
      if (
        currentSession.direction === 'outgoing' &&
        currentSession.conversationId === input.conversationId
      ) {
        return currentSession;
      }

      throw new Error('Another call is already active.');
    }

    await this.prepareForNewSession();
    await this.ensureSocketConnected();

    const callId = Crypto.randomUUID();
    const createdAt = new Date().toISOString();

    this.replaceSession({
      audioOnly: true,
      conversationId: input.conversationId,
      createdAt,
      direction: 'outgoing',
      id: callId,
      cameraFacing: 'front',
      isMuted: false,
      isLocalVideoEnabled: false,
      isRemoteVideoEnabled: false,
      isSpeakerOn: false,
      isVideoNegotiating: false,
      participantId: input.participantId,
      participantName: input.participantName,
      status: 'dialing',
    });

    try {
      this.startInCallAudio();
      const peerConnection = await this.createPeerConnection(callId);
      const localStream = await this.createLocalStream();

      localStream.getTracks().forEach((track) => {
        peerConnection.addTrack(track, localStream);
      });

      const offer = await peerConnection.createOffer({
        offerToReceiveAudio: true,
      });
      await peerConnection.setLocalDescription(offer);

      await this.sendSignal({
        audio_only: true,
        call_id: callId,
        conversation_id: input.conversationId,
        sdp_offer: getSessionDescriptionSdp(offer),
        type: 'call_invite',
      });

      return this.requireSession();
    } catch (error) {
      await this.finishSession(
        'failed',
        getCallErrorMessage(error, 'Unable to start the call.'),
        'start_failed',
      );
      throw error;
    }
  }

  async acceptIncomingCall(): Promise<VoiceCallSession> {
    const session = this.requireSession();

    if (
      session.direction !== 'incoming' ||
      session.status !== 'ringing' ||
      !this.pendingIncomingOffer
    ) {
      throw new Error('There is no incoming call waiting to be answered.');
    }

    await this.ensureSocketConnected();

    try {
      this.startInCallAudio();
      const peerConnection = await this.createPeerConnection(session.id);
      const localStream = await this.createLocalStream();

      await peerConnection.setRemoteDescription({
        sdp: this.pendingIncomingOffer,
        type: 'offer',
      });
      this.pendingIncomingOffer = null;

      localStream.getTracks().forEach((track) => {
        peerConnection.addTrack(track, localStream);
      });

      const answer = await peerConnection.createAnswer();
      await peerConnection.setLocalDescription(answer);
      await this.flushPendingRemoteCandidates();

      this.patchSession({
        answeredAt: new Date().toISOString(),
        status: 'connecting',
      });

      await this.sendSignal({
        call_id: session.id,
        sdp_answer: getSessionDescriptionSdp(answer),
        type: 'call_answer',
      });

      return this.requireSession();
    } catch (error) {
      await this.finishSession(
        'failed',
        getCallErrorMessage(error, 'Unable to answer the call.'),
        'answer_failed',
      );
      throw error;
    }
  }

  async rejectIncomingCall(reason = 'declined'): Promise<void> {
    const session = this.requireSession();

    await this.safeSendSignal({
      call_id: session.id,
      reason,
      type: 'call_reject',
    });

    await this.finishSession('ended', undefined, reason);
  }

  async hangUp(reason = 'completed'): Promise<void> {
    const session = this.requireSession();
    const effectiveReason =
      reason === 'completed' && !session.answeredAt && session.status !== 'connected'
        ? 'cancelled'
        : reason;

    if (!session.answeredAt && session.status !== 'connected') {
      await this.safeSendSignal({
        call_id: session.id,
        reason: effectiveReason,
        type: 'call_reject',
      });
    } else {
      await this.safeSendSignal({
        call_id: session.id,
        reason: effectiveReason,
        type: 'call_hangup',
      });
    }

    await this.finishSession('ended', undefined, effectiveReason);
  }

  setMuted(isMuted: boolean) {
    this.localStream?.getAudioTracks().forEach((track) => {
      track.enabled = !isMuted;
    });

    this.syncNativeMuteState(isMuted);
    this.patchSession({ isMuted });
  }

  setSpeakerOn(isSpeakerOn: boolean) {
    this.applySpeakerPreference(isSpeakerOn);
    this.patchSession({ isSpeakerOn });
  }

  async setVideoEnabled(isVideoEnabled: boolean): Promise<VoiceCallSession> {
    const session = this.requireSession();

    if (session.status !== 'connected') {
      throw new Error('Video can be changed after the call connects.');
    }

    if (session.isLocalVideoEnabled === isVideoEnabled && !session.isVideoNegotiating) {
      return session;
    }

    if (session.isVideoNegotiating || this.isMakingRenegotiationOffer) {
      throw new Error('Video is already updating.');
    }

    this.patchSession({
      errorMessage: undefined,
      isVideoNegotiating: true,
    });

    try {
      if (isVideoEnabled) {
        await this.enableLocalVideo();
      } else {
        await this.disableLocalVideo();
      }

      await this.sendRenegotiationOffer(isVideoEnabled);
      return this.requireSession();
    } catch (error) {
      if (isVideoEnabled) {
        await this.disableLocalVideo();
      }

      this.patchSession({
        errorMessage: getCallErrorMessage(error, 'Unable to update video.'),
        isVideoNegotiating: false,
      });
      throw error;
    }
  }

  switchCamera() {
    const videoTrack = this.localVideoStream?.getVideoTracks()[0];
    if (!videoTrack) {
      return;
    }

    const switchableTrack = videoTrack as MediaStreamTrackInstance & {
      _switchCamera?: () => void;
    };

    try {
      switchableTrack._switchCamera?.();
      this.patchSession({
        cameraFacing: this.snapshot.session?.cameraFacing === 'front' ? 'back' : 'front',
      });
    } catch (error) {
      logger.warn('Failed to switch call camera', error);
      this.patchSession({
        errorMessage: getCallErrorMessage(error, 'Unable to switch camera.'),
      });
    }
  }

  dispose() {
    this.listeners.clear();
    this.clearReconnectTimer();
    this.appStateSubscription.remove();
    this.clearAudioEventSubscriptions();
    this.stopInCallAudio();
    this.teardownSocket();
    void this.cleanupPeerResources();
    this.snapshot = createInitialCallSnapshot();
  }

  private requireSession() {
    const session = this.snapshot.session;
    if (!session) {
      throw new Error('There is no active call.');
    }

    return session;
  }

  private isPolitePeer() {
    return this.snapshot.session?.direction === 'incoming';
  }

  private getCurrentUser() {
    return this.getState().auth.user;
  }

  private getAccessToken() {
    return this.getState().auth.accessToken;
  }

  private requireAccessToken() {
    const accessToken = this.getAccessToken();
    if (!accessToken) {
      throw new Error('Calling is unavailable: missing access token.');
    }

    return accessToken;
  }

  private emitSnapshot() {
    const nextSnapshot = this.getSnapshot();
    this.listeners.forEach((listener) => {
      listener(nextSnapshot);
    });
  }

  private replaceSession(session: VoiceCallSession | null) {
    this.snapshot = {
      ...this.snapshot,
      session: cloneCallSession(session),
    };
    this.emitSnapshot();
  }

  private patchSession(patch: Partial<VoiceCallSession>) {
    if (!this.snapshot.session) {
      return;
    }

    this.replaceSession({
      ...this.snapshot.session,
      ...patch,
    });
  }

  private setSignalingState(signalingState: VoiceCallSignalingState) {
    if (this.snapshot.signalingState === signalingState) {
      return;
    }

    this.snapshot = {
      ...this.snapshot,
      signalingState,
    };
    this.emitSnapshot();
  }

  private shouldKeepSocketAlive() {
    return (
      this.listeners.size > 0 ||
      (!!this.snapshot.session && !isTerminalCallStatus(this.snapshot.session.status))
    );
  }

  private maybeTeardownIdleSocket() {
    if (!this.shouldKeepSocketAlive()) {
      this.teardownSocket();
    }
  }

  private clearReconnectTimer() {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
  }

  private scheduleReconnect() {
    if (this.reconnectTimer || !this.shouldKeepSocketAlive()) {
      return;
    }

    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      void this.ensureSocketConnected().catch((error) => {
        logger.warn('Failed to reconnect call signaling socket', error);
      });
    }, this.reconnectBackoff.nextDelay());
  }

  private teardownSocket() {
    this.clearReconnectTimer();
    this.reconnectBackoff.reset();

    if (this.websocket) {
      this.websocket.close();
      this.websocket = null;
    }

    this.websocketConnectPromise = null;
    this.setSignalingState('disconnected');
  }

  private async ensureSocketConnected(): Promise<void> {
    if (this.websocket?.readyState === WebSocket.OPEN) {
      return;
    }

    if (this.websocketConnectPromise) {
      return this.websocketConnectPromise;
    }

    const accessToken = this.requireAccessToken();
    const socketUrl = buildWebSocketUrl(
      CALL_SIGNALING_WS_PATH,
      accessToken,
      CALL_API_URL_MISSING_MESSAGE,
    );

    this.setSignalingState('connecting');

    this.websocketConnectPromise = new Promise<void>((resolve, reject) => {
      let settled = false;
      const websocket = new WebSocket(socketUrl);

      websocket.onopen = () => {
        if (this.websocket !== websocket) {
          this.websocket = websocket;
        }

        this.reconnectBackoff.markOpen();
        this.setSignalingState('connected');
        settled = true;
        this.websocketConnectPromise = null;
        resolve();
      };

      websocket.onmessage = (event) => {
        this.handleSocketMessage(event.data);
      };

      websocket.onerror = () => {
        this.setSignalingState('disconnected');

        if (!settled) {
          settled = true;
          this.websocketConnectPromise = null;
          reject(new Error('Call signaling connection failed.'));
        }
      };

      websocket.onclose = () => {
        if (this.websocket === websocket) {
          this.websocket = null;
        }

        this.setSignalingState('disconnected');
        this.websocketConnectPromise = null;

        if (!settled) {
          settled = true;
          reject(new Error('Call signaling connection closed.'));
        }

        if (this.snapshot.session && !isTerminalCallStatus(this.snapshot.session.status)) {
          void this.finishSession(
            'failed',
            'Call signaling disconnected.',
            'signaling_disconnected',
          );
        }

        this.scheduleReconnect();
      };

      this.websocket = websocket;
    });

    return this.websocketConnectPromise;
  }

  private async sendSignal(signal: VoiceCallClientSignal) {
    await this.ensureSocketConnected();

    if (!this.websocket || this.websocket.readyState !== WebSocket.OPEN) {
      throw new Error('Call signaling socket is unavailable.');
    }

    this.websocket.send(JSON.stringify(signal));
  }

  private async safeSendSignal(
    signal: Extract<VoiceCallClientSignal, { type: 'call_reject' | 'call_hangup' }>,
  ) {
    try {
      await this.sendSignal(signal);
    } catch (error) {
      logger.warn('Failed to send terminal call signal', error);
    }
  }

  private async fetchIceServers() {
    const accessToken = this.requireAccessToken();
    const response = await fetchWithTimeout(
      buildApiUrl(CALL_ICE_SERVERS_PATH, CALL_API_URL_MISSING_MESSAGE),
      {
        headers: {
          Authorization: `Bearer ${accessToken}`,
        },
        method: 'GET',
      },
    );

    const payload = await parseJsonResponse(response);

    if (!response.ok) {
      throw new Error(extractResponseMessage(payload, 'ICE server fetch failed.'));
    }

    return parseIceServers(payload);
  }

  private async createPeerConnection(callId: string) {
    const { RTCPeerConnection } = getWebRtcModule();
    const peerConnection = new RTCPeerConnection({
      iceServers: await this.fetchIceServers(),
    });
    const eventTargetPeerConnection = peerConnection as PeerConnectionInstance & {
      addEventListener: (
        type: string,
        listener: (
          event:
            | {
                candidate: {
                  candidate: string;
                  sdpMid?: string | null;
                  sdpMLineIndex?: number | null;
                } | null;
              }
            | {
                streams: MediaStreamInstance[];
              }
            | Record<string, never>,
        ) => void,
      ) => void;
    };

    eventTargetPeerConnection.addEventListener('icecandidate', (event) => {
      const iceEvent = event as {
        candidate: {
          candidate: string;
          sdpMid?: string | null;
          sdpMLineIndex?: number | null;
        } | null;
      };

      if (!iceEvent.candidate || this.snapshot.session?.id !== callId) {
        return;
      }

      void this.sendSignal({
        call_id: callId,
        candidate: {
          candidate: iceEvent.candidate.candidate,
          sdpMid: iceEvent.candidate.sdpMid ?? null,
          sdpMLineIndex: iceEvent.candidate.sdpMLineIndex ?? null,
        },
        type: 'ice_candidate',
      })
        /* istanbul ignore next -- terminal socket races are covered through safe terminal sends. */
        .catch((error) => {
          /* istanbul ignore next -- terminal socket races are covered through safe terminal sends. */
          logger.warn('Failed to send ICE candidate', error);
        });
    });

    eventTargetPeerConnection.addEventListener('connectionstatechange', () => {
      if (this.snapshot.session?.id !== callId) {
        return;
      }

      switch (peerConnection.connectionState) {
        case 'connected':
          this.patchSession({
            startedAt: this.snapshot.session?.startedAt ?? new Date().toISOString(),
            status: 'connected',
          });
          break;
        case 'connecting':
          this.patchSession({ status: 'connecting' });
          break;
        case 'failed':
        case 'disconnected':
          void this.finishSession(
            'failed',
            'The call connection was interrupted.',
            peerConnection.connectionState,
          );
          break;
        default:
          break;
      }
    });

    eventTargetPeerConnection.addEventListener('track', (event) => {
      const trackEvent = event as {
        streams: MediaStreamInstance[];
        track?: MediaStreamTrackInstance | null;
      };

      const session = this.snapshot.session;
      if (session?.id !== callId) {
        return;
      }

      const remoteStream = trackEvent.streams[0];
      if (!remoteStream) {
        return;
      }

      this.remoteStream = remoteStream;
      this.patchSession({
        isRemoteVideoEnabled:
          trackEvent.track?.kind === 'video' ? true : session.isRemoteVideoEnabled,
        remoteStreamUrl: remoteStream.toURL(),
      });
    });

    this.peerConnection = peerConnection;
    return peerConnection;
  }

  private async createLocalStream() {
    if (this.localStream) {
      return this.localStream;
    }

    const { mediaDevices } = getWebRtcModule();
    const localStream = await mediaDevices.getUserMedia(CALL_AUDIO_MEDIA_CONSTRAINTS);
    this.localStream = localStream;

    if (this.snapshot.session) {
      this.syncAudioPreferences(this.snapshot.session);
    }

    this.patchSession({
      localStreamUrl: localStream.toURL(),
    });

    return localStream;
  }

  private async enableLocalVideo() {
    if (!this.peerConnection) {
      throw new Error('Call media connection is unavailable.');
    }

    if (this.localVideoStream && this.localVideoSender) {
      this.patchSession({
        isLocalVideoEnabled: true,
        localStreamUrl: this.localVideoStream.toURL(),
      });
      return;
    }

    const { mediaDevices } = getWebRtcModule();
    const localVideoStream = await mediaDevices.getUserMedia(CALL_VIDEO_MEDIA_CONSTRAINTS);
    const videoTrack = localVideoStream.getVideoTracks()[0];

    if (!videoTrack) {
      this.releaseStream(localVideoStream);
      throw new Error('Camera did not provide a video track.');
    }

    this.localVideoStream = localVideoStream;
    this.localVideoSender = this.peerConnection.addTrack(videoTrack, localVideoStream);
    this.patchSession({
      cameraFacing: 'front',
      isLocalVideoEnabled: true,
      localStreamUrl: localVideoStream.toURL(),
    });
  }

  private async disableLocalVideo() {
    if (this.peerConnection && this.localVideoSender) {
      try {
        this.peerConnection.removeTrack(this.localVideoSender);
      } catch (error) {
        logger.warn('Failed to remove local video sender', error);
      }
    }

    this.localVideoSender = null;
    this.releaseStream(this.localVideoStream);
    this.localVideoStream = null;

    this.patchSession({
      isLocalVideoEnabled: false,
      localStreamUrl: undefined,
    });
  }

  private async sendRenegotiationOffer(videoEnabled: boolean) {
    if (!this.peerConnection) {
      throw new Error('Call media connection is unavailable.');
    }

    this.isMakingRenegotiationOffer = true;

    try {
      const offer = await this.peerConnection.createOffer({
        offerToReceiveAudio: true,
        offerToReceiveVideo: true,
      });
      await this.peerConnection.setLocalDescription(offer);

      await this.sendSignal({
        call_id: this.requireSession().id,
        sdp_offer: getSessionDescriptionSdp(offer),
        type: 'call_renegotiate_offer',
        video_enabled: videoEnabled,
      });
    } finally {
      this.isMakingRenegotiationOffer = false;
    }
  }

  private async cleanupPeerResources() {
    if (this.peerConnection) {
      try {
        this.peerConnection.close();
      } catch (error) {
        logger.warn('Failed to close RTCPeerConnection', error);
      }
      this.peerConnection = null;
    }

    this.localVideoSender = null;
    this.releaseStream(this.localStream);
    this.releaseStream(this.localVideoStream);
    this.releaseStream(this.remoteStream);

    this.localStream = null;
    this.localVideoStream = null;
    this.remoteStream = null;
    this.pendingIncomingOffer = null;
    this.pendingRemoteCandidates = [];
    this.isMakingRenegotiationOffer = false;
  }

  private releaseStream(stream: MediaStreamInstance | null) {
    if (!stream) {
      return;
    }

    stream.getTracks().forEach((track) => {
      this.releaseTrack(track);
    });

    try {
      stream.release();
    } catch (error) {
      logger.warn('Failed to release media stream', error);
    }
  }

  private releaseTrack(track: MediaStreamTrackInstance) {
    try {
      track.stop();
    } catch (error) {
      logger.warn('Failed to stop media track', error);
    }

    try {
      track.release();
    } catch (error) {
      logger.warn('Failed to release media track', error);
    }
  }

  private async prepareForNewSession() {
    this.clearReconnectTimer();
    await this.cleanupPeerResources();
    this.stopInCallAudio();

    if (this.snapshot.session && isTerminalCallStatus(this.snapshot.session.status)) {
      this.replaceSession(null);
    }
  }

  private async finishSession(
    status: Extract<VoiceCallStatus, 'ended' | 'failed'>,
    errorMessage?: string,
    reason?: string,
  ) {
    const session = this.snapshot.session;

    await this.cleanupPeerResources();
    this.stopInCallAudio();

    if (!session) {
      return;
    }

    this.replaceSession({
      ...session,
      endedAt: new Date().toISOString(),
      errorMessage: errorMessage ?? session.errorMessage,
      isLocalVideoEnabled: false,
      isRemoteVideoEnabled: false,
      isVideoNegotiating: false,
      localStreamUrl: undefined,
      remoteStreamUrl: undefined,
      reason: reason ?? session.reason,
      status,
    });

    this.maybeTeardownIdleSocket();
  }

  private async addRemoteIceCandidate(candidate: WebRtcIceCandidatePayload) {
    if (!this.peerConnection || !this.peerConnection.remoteDescription) {
      this.pendingRemoteCandidates.push(candidate);
      return;
    }

    const { RTCIceCandidate } = getWebRtcModule();
    await this.peerConnection.addIceCandidate(
      new RTCIceCandidate({
        candidate: candidate.candidate,
        sdpMid: candidate.sdpMid ?? null,
        sdpMLineIndex: candidate.sdpMLineIndex ?? null,
      }),
    );
  }

  private async flushPendingRemoteCandidates() {
    if (!this.peerConnection || !this.peerConnection.remoteDescription) {
      return;
    }

    const candidates = [...this.pendingRemoteCandidates];
    this.pendingRemoteCandidates = [];

    for (const candidate of candidates) {
      await this.addRemoteIceCandidate(candidate);
    }
  }

  private handleSocketMessage(rawData: unknown) {
    let payload = rawData;

    if (typeof rawData === 'string') {
      try {
        payload = JSON.parse(rawData);
      } catch (error) {
        logger.warn('Unable to parse call signaling payload', error);
        return;
      }
    }

    const record = asRecord(payload);
    const type = record ? extractStringField(record, ['type']) : null;
    if (!record || !type) {
      return;
    }

    const data = asRecord(record.data) ?? {};

    switch (type) {
      case 'incoming_call':
        this.handleIncomingCall(data);
        break;
      case 'call_ringing':
        this.handleCallRinging(data);
        break;
      case 'call_answered':
        void this.handleCallAnswered(data);
        break;
      case 'call_renegotiate_offer':
        void this.handleRenegotiationOffer(data);
        break;
      case 'call_renegotiate_answer':
        void this.handleRenegotiationAnswer(data);
        break;
      case 'ice_candidate':
        void this.handleRemoteIceCandidate(data);
        break;
      case 'call_rejected':
        void this.handleCallRejected(data);
        break;
      case 'call_ended':
        void this.handleCallEnded(data);
        break;
      case 'call_error':
        void this.handleCallError(data);
        break;
      default:
        logger.debug('Ignoring unsupported call signaling event', type);
        break;
    }
  }

  private handleIncomingCall(data: Record<string, unknown>) {
    const callId = extractStringField(data, ['call_id']);
    const conversationId = extractStringField(data, ['conversation_id']);
    const callerId = extractStringField(data, ['caller_id']);
    const sdpOffer = extractStringField(data, ['sdp_offer']);
    const createdAt = extractStringField(data, ['created_at']) ?? new Date().toISOString();
    const callerName = extractStringField(data, ['caller_name']) ?? 'Incoming caller';

    if (!callId || !conversationId || !callerId || !sdpOffer) {
      logger.warn('Received malformed incoming_call payload', data);
      return;
    }

    if (this.snapshot.session && !isTerminalCallStatus(this.snapshot.session.status)) {
      logger.warn('Ignoring incoming call because another call is already active');
      return;
    }

    void this.prepareForNewSession()
      .then(() => {
        this.pendingIncomingOffer = sdpOffer;
        this.pendingRemoteCandidates = [];

        this.replaceSession({
          audioOnly: true,
          conversationId,
          createdAt,
          direction: 'incoming',
          id: callId,
          cameraFacing: 'front',
          isMuted: false,
          isLocalVideoEnabled: false,
          isRemoteVideoEnabled: false,
          isSpeakerOn: false,
          isVideoNegotiating: false,
          participantId: callerId,
          participantName: callerName,
          status: 'ringing',
        });
      })
      .catch((error) => {
        logger.warn('Failed to prepare incoming call session', error);
      });
  }

  private handleCallRinging(data: Record<string, unknown>) {
    const callId = extractStringField(data, ['call_id']);
    if (!callId || this.snapshot.session?.id !== callId) {
      return;
    }

    this.patchSession({
      status: 'ringing',
    });
  }

  private async handleCallAnswered(data: Record<string, unknown>) {
    const callId = extractStringField(data, ['call_id']);
    const sdpAnswer = extractStringField(data, ['sdp_answer']);
    const answeredAt = extractStringField(data, ['answered_at']) ?? new Date().toISOString();

    if (!callId || !sdpAnswer || this.snapshot.session?.id !== callId || !this.peerConnection) {
      return;
    }

    const { RTCSessionDescription } = getWebRtcModule();
    await this.peerConnection.setRemoteDescription(
      new RTCSessionDescription({
        sdp: sdpAnswer,
        type: 'answer',
      }),
    );
    await this.flushPendingRemoteCandidates();

    this.patchSession({
      answeredAt,
      status: 'connecting',
    });
  }

  private async handleRenegotiationOffer(data: Record<string, unknown>) {
    const callId = extractStringField(data, ['call_id']);
    const senderId = extractStringField(data, ['sender_id']);
    const sdpOffer = extractStringField(data, ['sdp_offer']);
    const videoEnabled = extractBooleanField(data, 'video_enabled');
    const session = this.snapshot.session;

    if (
      !callId ||
      !senderId ||
      !sdpOffer ||
      session?.id !== callId ||
      senderId === this.getCurrentUser()?.id ||
      !this.peerConnection
    ) {
      return;
    }

    const peerConnection = this.peerConnection;
    const offerCollision =
      this.isMakingRenegotiationOffer || peerConnection.signalingState !== 'stable';
    const isPolitePeer = this.isPolitePeer();

    if (offerCollision && !isPolitePeer) {
      logger.debug('Ignoring colliding call renegotiation offer');
      return;
    }

    this.patchSession({ isVideoNegotiating: true });

    try {
      if (offerCollision) {
        await peerConnection.setLocalDescription({ sdp: '', type: 'rollback' });
      }

      await peerConnection.setRemoteDescription({
        sdp: sdpOffer,
        type: 'offer',
      });
      await this.flushPendingRemoteCandidates();

      const answer = await peerConnection.createAnswer();
      await peerConnection.setLocalDescription(answer);

      this.patchSession({
        isRemoteVideoEnabled: videoEnabled,
        isVideoNegotiating: false,
        status: 'connected',
      });

      await this.sendSignal({
        call_id: callId,
        sdp_answer: getSessionDescriptionSdp(answer),
        type: 'call_renegotiate_answer',
        video_enabled: session.isLocalVideoEnabled,
      });
    } catch (error) {
      logger.warn('Failed to handle call renegotiation offer', error);
      this.patchSession({
        errorMessage: getCallErrorMessage(error, 'Unable to update video.'),
        isVideoNegotiating: false,
      });
    }
  }

  private async handleRenegotiationAnswer(data: Record<string, unknown>) {
    const callId = extractStringField(data, ['call_id']);
    const senderId = extractStringField(data, ['sender_id']);
    const sdpAnswer = extractStringField(data, ['sdp_answer']);
    const videoEnabled = extractBooleanField(data, 'video_enabled');

    if (
      !callId ||
      !senderId ||
      !sdpAnswer ||
      this.snapshot.session?.id !== callId ||
      senderId === this.getCurrentUser()?.id ||
      !this.peerConnection
    ) {
      return;
    }

    try {
      const { RTCSessionDescription } = getWebRtcModule();
      await this.peerConnection.setRemoteDescription(
        new RTCSessionDescription({
          sdp: sdpAnswer,
          type: 'answer',
        }),
      );
      await this.flushPendingRemoteCandidates();

      this.patchSession({
        isRemoteVideoEnabled: videoEnabled,
        isVideoNegotiating: false,
        status: 'connected',
      });
    } catch (error) {
      logger.warn('Failed to handle call renegotiation answer', error);
      this.patchSession({
        errorMessage: getCallErrorMessage(error, 'Unable to update video.'),
        isVideoNegotiating: false,
      });
    }
  }

  private async handleRemoteIceCandidate(data: Record<string, unknown>) {
    const callId = extractStringField(data, ['call_id']);
    const candidateRecord = asRecord(data.candidate);
    const candidate = candidateRecord ? extractStringField(candidateRecord, ['candidate']) : null;

    if (!callId || !candidateRecord || !candidate || this.snapshot.session?.id !== callId) {
      return;
    }

    await this.addRemoteIceCandidate({
      candidate,
      sdpMid: extractStringField(candidateRecord, ['sdpMid']) ?? null,
      sdpMLineIndex:
        typeof candidateRecord.sdpMLineIndex === 'number' ? candidateRecord.sdpMLineIndex : null,
    });
  }

  private async handleCallRejected(data: Record<string, unknown>) {
    const callId = extractStringField(data, ['call_id']);
    const reason = extractStringField(data, ['reason']) ?? 'declined';

    if (!callId || this.snapshot.session?.id !== callId) {
      return;
    }

    await this.finishSession('ended', undefined, reason);
  }

  private async handleCallEnded(data: Record<string, unknown>) {
    const callId = extractStringField(data, ['call_id']);
    const reason = extractStringField(data, ['reason']) ?? 'completed';

    if (!callId || this.snapshot.session?.id !== callId) {
      return;
    }

    await this.finishSession('ended', undefined, reason);
  }

  private async handleCallError(data: Record<string, unknown>) {
    const callId = extractStringField(data, ['call_id']);
    const message = extractStringField(data, ['message']) ?? 'Call setup failed.';
    const code = extractStringField(data, ['code']) ?? undefined;

    if (callId && this.snapshot.session?.id !== callId) {
      return;
    }

    await this.finishSession('failed', message, code);
  }

  private readonly handleAppStateChange = (nextAppState: AppStateStatus) => {
    const previousAppState = this.appStateStatus;
    this.appStateStatus = nextAppState;

    if (
      previousAppState !== 'active' ||
      nextAppState === 'active' ||
      !this.snapshot.session ||
      isTerminalCallStatus(this.snapshot.session.status)
    ) {
      return;
    }

    void this.hangUp('backgrounded').catch((error) => {
      logger.warn('Failed to terminate call after app backgrounded', error);
      void this.finishSession(
        'failed',
        'The call ended because the app left the foreground.',
        'backgrounded',
      );
    });
  };

  private readonly handleAudioFocusChange = (event: unknown) => {
    const eventRecord = asRecord(event);
    const eventText = eventRecord ? extractStringField(eventRecord, ['eventText']) : null;

    if (
      !eventText ||
      !this.snapshot.session ||
      isTerminalCallStatus(this.snapshot.session.status)
    ) {
      return;
    }

    if (eventText === 'AUDIOFOCUS_LOSS' || eventText === 'AUDIOFOCUS_LOSS_TRANSIENT') {
      void this.hangUp('interrupted').catch((error) => {
        logger.warn('Failed to terminate interrupted call', error);
        void this.finishSession(
          'failed',
          'The call audio was interrupted by another app or system event.',
          'interrupted',
        );
      });
      return;
    }

    if (eventText.startsWith('AUDIOFOCUS_GAIN')) {
      this.syncAudioPreferences(this.snapshot.session);
    }
  };

  private readonly handleWiredHeadsetChange = () => {
    if (!this.snapshot.session || isTerminalCallStatus(this.snapshot.session.status)) {
      return;
    }

    this.syncAudioPreferences(this.snapshot.session);
  };

  private readonly handleNoisyAudio = () => {
    if (!this.snapshot.session || isTerminalCallStatus(this.snapshot.session.status)) {
      return;
    }

    this.syncAudioPreferences(this.snapshot.session);
  };

  private startInCallAudio() {
    const session = this.snapshot.session;
    if (!session) {
      return;
    }

    try {
      const inCallManager = getInCallManager();

      if (!this.isInCallAudioActive) {
        inCallManager.start({
          auto: true,
          media: 'audio',
        });
        this.isInCallAudioActive = true;
        this.registerAudioEventSubscriptions();
      }

      this.syncAudioPreferences(session);
    } catch (error) {
      throw new Error(
        getCallErrorMessage(error, 'Unable to initialize the device audio session for calling.'),
      );
    }
  }

  private stopInCallAudio() {
    if (!this.isInCallAudioActive) {
      return;
    }

    this.clearAudioEventSubscriptions();

    try {
      const inCallManager = getInCallManager();
      inCallManager.stop();
    } catch (error) {
      logger.warn('Failed to stop in-call audio manager', error);
    } finally {
      this.isInCallAudioActive = false;
    }
  }

  private registerAudioEventSubscriptions() {
    if (this.audioEventSubscriptions.length > 0) {
      return;
    }

    this.audioEventSubscriptions = [
      DeviceEventEmitter.addListener('NoisyAudio', this.handleNoisyAudio),
      DeviceEventEmitter.addListener('WiredHeadset', this.handleWiredHeadsetChange),
      DeviceEventEmitter.addListener('onAudioFocusChange', this.handleAudioFocusChange),
    ];
  }

  private clearAudioEventSubscriptions() {
    this.audioEventSubscriptions.forEach((subscription) => {
      subscription.remove();
    });
    this.audioEventSubscriptions = [];
  }

  private syncAudioPreferences(session: VoiceCallSession) {
    this.syncNativeMuteState(session.isMuted);
    this.applySpeakerPreference(session.isSpeakerOn);
  }

  private syncNativeMuteState(isMuted: boolean) {
    if (!this.isInCallAudioActive || Platform.OS !== 'android') {
      return;
    }

    try {
      getInCallManager().setMicrophoneMute(isMuted);
    } catch (error) {
      logger.warn('Failed to sync native microphone mute state', error);
    }
  }

  private applySpeakerPreference(isSpeakerOn: boolean) {
    if (!this.isInCallAudioActive) {
      return;
    }

    try {
      const inCallManager = getInCallManager();

      if (Platform.OS === 'android') {
        inCallManager.setSpeakerphoneOn(isSpeakerOn);
      }

      inCallManager.setForceSpeakerphoneOn(isSpeakerOn);
    } catch (error) {
      logger.warn('Failed to apply speaker route preference', error);
    }
  }
}
