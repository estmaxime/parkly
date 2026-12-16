package calls

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PureTeamLead/parkly/internal/application"
	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/infrastructure/token"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/ws/session"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"golang.org/x/net/websocket"
)

var _ ConversationGetter = (*application.ConversationService)(nil)

// ConversationGetter verifies that a user is a member of a conversation and returns it.
type ConversationGetter interface {
	GetConversation(ctx context.Context, convID, requesterID uuid.UUID) (*aggregate.Conversation, error)
}

// UserProvider looks up user display names for the incoming_call notification.
type UserProvider interface {
	GetUserByID(ctx context.Context, id uuid.UUID) (*appdto.User, error)
}

// CallPersister writes call records to the database.
type CallPersister interface {
	CreateCall(ctx context.Context, callID, callerID, calleeID, conversationID uuid.UUID, audioOnly bool) error
	MarkAnswered(ctx context.Context, callID uuid.UUID) error
	MarkEnded(ctx context.Context, callID uuid.UUID, reason string) error
}

type TURNConfig struct {
	Enabled    bool
	URL        string
	Username   string
	Credential string
}

type ICEServer struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

type noopCallPersister struct{}

func (noopCallPersister) CreateCall(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, bool) error {
	return nil
}

func (noopCallPersister) MarkAnswered(context.Context, uuid.UUID) error {
	return nil
}

func (noopCallPersister) MarkEnded(context.Context, uuid.UUID, string) error {
	return nil
}

// Server manages the WebRTC signaling WebSocket at /api/calls/ws.
type Server struct {
	hub          *session.Hub
	state        *callStateStore
	convGetter   ConversationGetter
	userProvider UserProvider
	callSvc      CallPersister
	turn         TURNConfig
	signingKey   []byte
	sendToUserFn func(userID string, event any)
	l            *zap.Logger
}

func NewServer(
	l *zap.Logger,
	signingKey []byte,
	convGetter ConversationGetter,
	userProvider UserProvider,
	callSvc CallPersister,
	turn TURNConfig,
) *Server {
	if callSvc == nil {
		callSvc = noopCallPersister{}
	}

	return &Server{
		hub:          session.NewHub(l, "calls"),
		state:        newCallStateStore(),
		convGetter:   convGetter,
		userProvider: userProvider,
		callSvc:      callSvc,
		turn:         turn,
		signingKey:   signingKey,
		l:            l,
	}
}

// InitEndpoint registers GET /calls/ws on the provided Echo group.
func (s *Server) InitEndpoint(api *echo.Group) {
	api.GET("/calls/ws", s.handleWS)
}

func (s *Server) GetICEServers(c echo.Context) error {
	return c.JSON(http.StatusOK, response.NewOkResponse("ice servers fetched", s.iceServers()))
}

// Stop closes every active connection during graceful shutdown.
func (s *Server) Stop() {
	s.hub.DisconnectAll()
	s.l.Info("calls ws server stopped")
}

func (s *Server) handleWS(c echo.Context) error {
	logging := s.l.With(zap.String("usecase", "CallsWebSocket"))

	rawToken := strings.TrimSpace(c.QueryParam("token"))
	if rawToken == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing token query parameter"})
	}

	claims, err := token.ValidateAccessToken(rawToken, s.signingKey)
	if err != nil {
		logging.Warn("calls ws auth failed", zap.Error(err))
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid or expired token"})
	}

	ctx := utils.WithUserID(c.Request().Context(), claims.UserID)
	ctx = utils.WithUserRole(ctx, claims.Role)
	c.SetRequest(c.Request().WithContext(ctx))

	userID := claims.UserID

	wsUpgrader := websocket.Server{
		Handshake: func(_ *websocket.Config, _ *http.Request) error { return nil },
		Handler: func(conn *websocket.Conn) {
			client := s.hub.Connect(userID.String(), conn)

			logging.Info("calls ws client connected", zap.String("user_id", userID.String()))

			defer func() {
				if s.hub.Disconnect(client) {
					s.handleDisconnect(userID)
				}
				logging.Info("calls ws client disconnected", zap.String("user_id", userID.String()))
			}()

			for {
				var event ClientEvent
				if err = websocket.JSON.Receive(conn, &event); err != nil {
					logging.Warn("calls ws receive failed",
						zap.Error(err),
						zap.String("user_id", userID.String()),
					)
					return
				}

				if err = s.handleWSEvent(ctx, userID, event, logging); err != nil {
					logging.Warn("calls ws event failed",
						zap.Error(err),
						zap.String("type", event.Type),
						zap.String("user_id", userID.String()),
					)
				}
			}
		},
	}
	wsUpgrader.ServeHTTP(c.Response(), c.Request())
	return nil
}

