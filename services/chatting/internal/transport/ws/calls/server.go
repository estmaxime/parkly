// Package calls serves the call-signaling WebSocket, /v1/calls/ws: it relays
// WebRTC offers, answers and ICE candidates between the two participants of a
// conversation (api/openapi.yaml's CallClientFrame and CallServerFrame). The
// media itself never passes through this service.
package calls

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.opentelemetry.io/otel/attribute"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
	"github.com/estmaxime/parkly/services/chatting/internal/service/errs"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/oapi"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/ws/session"
)

const (
	// ringTimeout is how long a call rings before it ends with no_answer.
	ringTimeout = 25 * time.Second

	reasonDeclined     = "declined"
	reasonCompleted    = "completed"
	reasonNoAnswer     = "no_answer"
	reasonDisconnected = "disconnected"
)

// errNoCaller means the socket route ran without its JWTAuthFromQuery middleware.
var errNoCaller = echo.NewHTTPError(http.StatusUnauthorized, "Sign in to do this.")

// ConversationAccessor returns a conversation the caller may see.
type ConversationAccessor interface {
	Get(ctx context.Context, convID, callerID uuid.UUID) (*aggregate.Conversation, error)
}

// UserService is the user service, asked for display names.
type UserService interface {
	DisplayName(ctx context.Context, userID uuid.UUID) (string, error)
}

// Server serves the call socket.
type Server struct {
	hub           *session.Hub
	frames        *session.FrameValidator
	conversations ConversationAccessor
	userService   UserService
	calls         *callStore
	counter       observability.Counter
	l             *zap.Logger
}

// NewServer returns a Server; spec is the service's API spec, whose
// CallClientFrame schemas check every client frame.
func NewServer(l *zap.Logger, spec *openapi3.T, conversations ConversationAccessor, userService UserService) (*Server, error) {
	frames, err := session.NewFrameValidator(spec, "CallClientFrame")
	if err != nil {
		return nil, fmt.Errorf("call frames: %w", err)
	}

	return &Server{
		hub:           session.NewHub("calls", l),
		frames:        frames,
		conversations: conversations,
		userService:   userService,
		calls:         newCallStore(),
		counter:       observability.NewCounter("parkly.calls", "Number of calls that rang, were answered or got no answer."),
		l:             l.With(zap.String("socket", "calls")),
	}, nil
}

// Handle upgrades GET /v1/calls/ws for the signed-in user and serves the
// socket until it closes. JWTAuthFromQuery must run first.
func (s *Server) Handle(c echo.Context) error {
	userID, ok := auth.UserIDFromContext(c.Request().Context())
	if !ok {
		return errNoCaller
	}

	return s.hub.Serve(c, userID, session.Handlers{
		Opened:   func(context.Context, uuid.UUID) {},
		Received: s.received,
		Closed:   s.closed,
	})
}

// Shutdown stops ringing calls and closes every call socket.
func (s *Server) Shutdown(ctx context.Context) error {
	s.calls.stopAll()

	return s.hub.Shutdown(ctx) //nolint:wrapcheck // the closer names the step
}

// received handles one client frame. The spec's call_error has no code for a
// malformed frame, so those are logged and dropped, as the monolith did.
func (s *Server) received(ctx context.Context, userID uuid.UUID, data []byte) {
	frameType, err := s.frames.Validate(data)
	if err != nil {
		s.log(ctx).Info("call frame dropped", zap.String("user_id", userID.String()), zap.Error(err))

		return
	}

	ctx, end := s.hub.StartFrame(ctx, frameType)
	err = s.dispatch(ctx, userID, frameType, data)

	switch {
	case err == nil:
		end(nil)
	case isInternal(err):
		s.log(ctx).Error("call frame failed",
			zap.String("type", frameType), zap.String("user_id", userID.String()), zap.Error(err))
		end(err)
	default:
		s.log(ctx).Info("call frame dropped",
			zap.String("type", frameType), zap.String("user_id", userID.String()), zap.Error(err))
		end(nil)
	}
}

// isInternal reports whether err is this service's fault rather than the client's.
func isInternal(err error) bool {
	var appErr *errs.AppError

	return errors.Is(err, errs.ErrorInternal) || (!errors.As(err, &appErr) && !errors.Is(err, session.ErrInvalidFrame))
}

