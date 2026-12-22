// Package service holds the chatting service's use cases: conversations and
// their messages.
package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/chatting/internal/repository/errs"
	"github.com/estmaxime/parkly/services/chatting/internal/service/dto"
	"github.com/estmaxime/parkly/services/chatting/internal/service/errs"
)

// ConversationRepository stores conversations.
type ConversationRepository interface {
	GetOrCreate(ctx context.Context, userAID, userBID uuid.UUID) (*aggregate.Conversation, bool, error)
	GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Conversation, error)
	Inbox(ctx context.Context, userID uuid.UUID, limit, offset int) ([]dto.InboxItem, error)
	PartnerIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
	RemoveFromInbox(ctx context.Context, convID, userID uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID) error
	// DeleteByUser deletes every conversation of the user, with its messages.
	DeleteByUser(ctx context.Context, userID uuid.UUID) error
}

// UserService is the user service, which owns users. Its calls return an
// errs.ErrDependencyUnavailable error while the user service can't be asked.
type UserService interface {
	// UserExists reports whether the user service knows the user.
	UserExists(ctx context.Context, userID uuid.UUID) (bool, error)
}

// ConversationService starts, lists and removes conversations, and is the
// one place that decides whether a user may see a conversation.
type ConversationService struct {
	repo        ConversationRepository
	userService UserService
}

// NewConversationService returns a ConversationService.
func NewConversationService(repo ConversationRepository, userService UserService) *ConversationService {
	return &ConversationService{repo: repo, userService: userService}
}

// Start returns the conversation between the caller and the recipient,
// creating it when they have none, and brings it back into both inboxes.
// created reports whether it is new. The recipient is checked with the user
// service first.
func (s *ConversationService) Start(
	ctx context.Context, callerID, recipientID uuid.UUID,
) (*aggregate.Conversation, bool, error) {
	if callerID == recipientID {
		return nil, false, errs.ErrSelfConversation("you can't start a conversation with yourself")
	}

	exists, err := s.userService.UserExists(ctx, recipientID)
	if err != nil {
		return nil, false, errs.EnsureAppError("could not check the recipient", err)
	}

	if !exists {
		return nil, false, errs.ErrUserNotFound("the recipient does not exist")
	}

	conv, created, err := s.repo.GetOrCreate(ctx, callerID, recipientID)
	if err != nil {
		return nil, false, errs.MapRepoError(err)
	}

	return conv, created, nil
}

// Get returns the conversation if the caller takes part in it and hasn't
// removed it from their inbox: ErrNotParticipant (403) for someone else's
// conversation, ErrConversationNotFound (404) for one that doesn't exist or
// that they removed.
func (s *ConversationService) Get(ctx context.Context, convID, callerID uuid.UUID) (*aggregate.Conversation, error) {
	conv, err := s.participantConversation(ctx, convID, callerID)
	if err != nil {
		return nil, err
	}

	if !conv.InInboxOf(entity.UserID(callerID)) {
		return nil, errs.ErrConversationNotFound("the conversation does not exist")
	}

	return conv, nil
}

// Inbox returns one page of the user's inbox, most recently active first.
func (s *ConversationService) Inbox(ctx context.Context, userID uuid.UUID, limit, offset int) ([]dto.InboxItem, error) {
	items, err := s.repo.Inbox(ctx, userID, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	return items, nil
}

// PartnerIDs returns the other participant of every conversation in the
// user's inbox: the users who see their presence.
func (s *ConversationService) PartnerIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	ids, err := s.repo.PartnerIDs(ctx, userID)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	return ids, nil
}

// RemoveFromInbox removes the conversation from the caller's inbox only.
// Removing it again does nothing.
func (s *ConversationService) RemoveFromInbox(ctx context.Context, convID, callerID uuid.UUID) error {
	if _, err := s.participantConversation(ctx, convID, callerID); err != nil {
		return err
	}

	if err := s.repo.RemoveFromInbox(ctx, convID, callerID); err != nil {
		return errs.MapRepoError(err)
	}

	return nil
}

// Delete deletes the conversation and its messages for both participants.
// A participant may do it, and so may an admin (asAdmin) for any conversation.
// It returns the deleted conversation.
func (s *ConversationService) Delete(
	ctx context.Context, convID, callerID uuid.UUID, asAdmin bool,
) (*aggregate.Conversation, error) {
	var (
		conv *aggregate.Conversation
		err  error
	)

	if asAdmin {
		conv, err = s.getByID(ctx, convID)
	} else {
		conv, err = s.participantConversation(ctx, convID, callerID)
	}

	if err != nil {
		return nil, err
	}

	if err := s.repo.Delete(ctx, convID); err != nil {
		return nil, errs.MapRepoError(err)
	}

	return conv, nil
}

// DeleteAllOfUser deletes every conversation of a user whose account was deleted, for the
// other participants too. Doing it again deletes nothing more.
func (s *ConversationService) DeleteAllOfUser(ctx context.Context, userID uuid.UUID) error {
	if err := s.repo.DeleteByUser(ctx, userID); err != nil {
		return errs.MapRepoError(err)
	}

	return nil
}

// participantConversation returns the conversation if the user takes part in
// it, whether or not they removed it from their inbox.
func (s *ConversationService) participantConversation(
	ctx context.Context, convID, userID uuid.UUID,
) (*aggregate.Conversation, error) {
	conv, err := s.getByID(ctx, convID)
	if err != nil {
		return nil, err
	}

	if !conv.IsParticipant(entity.UserID(userID)) {
		return nil, errs.ErrNotParticipant("you are not a participant of this conversation")
	}

	return conv, nil
}

func (s *ConversationService) getByID(ctx context.Context, convID uuid.UUID) (*aggregate.Conversation, error) {
	conv, err := s.repo.GetByID(ctx, convID)
	if err != nil {
		if errors.Is(err, repoerrs.ErrConversationNotFound) {
			return nil, errs.ErrConversationNotFound("the conversation does not exist")
		}

		return nil, errs.ErrInternal("failed to fetch the conversation", err)
	}

	return conv, nil
}