func (s *Server) iceServers() []ICEServer {
	servers := []ICEServer{
		{URLs: []string{"stun:stun.l.google.com:19302"}},
	}

	if s.turn.Enabled && strings.TrimSpace(s.turn.URL) != "" {
		servers = append(servers, ICEServer{
			Credential: strings.TrimSpace(s.turn.Credential),
			URLs:       []string{strings.TrimSpace(s.turn.URL)},
			Username:   strings.TrimSpace(s.turn.Username),
		})
	}

	return servers
}

func (s *Server) handleWSEvent(ctx context.Context, userID uuid.UUID, event ClientEvent, log *zap.Logger) error {
	switch strings.ToLower(strings.TrimSpace(event.Type)) {
	case EventCallInvite:
		return s.handleCallInvite(ctx, userID, event, log)
	case EventCallAnswer:
		return s.handleCallAnswer(ctx, userID, event, log)
	case EventIceCandidate:
		return s.handleIceCandidate(ctx, userID, event, log)
	case EventCallReject:
		return s.handleCallReject(ctx, userID, event, log)
	case EventCallHangup:
		return s.handleCallHangup(ctx, userID, event, log)
	case EventCallRenegotiateOffer:
		return s.handleCallRenegotiateOffer(userID, event, log)
	case EventCallRenegotiateAnswer:
		return s.handleCallRenegotiateAnswer(userID, event, log)
	default:
		log.Warn("calls ws unsupported event", zap.String("type", event.Type))
		return fmt.Errorf("unsupported event type: %s", event.Type)
	}
}

func (s *Server) sendToUser(userID string, event any) {
	if s.sendToUserFn != nil {
		s.sendToUserFn(userID, event)
		return
	}

	s.hub.SendToUser(userID, event)
}

func (s *Server) handleCallInvite(ctx context.Context, callerID uuid.UUID, event ClientEvent, log *zap.Logger) error {
	callID, err := parseUUID(event.CallID, "call_id")
	if err != nil {
		return err
	}
	convID, err := parseUUID(event.ConversationID, "conversation_id")
	if err != nil {
		return err
	}
	if strings.TrimSpace(event.SDPOffer) == "" {
		return fmt.Errorf("sdp_offer is required")
	}

	// Verify caller is in conversation and derive callee.
	conv, err := s.convGetter.GetConversation(ctx, convID, callerID)
	if err != nil {
		s.hub.SendToUser(callerID.String(), newCallErrorEvent(callID, convID,
			"Only conversation participants can place a call.", "not_allowed"))
		return err
	}
	calleeID := conv.OtherParticipant(entity.UserID(callerID)).UUID()

	// Reject if conversation already has an active call.
	if _, busy := s.state.getByConversation(convID); busy {
		s.hub.SendToUser(callerID.String(), newCallErrorEvent(callID, convID,
			"This conversation already has an active call.", "busy"))
		return nil
	}

	// Look up caller display name.
	callerName := "Unknown"
	if user, uerr := s.userProvider.GetUserByID(ctx, callerID); uerr == nil {
		callerName = strings.TrimSpace(user.Firstname + " " + user.Lastname)
	}

	// Persist call record.
	if err = s.callSvc.CreateCall(ctx, callID, callerID, calleeID, convID, event.AudioOnly); err != nil {
		log.Error("calls: failed to persist call", zap.Error(err))
		s.hub.SendToUser(callerID.String(), newCallErrorEvent(callID, convID,
			"Failed to create call.", "internal_error"))
		return err
	}

	// Register in-memory state with ring timeout.
	now := time.Now()
	ac := &activeCall{
		id:             callID,
		conversationID: convID,
		callerID:       callerID,
		calleeID:       calleeID,
		sdpOffer:       event.SDPOffer,
		audioOnly:      event.AudioOnly,
		createdAt:      now,
	}
	ac.ringTimer = time.AfterFunc(ringTimeout, func() {
		s.handleRingTimeout(callID, convID, callerID, calleeID)
	})
	s.state.add(ac)

	// Notify callee (may be offline; that is fine — push notifications handle wakeup).
	s.hub.SendToUser(
		calleeID.String(),
		newIncomingCallEvent(callID, convID, callerID, callerName, event.SDPOffer, event.AudioOnly, now),
	)

	// Confirm ringing to caller.
	s.hub.SendToUser(callerID.String(), newCallRingingEvent(callID, convID))

	log.Info("call invite sent",
		zap.String("call_id", callID.String()),
		zap.String("caller_id", callerID.String()),
		zap.String("callee_id", calleeID.String()),
	)
	return nil
}

