package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/observability"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
	domainerrs "github.com/estmaxime/parkly/services/chatting/internal/domain/errs"
	repoerrs "github.com/estmaxime/parkly/services/chatting/internal/repository/errs"
	"github.com/estmaxime/parkly/services/chatting/internal/service/dto"
	"github.com/estmaxime/parkly/services/chatting/internal/service/errs"
)

// Transactor runs fn in one database transaction, which every repository and the event
// publisher use when they get the context fn gets. *postgres.DB is the implementation.
type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// EventPublisher tells the other services what happened. It must run inside a Transactor's
// transaction, so an event goes out exactly when its change is stored.
type EventPublisher interface {
	// MessageSent makes the notification service send the recipient a push.
	MessageSent(ctx context.Context, msg *aggregate.Message, recipientID uuid.UUID) error
}

// MessageRepository stores messages.
type MessageRepository interface {
	Create(ctx context.Context, msg *aggregate.Message) (*aggregate.Message, bool, error)
	GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Message, error)
	ListByConversation(ctx context.Context, convID uuid.UUID, before *uuid.UUID, limit int) ([]*aggregate.Message, error)
	MarkDelivered(ctx context.Context, id uuid.UUID) error
	MarkRead(ctx context.Context, msgID, readerID uuid.UUID) error
	Edit(ctx context.Context, id uuid.UUID, content string, editedAt time.Time) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// ConversationAccessor checks that a user may see a conversation and returns
// it (ConversationService.Get).
type ConversationAccessor interface {
	Get(ctx context.Context, convID, callerID uuid.UUID) (*aggregate.Conversation, error)
}

// MessageService sends, lists, edits and deletes messages, and tracks their status.
type MessageService struct {
	tx     Transactor
	repo   MessageRepository
	convs  ConversationAccessor
	events EventPublisher
	sent   observability.Counter
}

// NewMessageService returns a MessageService.
func NewMessageService(
	tx Transactor, repo MessageRepository, convs ConversationAccessor, events EventPublisher,
) *MessageService {
	return &MessageService{
		tx: tx, repo: repo, convs: convs, events: events,
		sent: observability.NewCounter("parkly.chat.messages", "Number of chat messages sent."),
	}
}

// Send stores a message from a participant, and the event that gets the recipient a push.
// With a clientMessageID the sender already used for this conversation and
// content, it stores nothing and returns that message (Created false); with
// one used for anything else it returns ErrClientMessageIDReused.
func (s *MessageService) Send(
	ctx context.Context, convID, senderID uuid.UUID, content string, clientMessageID *string,
) (dto.SentMessage, error) {
	conv, err := s.convs.Get(ctx, convID, senderID)
	if err != nil {
		return dto.SentMessage{}, err
	}

	msg, err := aggregate.NewMessage(entity.ConversationID(convID), entity.UserID(senderID), content)
	if err != nil {
		return dto.SentMessage{}, mapDomainError(err)
	}

	if clientMessageID != nil && *clientMessageID != "" {
		msg.ClientMessageID = clientMessageID
	}

	recipientID := conv.OtherParticipant(entity.UserID(senderID)).UUID()

	var (
		stored  *aggregate.Message
		created bool
	)

	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var createErr error

		stored, created, createErr = s.repo.Create(ctx, msg)
		if createErr != nil || !created {
			return createErr //nolint:wrapcheck // mapped below
		}

		return s.events.MessageSent(ctx, stored, recipientID) //nolint:wrapcheck // mapped below
	})
	if err != nil {
		return dto.SentMessage{}, errs.MapRepoError(err)
	}

	if !created {
		if stored.ConversationID != msg.ConversationID || stored.Content != msg.Content {
			return dto.SentMessage{}, errs.ErrClientMessageIDReused(
				"client_message_id was already used for a different message", nil)
		}

		return dto.SentMessage{Message: stored, RecipientID: recipientID, Created: false}, nil
	}

	s.sent.Add(ctx)

	return dto.SentMessage{Message: stored, RecipientID: recipientID, Created: true}, nil
}

// List returns up to limit messages of the conversation, newest first; with
// before, only those sent before that message.
func (s *MessageService) List(
	ctx context.Context, convID, callerID uuid.UUID, before *uuid.UUID, limit int,
) ([]*aggregate.Message, error) {
	if _, err := s.convs.Get(ctx, convID, callerID); err != nil {
		return nil, err
	}

	msgs, err := s.repo.ListByConversation(ctx, convID, before, limit)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	return msgs, nil
}

