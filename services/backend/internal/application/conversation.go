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
	GetByIDForUser(ctx context.Context, convID, userID uuid.UUID) (*aggregate.Conversation, error)
	GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregate.Conversation, error)
	DeleteInbox(ctx context.Context, userID uuid.UUID) error
	DeleteByID(ctx context.Context, convID uuid.UUID) error
	DeleteByIDForUser(ctx context.Context, convID, userID uuid.UUID) error
}

type ConversationCache interface {
	SetConversation(ctx context.Context, conv *aggregate.Conversation) error
	GetConversation(ctx context.Context, id uuid.UUID) (*aggregate.Conversation, error)
	SetInbox(ctx context.Context, userID uuid.UUID, convs []*aggregate.Conversation) error
	GetInbox(ctx context.Context, userID uuid.UUID) ([]*aggregate.Conversation, error)
	InvalidateConversation(ctx context.Context, convID, user1ID, user2ID uuid.UUID) error
	InvalidateInbox(ctx context.Context, userID uuid.UUID) error
}

// ConversationUserRepository is the narrow user-repo slice ConversationService needs
// to verify that a recipient exists before creating a conversation.
type ConversationUserRepository interface {
	GetByID(ctx context.Context, userID entity.UserID) (*entity.User, error)
}

type ConversationService struct {
	repo     ConversationRepository
	cache    ConversationCache
	userRepo ConversationUserRepository
}

func NewConversationService(repo ConversationRepository, cache ConversationCache, userRepo ConversationUserRepository) *ConversationService {
	return &ConversationService{repo: repo, cache: cache, userRepo: userRepo}
}

// GetOrCreate returns an existing conversation between two users or creates a new one.
// Returns ErrSelfConversation if both IDs are identical.
func (s *ConversationService) GetOrCreate(ctx context.Context, senderID, recipientID uuid.UUID) (*aggregate.Conversation, error) {
	if senderID == recipientID {
		return nil, errs.ErrSelfConversation("cannot start a conversation with yourself")
	}

	if _, err := s.userRepo.GetByID(ctx, entity.UserID(recipientID)); err != nil {
		if errors.Is(err, repoerrs.ErrUserNotFound) {
			return nil, errs.ErrUserNotFound("recipient not found")
		}
		return nil, errs.ErrInternal("failed to verify recipient", err)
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
	conv, err := s.repo.GetByIDForUser(ctx, convID, requesterID)
	if err != nil {
		if errors.Is(err, repoerrs.ErrConversationNotFound) {
			return nil, errs.ErrConversationNotFound("conversation not found")
		}
		return nil, errs.ErrInternal("failed to fetch conversation", err)
	}

	return conv, nil
}

// GetInbox returns the paginated list of conversations for a user, ordered by
// most recently updated.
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

// DeleteInbox soft-deletes all conversations for a user.
func (s *ConversationService) DeleteInbox(ctx context.Context, userID uuid.UUID) error {
	if err := s.repo.DeleteInbox(ctx, userID); err != nil {
		return errs.MapRepoError(err)
	}
	_ = s.cache.InvalidateInbox(ctx, userID)
	return nil
}

// DeleteConversation marks a conversation deleted for both participants.
func (s *ConversationService) DeleteConversation(ctx context.Context, convID uuid.UUID) error {
	conv, err := s.getConversation(ctx, convID)
	if err != nil {
		return err
	}

	if err = s.repo.DeleteByID(ctx, convID); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateConversation(ctx, convID, conv.User1ID.UUID(), conv.User2ID.UUID())
	return nil
}

// DeleteConversationForUser soft-deletes the conversation only for the requesting user.
// The conversation remains visible to the other participant.
// Returns ErrConversationNotFound if the user is not a participant or the conversation
// is already deleted for them.
func (s *ConversationService) DeleteConversationForUser(ctx context.Context, convID, userID uuid.UUID) error {
	// GetByIDForUser enforces participant membership and visibility in one query.
	conv, err := s.repo.GetByIDForUser(ctx, convID, userID)
	if err != nil {
		if errors.Is(err, repoerrs.ErrConversationNotFound) {
			return errs.ErrConversationNotFound("conversation not found")
		}
		return errs.ErrInternal("failed to fetch conversation", err)
	}

	if err = s.repo.DeleteByIDForUser(ctx, convID, userID); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateConversation(ctx, convID, conv.User1ID.UUID(), conv.User2ID.UUID())
	_ = s.cache.InvalidateInbox(ctx, userID)
	return nil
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
