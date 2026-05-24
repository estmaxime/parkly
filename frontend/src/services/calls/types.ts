export type VoiceCallDirection = 'incoming' | 'outgoing';
export type VoiceCallCameraFacing = 'front' | 'back';
export type VoiceCallSignalingState = 'connected' | 'connecting' | 'disconnected';
export type VoiceCallStatus =
  | 'idle'
  | 'preflight_blocked'
  | 'dialing'
  | 'ringing'
  | 'connecting'
  | 'connected'
  | 'ended'
  | 'failed';

export interface VoiceCallSession {
  id: string;
  conversationId: string;
  direction: VoiceCallDirection;
  participantId: string;
  participantName: string;
  status: VoiceCallStatus;
  audioOnly: true;
  createdAt: string;
  answeredAt?: string;
  cameraFacing: VoiceCallCameraFacing;
  isMuted: boolean;
  isLocalVideoEnabled: boolean;
  isRemoteVideoEnabled: boolean;
  isSpeakerOn: boolean;
  isVideoNegotiating: boolean;
  localStreamUrl?: string;
  remoteStreamUrl?: string;
  reason?: string;
  startedAt?: string;
  endedAt?: string;
  errorMessage?: string;
}

export interface VoiceCallSnapshot {
  session: VoiceCallSession | null;
  signalingState: VoiceCallSignalingState;
}

export type VoiceCallServiceListener = (snapshot: VoiceCallSnapshot) => void;

export interface StartOutgoingVoiceCallInput {
  conversationId: string;
  participantId: string;
  participantName: string;
}

export interface VoiceCallService {
  subscribe(listener: VoiceCallServiceListener): () => void;
  getSnapshot(): VoiceCallSnapshot;
  startOutgoingCall(input: StartOutgoingVoiceCallInput): Promise<VoiceCallSession>;
  acceptIncomingCall(): Promise<VoiceCallSession>;
  rejectIncomingCall(reason?: string): Promise<void>;
  hangUp(reason?: string): Promise<void>;
  setMuted(isMuted: boolean): void;
  setSpeakerOn(isSpeakerOn: boolean): void;
  setVideoEnabled(isVideoEnabled: boolean): Promise<VoiceCallSession>;
  switchCamera(): void;
  dispose(): void;
}

export interface WebRtcIceCandidatePayload {
  candidate: string;
  sdpMid?: string | null;
  sdpMLineIndex?: number | null;
}

export interface WebRtcIceServer {
  urls: string | string[];
  username?: string;
  credential?: string;
}

export interface VoiceCallIceServersResponse {
  attached: WebRtcIceServer[];
}

export type VoiceCallClientSignal =
  | {
      type: 'call_invite';
      call_id: string;
      conversation_id: string;
      sdp_offer: string;
      audio_only: true;
    }
  | {
      type: 'call_renegotiate_offer';
      call_id: string;
      sdp_offer: string;
      video_enabled: boolean;
    }
  | {
      type: 'call_renegotiate_answer';
      call_id: string;
      sdp_answer: string;
      video_enabled: boolean;
    }
  | {
      type: 'call_answer';
      call_id: string;
      sdp_answer: string;
    }
  | {
      type: 'ice_candidate';
      call_id: string;
      candidate: WebRtcIceCandidatePayload;
    }
  | {
      type: 'call_reject';
      call_id: string;
      reason?: string;
    }
  | {
      type: 'call_hangup';
      call_id: string;
      reason?: string;
    };

export interface IncomingCallSignalData {
  call_id: string;
  conversation_id: string;
  caller_id: string;
  caller_name?: string;
  sdp_offer: string;
  audio_only: true;
  created_at: string;
}

export interface CallRingingSignalData {
  call_id: string;
  conversation_id: string;
  created_at: string;
}

export interface CallAnsweredSignalData {
  call_id: string;
  conversation_id: string;
  callee_id: string;
  sdp_answer: string;
  answered_at: string;
}

export interface CallRenegotiateOfferSignalData {
  call_id: string;
  conversation_id: string;
  sender_id: string;
  sdp_offer: string;
  video_enabled: boolean;
  created_at: string;
}

export interface CallRenegotiateAnswerSignalData {
  call_id: string;
  conversation_id: string;
  sender_id: string;
  sdp_answer: string;
  video_enabled: boolean;
  answered_at: string;
}

export interface IceCandidateSignalData {
  call_id: string;
  candidate: WebRtcIceCandidatePayload;
}

export interface CallRejectedSignalData {
  call_id: string;
  conversation_id: string;
  rejected_at: string;
  reason?: string;
}

export interface CallEndedSignalData {
  call_id: string;
  conversation_id: string;
  ended_at: string;
  reason?: string;
}

export interface CallErrorSignalData {
  call_id?: string;
  conversation_id?: string;
  message: string;
  code?: string;
}

type VoiceCallServerSignalEnvelope<TType extends string, TData> = {
  type: TType;
  data: TData;
};

export type VoiceCallServerSignal =
  | VoiceCallServerSignalEnvelope<'incoming_call', IncomingCallSignalData>
  | VoiceCallServerSignalEnvelope<'call_ringing', CallRingingSignalData>
  | VoiceCallServerSignalEnvelope<'call_answered', CallAnsweredSignalData>
  | VoiceCallServerSignalEnvelope<'call_renegotiate_offer', CallRenegotiateOfferSignalData>
  | VoiceCallServerSignalEnvelope<'call_renegotiate_answer', CallRenegotiateAnswerSignalData>
  | VoiceCallServerSignalEnvelope<'ice_candidate', IceCandidateSignalData>
  | VoiceCallServerSignalEnvelope<'call_rejected', CallRejectedSignalData>
  | VoiceCallServerSignalEnvelope<'call_ended', CallEndedSignalData>
  | VoiceCallServerSignalEnvelope<'call_error', CallErrorSignalData>;