// Edit replaces the content of the sender's own message. NotifyID is the recipient.
func (s *MessageService) Edit(ctx context.Context, msgID, senderID uuid.UUID, content string) (dto.ChangedMessage, error) {
	msg, conv, err := s.senderMessage(ctx, msgID, senderID)
	if err != nil {
		return dto.ChangedMessage{}, err
	}

	if err = msg.UpdateContent(content); err != nil {
		return dto.ChangedMessage{}, mapDomainError(err)
	}

	if err = s.repo.Edit(ctx, msgID, msg.Content, *msg.EditedAt); err != nil {
		return dto.ChangedMessage{}, errs.MapRepoError(err)
	}

	return dto.ChangedMessage{Message: msg, NotifyID: conv.OtherParticipant(msg.SenderID).UUID()}, nil
}

// Delete deletes the sender's own message. NotifyID is the recipient.
func (s *MessageService) Delete(ctx context.Context, msgID, senderID uuid.UUID) (dto.ChangedMessage, error) {
	msg, conv, err := s.senderMessage(ctx, msgID, senderID)
	if err != nil {
		return dto.ChangedMessage{}, err
	}

	if err = s.repo.Delete(ctx, msgID); err != nil {
		return dto.ChangedMessage{}, errs.MapRepoError(err)
	}

	return dto.ChangedMessage{Message: msg, NotifyID: conv.OtherParticipant(msg.SenderID).UUID()}, nil
}

// MarkRead marks a message the reader received as read. NotifyID is the sender.
func (s *MessageService) MarkRead(ctx context.Context, msgID, readerID uuid.UUID) (dto.ChangedMessage, error) {
	msg, err := s.getMessage(ctx, msgID)
	if err != nil {
		return dto.ChangedMessage{}, err
	}

	if _, err = s.convs.Get(ctx, msg.ConversationID.UUID(), readerID); err != nil {
		return dto.ChangedMessage{}, err
	}

	if msg.IsSentBy(entity.UserID(readerID)) {
		return dto.ChangedMessage{}, errs.ErrInvalidInput("you can't mark your own message read", nil)
	}

	if err = s.repo.MarkRead(ctx, msgID, readerID); err != nil {
		if errors.Is(err, repoerrs.ErrMessageNotFound) {
			return dto.ChangedMessage{}, errs.ErrMessageNotFound("the message does not exist or is already read")
		}

		return dto.ChangedMessage{}, errs.MapRepoError(err)
	}

	msg.Status = entity.MessageStatusRead

	return dto.ChangedMessage{Message: msg, NotifyID: msg.SenderID.UUID()}, nil
}

// MarkDelivered moves a message from sent to delivered, once it reached the
// recipient's socket. It returns ErrMessageNotFound when the message is gone
// or already delivered or read.
func (s *MessageService) MarkDelivered(ctx context.Context, msgID uuid.UUID) error {
	if err := s.repo.MarkDelivered(ctx, msgID); err != nil {
		return errs.MapRepoError(err)
	}

	return nil
}

// senderMessage returns a message and its conversation if userID sent it and
// still sees the conversation.
func (s *MessageService) senderMessage(
	ctx context.Context, msgID, userID uuid.UUID,
) (*aggregate.Message, *aggregate.Conversation, error) {
	msg, err := s.getMessage(ctx, msgID)
	if err != nil {
		return nil, nil, err
	}

	if !msg.IsSentBy(entity.UserID(userID)) {
		return nil, nil, errs.ErrNotMessageSender("only the sender can change this message")
	}

	conv, err := s.convs.Get(ctx, msg.ConversationID.UUID(), userID)
	if err != nil {
		return nil, nil, err
	}

	return msg, conv, nil
}

func (s *MessageService) getMessage(ctx context.Context, msgID uuid.UUID) (*aggregate.Message, error) {
	msg, err := s.repo.GetByID(ctx, msgID)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	return msg, nil
}

// mapDomainError converts domain validation errors into service errors.
func mapDomainError(err error) *errs.AppError {
	switch {
	case errors.Is(err, domainerrs.ErrEmptyMessageContent):
		return errs.ErrEmptyContent("message content cannot be empty")
	case errors.Is(err, domainerrs.ErrMessageContentTooLong):
		return errs.ErrContentTooLong("message content exceeds the 4000-character limit")
	default:
		return errs.ErrInternal("unexpected domain error", err)
	}
}
