package application

import (
	"context"
	"errors"

	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	domainerrs "github.com/estmaxime/parkly/internal/domain/errs"
	repoerrs "github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	"github.com/google/uuid"
)

type ChatMessageNotifier interface {
	NotifyChatMessage(ctx context.Context, recipientID, conversationID, messageID, senderID uuid.UUID, content string)
}

type MessageRepository interface {
	Create(ctx context.Context, msg *aggregate.Message) error
	GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Message, error)
	GetByConversationID(ctx context.Context, convID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error)
	MarkDelivered(ctx context.Context, id uuid.UUID) error
	MarkRead(ctx context.Context, msgID, readerID uuid.UUID) error
	Edit(ctx context.Context, id uuid.UUID, content string) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetUnreadCount(ctx context.Context, convID, readerID uuid.UUID) (int64, error)
}

type MessageCache interface {
	AddMessage(ctx context.Context, msg *aggregate.Message) error
	GetMessage(ctx context.Context, id uuid.UUID) (*aggregate.Message, error)
	GetMessages(ctx context.Context, convID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error)
	UpdateMessage(ctx context.Context, msg *aggregate.Message) error
	RemoveMessage(ctx context.Context, msgID, convID uuid.UUID) error
	InvalidateConversationMessages(ctx context.Context, convID uuid.UUID) error
	IncrUnread(ctx context.Context, convID, readerID uuid.UUID) error
	DecrUnread(ctx context.Context, convID, readerID uuid.UUID) error
	GetUnreadCount(ctx context.Context, convID, readerID uuid.UUID) (int64, error)
}

// ConversationAccessor is the narrow interface MessageService needs from
// ConversationService to look up and verify conversation membership without
// creating a circular dependency between the two services.
type ConversationAccessor interface {
	GetConversation(ctx context.Context, convID, requesterID uuid.UUID) (*aggregate.Conversation, error)
}

type MessageService struct {
	repo     MessageRepository
	cache    MessageCache
	convs    ConversationAccessor
	notifier ChatMessageNotifier
}

func NewMessageService(repo MessageRepository, cache MessageCache, convs ConversationAccessor, notifier ChatMessageNotifier) *MessageService {
	return &MessageService{repo: repo, cache: cache, convs: convs, notifier: notifier}
}

// SendMessage validates content, confirms the sender is a conversation participant,
// persists the message, warms the caches, and increments the recipient's unread counter.
func (s *MessageService) SendMessage(ctx context.Context, convID, senderID uuid.UUID, content string) (*aggregate.Message, error) {
	conv, err := s.convs.GetConversation(ctx, convID, senderID)
	if err != nil {
		return nil, err
	}

	msg, err := aggregate.NewMessage(
		entity.ConversationID(convID),
		entity.UserID(senderID),
		content,
	)
	if err != nil {
		return nil, mapDomainError(err)
	}

	if err = s.repo.Create(ctx, msg); err != nil {
		return nil, errs.ErrInternal("failed to persist message", err)
	}

	recipientID := conv.OtherParticipant(entity.UserID(senderID))

	_ = s.cache.AddMessage(ctx, msg)
	_ = s.cache.IncrUnread(ctx, convID, recipientID.UUID())
	// The DB transaction bumped conversation.updated_at, so the cached entry is stale.
	_ = s.cache.InvalidateConversationMessages(ctx, convID)

	if s.notifier != nil {
		s.notifier.NotifyChatMessage(ctx, recipientID.UUID(), convID, msg.ID.UUID(), senderID, msg.Content)
	}

	return msg, nil
}

