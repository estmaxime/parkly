package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/chatting/internal/service/errs"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/oapi"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/ws/session"
)

// internalErrorMessage replaces the text of errors the client shouldn't see.
const internalErrorMessage = "Something went wrong. Try again later."

// received handles one client frame. A frame that fails gets an error frame
// back; the socket stays open.
func (s *Server) received(ctx context.Context, userID uuid.UUID, data []byte) {
	frameType, err := s.frames.Validate(data)
	if err != nil {
		s.hub.Send(userID, errorFrame(err.Error(), clientMessageIDOf(data)), nil)

		return
	}

	ctx, end := s.hub.StartFrame(ctx, frameType)

	err = s.dispatch(ctx, userID, frameType, data)
	if err == nil {
		end(nil)

		return
	}

	message, ok := clientMessage(err)
	if ok {
		end(nil)
	} else {
		s.log(ctx).Error("chat frame failed",
			zap.String("type", frameType), zap.String("user_id", userID.String()), zap.Error(err))
		end(err)

		message = internalErrorMessage
	}

	s.hub.Send(userID, errorFrame(message, clientMessageIDOf(data)), nil)
}

func (s *Server) dispatch(ctx context.Context, userID uuid.UUID, frameType string, data []byte) error {
	switch frameType {
	case string(oapi.SendMessage):
		return handle(ctx, userID, data, s.sendMessage)
	case string(oapi.Ping):
		s.hub.Send(userID, pongFrame(time.Now()), nil)

		return nil
	case string(oapi.EditMessage):
		return handle(ctx, userID, data, s.editMessage)
	case string(oapi.DeleteMessage):
		return handle(ctx, userID, data, s.deleteMessage)
	case string(oapi.MarkRead):
		return handle(ctx, userID, data, s.markRead)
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

// sendMessage stores the message, acks it to the sender with message_sent
// (repeats included, so a resend after a lost ack still gets one) and pushes
// a new one to the recipient.
func (s *Server) sendMessage(ctx context.Context, userID uuid.UUID, frame oapi.ChatSendMessageFrame) error {
	sent, err := s.messages.Send(ctx, frame.ConversationId, userID, frame.Content, frame.ClientMessageId)
	if err != nil {
		return err //nolint:wrapcheck // turned into an error frame
	}

	s.hub.Send(userID, messageSentFrame(sent.Message, frame.ClientMessageId), nil)

	if sent.Created {
		s.NewMessage(sent.Message, sent.RecipientID)
	}

	return nil
}

func (s *Server) editMessage(ctx context.Context, userID uuid.UUID, frame oapi.ChatEditMessageFrame) error {
	edited, err := s.messages.Edit(ctx, frame.MessageId, userID, frame.Content)
	if err != nil {
		return err //nolint:wrapcheck // turned into an error frame
	}

	s.hub.Send(edited.NotifyID, editedMessageFrame(edited.Message), nil)

	return nil
}

func (s *Server) deleteMessage(ctx context.Context, userID uuid.UUID, frame oapi.ChatDeleteMessageFrame) error {
	deleted, err := s.messages.Delete(ctx, frame.MessageId, userID)
	if err != nil {
		return err //nolint:wrapcheck // turned into an error frame
	}

	s.MessageDeleted(deleted.Message, deleted.NotifyID)

	return nil
}

func (s *Server) markRead(ctx context.Context, userID uuid.UUID, frame oapi.ChatMarkReadFrame) error {
	read, err := s.messages.MarkRead(ctx, frame.MessageId, userID)
	if err != nil {
		return err //nolint:wrapcheck // turned into an error frame
	}

	s.hub.Send(read.NotifyID, markedReadFrame(read.Message, userID), nil)

	return nil
}

// clientMessage returns what the client is told about err: the validation
// error or the service error's message. It returns false for an internal
// error, which the client must not see.
func clientMessage(err error) (string, bool) {
	if errors.Is(err, session.ErrInvalidFrame) {
		return err.Error(), true
	}

	var appErr *errs.AppError
	if errors.As(err, &appErr) && !errors.Is(err, errs.ErrorInternal) {
		return appErr.Message, true
	}

	return "", false
}

// clientMessageIDOf returns the frame's client_message_id, if it has one that
// fits the spec, so the client knows which pending message failed.
func clientMessageIDOf(data []byte) *string {
	var frame struct {
		ClientMessageID *string `json:"client_message_id"`
	}

	if json.Unmarshal(data, &frame) != nil || frame.ClientMessageID == nil {
		return nil
	}

	if n := len([]rune(*frame.ClientMessageID)); n < 1 || n > maxClientMessageIDLength {
		return nil
	}

	return frame.ClientMessageID
}

// maxClientMessageIDLength is the spec's maxLength of ClientMessageID.
const maxClientMessageIDLength = 128