// log returns the logger of the socket's request, or the server's own outside one.
func (s *Server) log(ctx context.Context) *zap.Logger {
	if l, ok := logger.FromCtx(ctx); ok {
		return l.With(zap.String("socket", "calls"))
	}

	return s.l
}

func (s *Server) dispatch(ctx context.Context, userID uuid.UUID, frameType string, data []byte) error {
	switch frameType {
	case string(oapi.CallInvite):
		return handle(ctx, userID, data, s.invite)
	case string(oapi.CallAnswer):
		return handle(ctx, userID, data, s.answer)
	case string(oapi.CallIceCandidateFrameTypeIceCandidate):
		return handle(ctx, userID, data, s.iceCandidate)
	case string(oapi.CallReject):
		return handle(ctx, userID, data, s.reject)
	case string(oapi.CallHangup):
		return handle(ctx, userID, data, s.hangup)
	case string(oapi.CallRenegotiateOfferFrameTypeCallRenegotiateOffer):
		return handle(ctx, userID, data, s.renegotiateOffer)
	case string(oapi.CallRenegotiateAnswerFrameTypeCallRenegotiateAnswer):
		return handle(ctx, userID, data, s.renegotiateAnswer)
	default:
		// The validator only lets through the types the spec maps.
		return fmt.Errorf("%w: unsupported frame type %q", session.ErrInvalidFrame, frameType)
	}
}

// handle decodes a validated frame into its generated type and runs fn.
func handle[T any](ctx context.Context, userID uuid.UUID, data []byte, fn func(context.Context, uuid.UUID, T) error) error {
	var frame T
	if err := json.Unmarshal(data, &frame); err != nil {
		return fmt.Errorf("%w: %w", session.ErrInvalidFrame, err)
	}

	return fn(ctx, userID, frame)
}

// invite starts a call: the callee gets incoming_call, the caller call_ringing.
func (s *Server) invite(ctx context.Context, callerID uuid.UUID, frame oapi.CallInviteFrame) error {
	conv, err := s.conversations.Get(ctx, frame.ConversationId, callerID)
	if err != nil {
		code, message := oapi.CallErrorFrameDataCodeNotAllowed, "Only conversation participants can place a call."
		if !errors.Is(err, errs.ErrorNotParticipant) && !errors.Is(err, errs.ErrorConversationNotFound) {
			code, message = oapi.CallErrorFrameDataCodeInternalError, "The call could not be placed. Try again later."
		}

		s.hub.Send(callerID, callErrorFrame(frame.CallId, &frame.ConversationId, code, message), nil)

		return err //nolint:wrapcheck // logged by received
	}

	calleeID := conv.OtherParticipant(entity.UserID(callerID)).UUID()

	callerName, err := s.userService.DisplayName(ctx, callerID)
	if err != nil {
		s.log(ctx).Warn("caller name unavailable", zap.String("user_id", callerID.String()), zap.Error(err))

		callerName = ""
	}

	call := &activeCall{
		id:             frame.CallId,
		conversationID: frame.ConversationId,
		callerID:       callerID,
		calleeID:       calleeID,
		answered:       false,
		ringTimer:      nil,
	}

	if !s.calls.add(call, ringTimeout, s.ringTimedOut) {
		s.hub.Send(callerID, callErrorFrame(frame.CallId, &frame.ConversationId, oapi.CallErrorFrameDataCodeBusy,
			"This conversation already has a call."), nil)

		return nil
	}

	s.countCall(ctx, "ringing")

	now := time.Now()
	audioOnly := frame.AudioOnly != nil && *frame.AudioOnly

	s.hub.Send(calleeID, incomingCallFrame(*call, strings.TrimSpace(callerName), frame.SdpOffer, audioOnly, now), nil)
	s.hub.Send(callerID, ringingFrame(*call, now), nil)

	return nil
}

