package calls

import (
	"testing"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type capturedCallSignal struct {
	userID string
	event  any
}

func newTestCallServer(t *testing.T) (*Server, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, *[]capturedCallSignal) {
	t.Helper()

	callID := uuid.New()
	convID := uuid.New()
	callerID := uuid.New()
	calleeID := uuid.New()
	captured := make([]capturedCallSignal, 0)

	server := NewServer(zap.NewNop(), []byte("test-signing-key"), nil, nil, nil, TURNConfig{})
	server.sendToUserFn = func(userID string, event any) {
		captured = append(captured, capturedCallSignal{userID: userID, event: event})
	}
	server.state.add(&activeCall{
		id:             callID,
		conversationID: convID,
		callerID:       callerID,
		calleeID:       calleeID,
		audioOnly:      true,
		isActive:       true,
	})

	return server, callID, convID, callerID, calleeID, &captured
}

func TestHandleCallRenegotiateOfferForwardsToOtherParticipant(t *testing.T) {
	server, callID, convID, callerID, calleeID, captured := newTestCallServer(t)

	err := server.handleWSEvent(t.Context(), callerID, ClientEvent{
		Type:         EventCallRenegotiateOffer,
		CallID:       callID.String(),
		SDPOffer:     "video-offer-sdp",
		VideoEnabled: true,
	}, zap.NewNop())
	if err != nil {
		t.Fatalf("handleWSEvent returned error: %v", err)
	}

	if len(*captured) != 1 {
		t.Fatalf("expected one forwarded signal, got %d", len(*captured))
	}
	if (*captured)[0].userID != calleeID.String() {
		t.Fatalf("expected signal to callee %s, got %s", calleeID, (*captured)[0].userID)
	}

	event, ok := (*captured)[0].event.(*serverEvent)
	if !ok {
		t.Fatalf("expected *serverEvent, got %T", (*captured)[0].event)
	}
	if event.Type != EventCallRenegotiateOffer {
		t.Fatalf("expected %s event, got %s", EventCallRenegotiateOffer, event.Type)
	}

	data, ok := event.Data.(map[string]any)
	if !ok {
		t.Fatalf("expected map data, got %T", event.Data)
	}

	if data["call_id"] != callID.String() {
		t.Fatalf("expected call_id %s, got %v", callID, data["call_id"])
	}
	if data["conversation_id"] != convID.String() {
		t.Fatalf("expected conversation_id %s, got %v", convID, data["conversation_id"])
	}
	if data["sender_id"] != callerID.String() {
		t.Fatalf("expected sender_id %s, got %v", callerID, data["sender_id"])
	}
	if data["sdp_offer"] != "video-offer-sdp" {
		t.Fatalf("expected sdp_offer to be forwarded, got %v", data["sdp_offer"])
	}
	if data["video_enabled"] != true {
		t.Fatalf("expected video_enabled true, got %v", data["video_enabled"])
	}
}

func TestHandleCallRenegotiateAnswerForwardsToOtherParticipant(t *testing.T) {
	server, callID, _, callerID, calleeID, captured := newTestCallServer(t)

	err := server.handleWSEvent(t.Context(), calleeID, ClientEvent{
		Type:         EventCallRenegotiateAnswer,
		CallID:       callID.String(),
		SDPAnswer:    "video-answer-sdp",
		VideoEnabled: false,
	}, zap.NewNop())
	if err != nil {
		t.Fatalf("handleWSEvent returned error: %v", err)
	}

	if len(*captured) != 1 {
		t.Fatalf("expected one forwarded signal, got %d", len(*captured))
	}
	if (*captured)[0].userID != callerID.String() {
		t.Fatalf("expected signal to caller %s, got %s", callerID, (*captured)[0].userID)
	}

	event, ok := (*captured)[0].event.(*serverEvent)
	if !ok {
		t.Fatalf("expected *serverEvent, got %T", (*captured)[0].event)
	}
	if event.Type != EventCallRenegotiateAnswer {
		t.Fatalf("expected %s event, got %s", EventCallRenegotiateAnswer, event.Type)
	}

	data, ok := event.Data.(map[string]any)
	if !ok {
		t.Fatalf("expected map data, got %T", event.Data)
	}
	if data["sender_id"] != calleeID.String() {
		t.Fatalf("expected sender_id %s, got %v", calleeID, data["sender_id"])
	}
	if data["sdp_answer"] != "video-answer-sdp" {
		t.Fatalf("expected sdp_answer to be forwarded, got %v", data["sdp_answer"])
	}
	if data["video_enabled"] != false {
		t.Fatalf("expected video_enabled false, got %v", data["video_enabled"])
	}
}

func TestHandleCallRenegotiateOfferIgnoresNonParticipant(t *testing.T) {
	server, callID, _, _, _, captured := newTestCallServer(t)

	err := server.handleWSEvent(t.Context(), uuid.New(), ClientEvent{
		Type:         EventCallRenegotiateOffer,
		CallID:       callID.String(),
		SDPOffer:     "video-offer-sdp",
		VideoEnabled: true,
	}, zap.NewNop())
	if err != nil {
		t.Fatalf("handleWSEvent returned error: %v", err)
	}

	if len(*captured) != 0 {
		t.Fatalf("expected no forwarded signals, got %d", len(*captured))
	}
}

func TestHandleCallRenegotiateAnswerRequiresSDP(t *testing.T) {
	server, callID, _, callerID, _, _ := newTestCallServer(t)

	err := server.handleWSEvent(t.Context(), callerID, ClientEvent{
		Type:   EventCallRenegotiateAnswer,
		CallID: callID.String(),
	}, zap.NewNop())
	if err == nil {
		t.Fatal("expected missing SDP answer to return an error")
	}
}