func (s *Server) handleCallAnswer(ctx context.Context, calleeID uuid.UUID, event ClientEvent, log *zap.Logger) error {
	callID, err := parseUUID(event.CallID, "call_id")
	if err != nil {
		return err
	}
	if strings.TrimSpace(event.SDPAnswer) == "" {
		return fmt.Errorf("sdp_answer is required")
	}

	call, exists := s.state.getByCallID(callID)
	if !exists {
		s.hub.SendToUser(calleeID.String(), newCallErrorEvent(callID, uuid.Nil,
			"Call not found or already ended.", "not_found"))
		return nil
	}
	if call.calleeID != calleeID {
		s.hub.SendToUser(calleeID.String(), newCallErrorEvent(callID, call.conversationID,
			"Only the intended callee can answer this call.", "not_allowed"))
		return nil
	}

	now := time.Now()
	s.state.markActive(callID)
	_ = s.callSvc.MarkAnswered(ctx, callID)

	s.hub.SendToUser(call.callerID.String(), newCallAnsweredEvent(callID, call.conversationID, calleeID, event.SDPAnswer, now))

	log.Info("call answered",
		zap.String("call_id", callID.String()),
		zap.String("callee_id", calleeID.String()),
	)
	return nil
}

func (s *Server) handleIceCandidate(_ context.Context, senderID uuid.UUID, event ClientEvent, _ *zap.Logger) error {
	callID, err := parseUUID(event.CallID, "call_id")
	if err != nil {
		return err
	}

	call, exists := s.state.getByCallID(callID)
	if !exists {
		return nil // call already ended; drop silently
	}

	if call.callerID != senderID && call.calleeID != senderID {
		return nil // not a participant; drop silently
	}

	otherID := call.otherParticipant(senderID)
	s.hub.SendToUser(otherID.String(), newIceCandidateEvent(callID, event.Candidate))
	return nil
}

func (s *Server) handleCallRenegotiateOffer(senderID uuid.UUID, event ClientEvent, log *zap.Logger) error {
	callID, err := parseUUID(event.CallID, "call_id")
	if err != nil {
		return err
	}
	if strings.TrimSpace(event.SDPOffer) == "" {
		return fmt.Errorf("sdp_offer is required")
	}

	call, exists := s.state.getByCallID(callID)
	if !exists {
		return nil
	}
	if call.callerID != senderID && call.calleeID != senderID {
		return nil
	}

	otherID := call.otherParticipant(senderID)
	s.sendToUser(
		otherID.String(),
		newCallRenegotiateOfferEvent(
			callID,
			call.conversationID,
			senderID,
			event.SDPOffer,
			event.VideoEnabled,
			time.Now(),
		),
	)

	log.Info("call renegotiation offer forwarded",
		zap.String("call_id", callID.String()),
		zap.String("sender_id", senderID.String()),
		zap.Bool("video_enabled", event.VideoEnabled),
	)
	return nil
}

func (s *Server) handleCallRenegotiateAnswer(senderID uuid.UUID, event ClientEvent, log *zap.Logger) error {
	callID, err := parseUUID(event.CallID, "call_id")
	if err != nil {
		return err
	}
	if strings.TrimSpace(event.SDPAnswer) == "" {
		return fmt.Errorf("sdp_answer is required")
	}

	call, exists := s.state.getByCallID(callID)
	if !exists {
		return nil
	}
	if call.callerID != senderID && call.calleeID != senderID {
		return nil
	}

	otherID := call.otherParticipant(senderID)
	s.sendToUser(
		otherID.String(),
		newCallRenegotiateAnswerEvent(
			callID,
			call.conversationID,
			senderID,
			event.SDPAnswer,
			event.VideoEnabled,
			time.Now(),
		),
	)

	log.Info("call renegotiation answer forwarded",
		zap.String("call_id", callID.String()),
		zap.String("sender_id", senderID.String()),
		zap.Bool("video_enabled", event.VideoEnabled),
	)
	return nil
}