// GetMessages returns the paginated message history for a conversation,
// newest-first.
func (s *MessageService) GetMessages(ctx context.Context, convID, requesterID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error) {
	if _, err := s.convs.GetConversation(ctx, convID, requesterID); err != nil {
		return nil, err
	}

	msgs, err := s.cache.GetMessages(ctx, convID, limit, offset)
	if err == nil {
		return msgs, nil
	}

	msgs, err = s.repo.GetByConversationID(ctx, convID, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	for _, m := range msgs {
		_ = s.cache.AddMessage(ctx, m)
	}
	return msgs, nil
}

// MarkRead transitions a single message to 'read' status.
// Returns ErrMessageNotFound if the message does not exist, is already read,
// or if readerID is the original sender (you cannot read your own message).
func (s *MessageService) MarkRead(ctx context.Context, msgID, readerID uuid.UUID) error {
	// Fetch the message to obtain its convID for cache operations.
	msg, err := s.getMessage(ctx, msgID)
	if err != nil {
		return err
	}

	if err = s.repo.MarkRead(ctx, msgID, readerID); err != nil {
		if errors.Is(err, repoerrs.ErrMessageNotFound) {
			return errs.ErrMessageNotFound("message not found, already read, or you are the sender")
		}
		return errs.ErrInternal("failed to mark message as read", err)
	}

	// Update the cached message object so subsequent reads see the correct status.
	msg.Status = entity.MessageStatusRead
	_ = s.cache.UpdateMessage(ctx, msg)

	// Decrement the reader's unread counter for this conversation.
	_ = s.cache.DecrUnread(ctx, msg.ConversationID.UUID(), readerID)

	return nil
}

// EditMessage updates the content of a message. Only the original sender may edit.
func (s *MessageService) EditMessage(ctx context.Context, msgID, senderID uuid.UUID, newContent string) error {
	msg, err := s.getMessage(ctx, msgID)
	if err != nil {
		return err
	}

	if !msg.IsSentBy(entity.UserID(senderID)) {
		return errs.ErrNotMessageSender("only the sender can edit this message")
	}

	// Let the aggregate validate the new content and apply the edit.
	if err = msg.UpdateContent(newContent); err != nil {
		return mapDomainError(err)
	}

	if err = s.repo.Edit(ctx, msgID, msg.Content); err != nil {
		if errors.Is(err, repoerrs.ErrMessageNotFound) {
			return errs.ErrMessageNotFound("message not found")
		}
		return errs.ErrInternal("failed to edit message", err)
	}

	_ = s.cache.UpdateMessage(ctx, msg)
	return nil
}

// DeleteMessage soft-deletes a message. Only the original sender may delete.
func (s *MessageService) DeleteMessage(ctx context.Context, msgID, senderID uuid.UUID) error {
	msg, err := s.getMessage(ctx, msgID)
	if err != nil {
		return err
	}

	if !msg.IsSentBy(entity.UserID(senderID)) {
		return errs.ErrNotMessageSender("only the sender can delete this message")
	}

	if err = s.repo.Delete(ctx, msgID); err != nil {
		if errors.Is(err, repoerrs.ErrMessageNotFound) {
			return errs.ErrMessageNotFound("message not found")
		}
		return errs.ErrInternal("failed to delete message", err)
	}

	_ = s.cache.RemoveMessage(ctx, msgID, msg.ConversationID.UUID())
	return nil
}

// MarkDelivered transitions a single message from 'sent' to 'delivered'.
func (s *MessageService) MarkDelivered(ctx context.Context, msgID uuid.UUID) error {
	if err := s.repo.MarkDelivered(ctx, msgID); err != nil {
		return errs.MapRepoError(err)
	}

	// Refresh the cached message object if present.
	if cached, cacheErr := s.cache.GetMessage(ctx, msgID); cacheErr == nil {
		cached.Status = entity.MessageStatusDelivered
		_ = s.cache.UpdateMessage(ctx, cached)
	}

	return nil
}

// GetUnreadCount returns the number of unread messages in a conversation for the
// given reader. The cache counter is trusted when > 0; a zero value falls back to
// the database for accuracy (the counter may not have been seeded yet).
func (s *MessageService) GetUnreadCount(ctx context.Context, convID, readerID uuid.UUID) (int64, error) {
	if _, err := s.convs.GetConversation(ctx, convID, readerID); err != nil {
		return 0, err
	}

	count, err := s.cache.GetUnreadCount(ctx, convID, readerID)
	if err != nil {
		return 0, errs.ErrInternal("failed to read unread count from cache", err)
	}
	if count > 0 {
		return count, nil
	}

	// count == 0 may be a genuine zero or a cold cache — confirm with DB.
	count, err = s.repo.GetUnreadCount(ctx, convID, readerID)
	if err != nil {
		return 0, errs.ErrInternal("failed to fetch unread count", err)
	}
	return count, nil
}

func (s *MessageService) GetMessage(ctx context.Context, msgID uuid.UUID) (*aggregate.Message, error) {
	msg, err := s.getMessage(ctx, msgID)
	if err != nil {
		return nil, err
	}

	return msg, nil
}

// getMessage is an internal helper: tries cache first, falls back to DB.
func (s *MessageService) getMessage(ctx context.Context, msgID uuid.UUID) (*aggregate.Message, error) {
	if cached, err := s.cache.GetMessage(ctx, msgID); err == nil {
		return cached, nil
	}

	msg, err := s.repo.GetByID(ctx, msgID)
	if err != nil {
		if errors.Is(err, repoerrs.ErrMessageNotFound) {
			return nil, errs.ErrMessageNotFound("message not found")
		}
		return nil, errs.ErrInternal("failed to fetch message", err)
	}
	return msg, nil
}

// mapDomainError converts domain-level validation errors into app-layer errors.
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
