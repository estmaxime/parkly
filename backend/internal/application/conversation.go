package application

import (
	"context"
	"errors"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/google/uuid"
)

type ConversationRepository interface {
	GetOrCreate(ctx context.Context, userAID, userBID uuid.UUID) (*aggregate.Conversation, error)
	GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Conversation, error)
	GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregate.Conversation, error)
}

type ConversationCache interface {
	SetConversation(ctx context.Context, conv *aggregate.Conversation) error
	GetConversation(ctx context.Context, id uuid.UUID) (*aggregate.Conversation, error)
	SetInbox(ctx context.Context, userID uuid.UUID, convs []*aggregate.Conversation) error
	GetInbox(ctx context.Context, userID uuid.UUID) ([]*aggregate.Conversation, error)
	InvalidateConversation(ctx context.Context, convID, user1ID, user2ID uuid.UUID) error
	InvalidateInbox(ctx context.Context, userID uuid.UUID) error
}

type ConversationService struct {
	repo  ConversationRepository
	cache ConversationCache
}

func NewConversationService(repo ConversationRepository, cache ConversationCache) *ConversationService {
	return &ConversationService{repo: repo, cache: cache}
}

// GetOrCreate returns an existing conversation between two users or creates a new one.
// Returns ErrSelfConversation if both IDs are identical.
func (s *ConversationService) GetOrCreate(ctx context.Context, senderID, recipientID uuid.UUID) (*aggregate.Conversation, error) {
	if senderID == recipientID {
		return nil, errs.ErrSelfConversation("cannot start a conversation with yourself")
	}

	conv, err := s.repo.GetOrCreate(ctx, senderID, recipientID)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	_ = s.cache.SetConversation(ctx, conv)
	_ = s.cache.InvalidateInbox(ctx, senderID)
	_ = s.cache.InvalidateInbox(ctx, recipientID)

	return conv, nil
}

// GetConversation returns a conversation by ID. Returns ErrNotParticipant if the
// requester is not a member of the conversation.
func (s *ConversationService) GetConversation(ctx context.Context, convID, requesterID uuid.UUID) (*aggregate.Conversation, error) {
	conv, err := s.getConversation(ctx, convID)
	if err != nil {
		return nil, err
	}

	if !conv.IsParticipant(entity.UserID(requesterID)) {
		return nil, errs.ErrNotParticipant("you are not a participant in this conversation")
	}

	return conv, nil
}

// GetInbox returns the paginated list of conversations for a user, ordered by
// most recently updated. Only the first page (offset == 0) is cached.
func (s *ConversationService) GetInbox(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregate.Conversation, error) {
	if offset == 0 {
		if cached, err := s.cache.GetInbox(ctx, userID); err == nil {
			return cached, nil
		}
	}

	convs, err := s.repo.GetByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if offset == 0 {
		_ = s.cache.SetInbox(ctx, userID, convs)
	}
	return convs, nil
}

// getConversation is an internal helper: tries cache first, falls back to DB.
func (s *ConversationService) getConversation(ctx context.Context, convID uuid.UUID) (*aggregate.Conversation, error) {
	if cached, err := s.cache.GetConversation(ctx, convID); err == nil {
		return cached, nil
	}

	conv, err := s.repo.GetByID(ctx, convID)
	if err != nil {
		if errors.Is(err, repoerrs.ErrConversationNotFound) {
			return nil, errs.ErrConversationNotFound("conversation not found")
		}
		return nil, errs.ErrInternal("failed to fetch conversation", err)
	}

	_ = s.cache.SetConversation(ctx, conv)
	return conv, nil
}
