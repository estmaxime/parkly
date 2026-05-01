package chat

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *Server) handlePing(userID uuid.UUID) error {
	s.hub.SendToUser(userID.String(), &serverEvent{
		Type: "pong",
		Data: map[string]string{"at": time.Now().UTC().Format(time.RFC3339Nano)},
	})
	return nil
}

func (s *Server) handleSendMessage(ctx context.Context, userID uuid.UUID, logging *zap.Logger, event *ClientEvent) error {
	convID, err := parseWSUUID(event.ConvID, "conversation_id")
	if err != nil {
		return err
	}

	content := strings.TrimSpace(event.Content)
	if content == "" {
		return fmt.Errorf("content is required")
	}

	clientMessageID := strings.TrimSpace(event.ClientMessageID)
	if len(clientMessageID) > 128 {
		return fmt.Errorf("client_message_id is too long")
	}

	msg, duplicateClientMessage := s.getRecentClientMessage(userID, clientMessageID)
	if duplicateClientMessage {
		if msg.ConversationID.UUID() != convID || msg.Content != content {
			return fmt.Errorf("client_message_id was already used for a different message")
		}
	} else {
		msg, err = s.msgSvc.SendMessage(ctx, convID, userID, content)
		if err != nil {
			return err
		}
		s.rememberClientMessage(clientMessageID, msg)
	}

	conv, err := s.convSvc.GetConversation(ctx, convID, userID)
	if err != nil {
		return err
	}

	otherUserID := conv.OtherParticipant(entity.UserID(userID)).UUID()
	s.hub.SendToUser(otherUserID.String(), NewSentMessageEvent(msg))

	logging.Info("ws message sent",
		zap.String("user_id", userID.String()),
		zap.String("conversation_id", convID.String()),
		zap.String("message_id", msg.ID.String()),
		zap.Bool("duplicate_client_message", duplicateClientMessage),
	)
	return nil
}

func (s *Server) handleEditMessage(ctx context.Context, userID uuid.UUID, logging *zap.Logger, event *ClientEvent) error {
	msgID, err := parseWSUUID(event.MessageID, "message_id")
	if err != nil {
		return err
	}

	msg, err := s.msgSvc.GetMessage(ctx, msgID)
	if err != nil {
		return err
	}

	conv, err := s.convSvc.GetConversation(ctx, msg.ConversationID.UUID(), userID)
	if err != nil {
		return err
	}

	if msg.SenderID.UUID() != userID {
		return fmt.Errorf("only the sender can edit a message")
	}

	newContent := strings.TrimSpace(event.Content)
	if newContent == "" {
		return fmt.Errorf("content is required")
	}

	if err = s.msgSvc.EditMessage(ctx, msgID, userID, newContent); err != nil {
		return err
	}

	s.hub.SendToUser(
		conv.OtherParticipant(entity.UserID(userID)).String(),
		NewEditedMessageEvent(msgID, msg.ConversationID.UUID(), newContent),
	)
	logging.Info("ws message edited",
		zap.String("user_id", userID.String()),
		zap.String("message_id", msgID.String()),
	)
	return nil
}

func (s *Server) handleMarkRead(ctx context.Context, userID uuid.UUID, event *ClientEvent) error {
	msgID, err := parseWSUUID(event.MessageID, "message_id")
	if err != nil {
		return err
	}

	msg, err := s.msgSvc.GetMessage(ctx, msgID)
	if err != nil {
		return err
	}

	conv, err := s.convSvc.GetConversation(ctx, msg.ConversationID.UUID(), userID)
	if err != nil {
		return err
	}

	if err = s.msgSvc.MarkRead(ctx, msgID, userID); err != nil {
		return err
	}

	s.hub.SendToUser(
		conv.OtherParticipant(entity.UserID(userID)).String(),
		NewMarkedReadEvent(msgID.String(), msg.ConversationID.UUID(), userID),
	)
	return nil
}

func (s *Server) handleMarkDelivered(ctx context.Context, userID uuid.UUID, logging *zap.Logger, event *ClientEvent) error {
	msgID, err := parseWSUUID(event.MessageID, "message_id")
	if err != nil {
		return err
	}

	msg, err := s.msgSvc.GetMessage(ctx, msgID)
	if err != nil {
		return err
	}

	if msg.SenderID.UUID() != userID {
		return fmt.Errorf("only the sender can mark a message as delivered")
	}

	if err = s.msgSvc.MarkDelivered(ctx, msgID); err != nil {
		return err
	}

	s.hub.SendToUser(userID.String(), NewMarkedDeliveredEvent(msgID.String()))

	logging.Info("ws message marked delivered",
		zap.String("user_id", userID.String()),
		zap.String("message_id", msgID.String()),
	)
	return nil
}

func (s *Server) handleDeleteMessage(ctx context.Context, userID uuid.UUID, logging *zap.Logger, event *ClientEvent) error {
	msgID, err := parseWSUUID(event.MessageID, "message_id")
	if err != nil {
		return err
	}

	msg, err := s.msgSvc.GetMessage(ctx, msgID)
	if err != nil {
		return err
	}

	conv, err := s.convSvc.GetConversation(ctx, msg.ConversationID.UUID(), userID)
	if err != nil {
		return err
	}

	if msg.SenderID.UUID() != userID {
		return fmt.Errorf("only the sender can delete a message")
	}

	if err = s.msgSvc.DeleteMessage(ctx, msgID, userID); err != nil {
		return err
	}

	s.hub.SendToUser(
		conv.OtherParticipant(entity.UserID(userID)).String(),
		NewDeletedMessageEvent(msgID.String(), msg.ConversationID.UUID()),
	)

	logging.Info("ws message deleted",
		zap.String("user_id", userID.String()),
		zap.String("message_id", msgID.String()),
	)
	return nil
}