// answer connects a ringing call: the caller gets call_answered.
func (s *Server) answer(ctx context.Context, calleeID uuid.UUID, frame oapi.CallAnswerFrame) error {
	call, ok := s.calls.answer(frame.CallId, calleeID)
	if !ok {
		existing, found := s.calls.get(frame.CallId)
		if !found {
			s.hub.Send(calleeID, callErrorFrame(frame.CallId, nil, oapi.CallErrorFrameDataCodeNotFound,
				"The call does not exist or has ended."), nil)

			return nil
		}

		s.hub.Send(calleeID, callErrorFrame(frame.CallId, &existing.conversationID, oapi.CallErrorFrameDataCodeNotAllowed,
			"Only the callee can answer a ringing call."), nil)

		return nil
	}

	s.countCall(ctx, "answered")
	s.hub.Send(call.callerID, answeredFrame(call, frame.SdpAnswer, time.Now()), nil)

	return nil
}

// iceCandidate relays a candidate to the other participant. Frames for calls
// that ended, or that the sender isn't part of, are dropped.
func (s *Server) iceCandidate(_ context.Context, senderID uuid.UUID, frame oapi.CallIceCandidateFrame) error {
	if call, ok := s.participantCall(frame.CallId, senderID); ok {
		s.hub.Send(call.otherParticipant(senderID), iceCandidateFrame(call.id, frame.Candidate), nil)
	}

	return nil
}

func (s *Server) renegotiateOffer(_ context.Context, senderID uuid.UUID, frame oapi.CallRenegotiateOfferFrame) error {
	if call, ok := s.participantCall(frame.CallId, senderID); ok {
		s.hub.Send(call.otherParticipant(senderID),
			renegotiateOfferFrame(call, senderID, frame.SdpOffer, frame.VideoEnabled, time.Now()), nil)
	}

	return nil
}

func (s *Server) renegotiateAnswer(_ context.Context, senderID uuid.UUID, frame oapi.CallRenegotiateAnswerFrame) error {
	if call, ok := s.participantCall(frame.CallId, senderID); ok {
		s.hub.Send(call.otherParticipant(senderID),
			renegotiateAnswerFrame(call, senderID, frame.SdpAnswer, frame.VideoEnabled, time.Now()), nil)
	}

	return nil
}

// reject ends the call: the other participant gets call_rejected.
func (s *Server) reject(_ context.Context, userID uuid.UUID, frame oapi.CallRejectFrame) error {
	if call, ok := s.calls.remove(frame.CallId, userID, false); ok {
		s.hub.Send(call.otherParticipant(userID), rejectedFrame(call, reasonOr(frame.Reason, reasonDeclined), time.Now()), nil)
	}

	return nil
}

// hangup ends the call: the other participant gets call_ended.
func (s *Server) hangup(_ context.Context, userID uuid.UUID, frame oapi.CallHangupFrame) error {
	if call, ok := s.calls.remove(frame.CallId, userID, false); ok {
		s.hub.Send(call.otherParticipant(userID), endedFrame(call, reasonOr(frame.Reason, reasonCompleted), time.Now()), nil)
	}

	return nil
}

// closed ends the calls of a user whose socket closed.
func (s *Server) closed(_ context.Context, userID uuid.UUID) {
	for _, callID := range s.calls.callsOf(userID) {
		if call, ok := s.calls.remove(callID, userID, false); ok {
			s.hub.Send(call.otherParticipant(userID), endedFrame(call, reasonDisconnected, time.Now()), nil)
		}
	}
}

// ringTimedOut ends a call nobody answered in time.
func (s *Server) ringTimedOut(callID uuid.UUID) {
	call, ok := s.calls.remove(callID, uuid.Nil, true)
	if !ok {
		return
	}

	s.countCall(context.Background(), reasonNoAnswer)

	frame := endedFrame(call, reasonNoAnswer, time.Now())
	s.hub.Send(call.callerID, frame, nil)
	s.hub.Send(call.calleeID, frame, nil)
}

func (s *Server) countCall(ctx context.Context, state string) {
	s.counter.Add(ctx, attribute.String("state", state))
}

// participantCall returns the call if userID takes part in it.
func (s *Server) participantCall(callID, userID uuid.UUID) (activeCall, bool) {
	call, ok := s.calls.get(callID)
	if !ok || !call.isParticipant(userID) {
		return activeCall{}, false
	}

	return call, true
}

// reasonOr returns the trimmed reason, or fallback when there is none.
func reasonOr(reason *string, fallback string) string {
	if reason == nil || strings.TrimSpace(*reason) == "" {
		return fallback
	}

	return strings.TrimSpace(*reason)
}
