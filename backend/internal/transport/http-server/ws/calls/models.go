package calls

import (
	"time"

	"github.com/google/uuid"
)

// Client -> Server event types
const (
	EventCallInvite            = "call_invite"
	EventCallAnswer            = "call_answer"
	EventIceCandidate          = "ice_candidate"
	EventCallReject            = "call_reject"
	EventCallHangup            = "call_hangup"
	EventCallRenegotiateOffer  = "call_renegotiate_offer"
	EventCallRenegotiateAnswer = "call_renegotiate_answer"
)

// ICECandidate mirrors the RTCIceCandidate fields the frontend sends.
type ICECandidate struct {
	Candidate     string `json:"candidate"`
	SDPMid        string `json:"sdpMid"`
	SDPMLineIndex int    `json:"sdpMLineIndex"`
}

// ClientEvent is the envelope for all client-to-server signaling messages.
type ClientEvent struct {
	Type           string       `json:"type"`
	CallID         string       `json:"call_id,omitempty"`
	ConversationID string       `json:"conversation_id,omitempty"`
	SDPOffer       string       `json:"sdp_offer,omitempty"`
	SDPAnswer      string       `json:"sdp_answer,omitempty"`
	AudioOnly      bool         `json:"audio_only,omitempty"`
	VideoEnabled   bool         `json:"video_enabled,omitempty"`
	Candidate      ICECandidate `json:"candidate,omitempty"`
	Reason         string       `json:"reason,omitempty"`
}

// serverEvent is the envelope for all server-to-client signaling messages.
// Each event type has a fixed shape defined below.
type serverEvent struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

// ---- Server -> Client event constructors ----

func newIncomingCallEvent(callID, convID, callerID uuid.UUID, callerName, sdpOffer string, audioOnly bool, createdAt time.Time) *serverEvent {
	return &serverEvent{
		Type: "incoming_call",
		Data: map[string]any{
			"call_id":         callID.String(),
			"conversation_id": convID.String(),
			"caller_id":       callerID.String(),
			"caller_name":     callerName,
			"sdp_offer":       sdpOffer,
			"audio_only":      audioOnly,
			"created_at":      createdAt.UTC().Format(time.RFC3339Nano),
		},
	}
}

func newCallRingingEvent(callID, convID uuid.UUID) *serverEvent {
	return &serverEvent{
		Type: "call_ringing",
		Data: map[string]any{
			"call_id":         callID.String(),
			"conversation_id": convID.String(),
			"created_at":      time.Now().UTC().Format(time.RFC3339Nano),
		},
	}
}

func newCallAnsweredEvent(callID, convID, calleeID uuid.UUID, sdpAnswer string, answeredAt time.Time) *serverEvent {
	return &serverEvent{
		Type: "call_answered",
		Data: map[string]any{
			"call_id":         callID.String(),
			"conversation_id": convID.String(),
			"callee_id":       calleeID.String(),
			"sdp_answer":      sdpAnswer,
			"answered_at":     answeredAt.UTC().Format(time.RFC3339Nano),
		},
	}
}

func newIceCandidateEvent(callID uuid.UUID, candidate ICECandidate) *serverEvent {
	return &serverEvent{
		Type: "ice_candidate",
		Data: map[string]any{
			"call_id":   callID.String(),
			"candidate": candidate,
		},
	}
}

func newCallRenegotiateOfferEvent(callID, convID, senderID uuid.UUID, sdpOffer string, videoEnabled bool, createdAt time.Time) *serverEvent {
	return &serverEvent{
		Type: EventCallRenegotiateOffer,
		Data: map[string]any{
			"call_id":         callID.String(),
			"conversation_id": convID.String(),
			"sender_id":       senderID.String(),
			"sdp_offer":       sdpOffer,
			"video_enabled":   videoEnabled,
			"created_at":      createdAt.UTC().Format(time.RFC3339Nano),
		},
	}
}

func newCallRenegotiateAnswerEvent(callID, convID, senderID uuid.UUID, sdpAnswer string, videoEnabled bool, answeredAt time.Time) *serverEvent {
	return &serverEvent{
		Type: EventCallRenegotiateAnswer,
		Data: map[string]any{
			"call_id":         callID.String(),
			"conversation_id": convID.String(),
			"sender_id":       senderID.String(),
			"sdp_answer":      sdpAnswer,
			"video_enabled":   videoEnabled,
			"answered_at":     answeredAt.UTC().Format(time.RFC3339Nano),
		},
	}
}

func newCallRejectedEvent(callID, convID uuid.UUID, reason string, rejectedAt time.Time) *serverEvent {
	return &serverEvent{
		Type: "call_rejected",
		Data: map[string]any{
			"call_id":         callID.String(),
			"conversation_id": convID.String(),
			"rejected_at":     rejectedAt.UTC().Format(time.RFC3339Nano),
			"reason":          reason,
		},
	}
}

func newCallEndedEvent(callID, convID uuid.UUID, reason string, endedAt time.Time) *serverEvent {
	return &serverEvent{
		Type: "call_ended",
		Data: map[string]any{
			"call_id":         callID.String(),
			"conversation_id": convID.String(),
			"ended_at":        endedAt.UTC().Format(time.RFC3339Nano),
			"reason":          reason,
		},
	}
}

func newCallErrorEvent(callID, convID uuid.UUID, message, code string) *serverEvent {
	return &serverEvent{
		Type: "call_error",
		Data: map[string]any{
			"call_id":         callID.String(),
			"conversation_id": convID.String(),
			"message":         message,
			"code":            code,
		},
	}
}