func (s *Server) handleCallReject(ctx context.Context, rejecterID uuid.UUID, event ClientEvent, log *zap.Logger) error {
	callID, err := parseUUID(event.CallID, "call_id")
	if err != nil {
		return err
	}

	call, exists := s.state.getByCallID(callID)
	if !exists {
		return nil
	}
	if call.callerID != rejecterID && call.calleeID != rejecterID {
		return nil
	}

	reason := strings.TrimSpace(event.Reason)
	if reason == "" {
		reason = "declined"
	}

	now := time.Now()
	otherID := call.otherParticipant(rejecterID)

	s.state.remove(callID)
	_ = s.callSvc.MarkEnded(ctx, callID, reason)

	s.hub.SendToUser(otherID.String(), newCallRejectedEvent(callID, call.conversationID, reason, now))

	log.Info("call rejected",
		zap.String("call_id", callID.String()),
		zap.String("rejecter_id", rejecterID.String()),
		zap.String("reason", reason),
	)
	return nil
}

func (s *Server) handleCallHangup(ctx context.Context, hangingUpID uuid.UUID, event ClientEvent, log *zap.Logger) error {
	callID, err := parseUUID(event.CallID, "call_id")
	if err != nil {
		return err
	}

	call, exists := s.state.getByCallID(callID)
	if !exists {
		return nil
	}
	if call.callerID != hangingUpID && call.calleeID != hangingUpID {
		return nil
	}

	reason := strings.TrimSpace(event.Reason)
	if reason == "" {
		reason = "completed"
	}

	now := time.Now()
	otherID := call.otherParticipant(hangingUpID)

	s.state.remove(callID)
	_ = s.callSvc.MarkEnded(ctx, callID, reason)

	s.hub.SendToUser(otherID.String(), newCallEndedEvent(callID, call.conversationID, reason, now))

	log.Info("call ended",
		zap.String("call_id", callID.String()),
		zap.String("hanging_up_id", hangingUpID.String()),
		zap.String("reason", reason),
	)
	return nil
}

// handleDisconnect emits call_ended to the other participant if a user disconnects unexpectedly.
func (s *Server) handleDisconnect(userID uuid.UUID) {
	callID, ok := s.state.getUserCall(userID)
	if !ok {
		return
	}

	call, exists := s.state.getByCallID(callID)
	if !exists {
		return
	}

	now := time.Now()
	otherID := call.otherParticipant(userID)

	s.state.remove(callID)
	_ = s.callSvc.MarkEnded(context.Background(), callID, "disconnected")

	s.hub.SendToUser(otherID.String(), newCallEndedEvent(callID, call.conversationID, "disconnected", now))

	s.l.Info("call ended by disconnect",
		zap.String("call_id", callID.String()),
		zap.String("disconnected_user_id", userID.String()),
	)
}

// handleRingTimeout fires when a call is not answered within ringTimeout.
func (s *Server) handleRingTimeout(callID, convID, callerID, calleeID uuid.UUID) {
	// state.remove is idempotent — if the call was already answered or rejected the no-op is safe.
	call, exists := s.state.getByCallID(callID)
	if !exists || call.isActive {
		return
	}

	now := time.Now()
	s.state.remove(callID)
	_ = s.callSvc.MarkEnded(context.Background(), callID, "no_answer")

	s.hub.SendToUser(callerID.String(), newCallEndedEvent(callID, convID, "no_answer", now))
	s.hub.SendToUser(calleeID.String(), newCallEndedEvent(callID, convID, "no_answer", now))

	s.l.Info("call expired (no answer)",
		zap.String("call_id", callID.String()),
		zap.String("caller_id", callerID.String()),
	)
}

func parseUUID(raw, field string) (uuid.UUID, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return uuid.Nil, fmt.Errorf("%s is required", field)
	}
	id, err := uuid.Parse(trimmed)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s must be a valid UUID", field)
	}
	return id, nil
}
