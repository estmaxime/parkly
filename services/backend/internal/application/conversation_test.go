package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	repomocks "github.com/PureTeamLead/parkly/mocks/repository"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

// ── GetOrCreate ───────────────────────────────────────────────────────────────

func TestConversation_GetOrCreate(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	cache := repomocks.NewMockConversationCache(ctrl)
	userRepo := repomocks.NewMockConversationUserRepository(ctrl)
	service := application.NewConversationService(repo, cache, userRepo)
	senderID := uuid.New()
	recipientID := uuid.New()
	conversation := testConversation(uuid.New(), senderID, recipientID)

	userRepo.EXPECT().GetByID(ctx, entity.UserID(recipientID)).Return(testUser(recipientID, entity.UserRoleRegular), nil)
	repo.EXPECT().GetOrCreate(ctx, senderID, recipientID).Return(conversation, nil)
	cache.EXPECT().SetConversation(ctx, conversation).Return(nil)
	cache.EXPECT().InvalidateInbox(ctx, senderID).Return(nil)
	cache.EXPECT().InvalidateInbox(ctx, recipientID).Return(nil)

	result, err := service.GetOrCreate(ctx, senderID, recipientID)
	if err != nil {
		t.Fatalf("GetOrCreate returned error: %v", err)
	}
	if result.ID != conversation.ID {
		t.Fatalf("expected conversation %s, got %s", conversation.ID, result.ID)
	}
}

func TestConversation_GetOrCreateRejectsSelfConversation(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	service := application.NewConversationService(nil, nil, repomocks.NewMockConversationUserRepository(ctrl))
	userID := uuid.New()

	_, err := service.GetOrCreate(ctx, userID, userID)
	if !errors.Is(err, errs.ErrorSelfConversation) {
		t.Fatalf("expected self-conversation error, got %v", err)
	}
}

func TestConversation_GetOrCreateMapsMissingRecipient(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	userRepo := repomocks.NewMockConversationUserRepository(ctrl)
	service := application.NewConversationService(nil, nil, userRepo)
	senderID := uuid.New()
	recipientID := uuid.New()

	userRepo.EXPECT().GetByID(ctx, entity.UserID(recipientID)).Return(nil, repoerrs.ErrUserNotFound)

	_, err := service.GetOrCreate(ctx, senderID, recipientID)
	if !errors.Is(err, errs.ErrorUserNotFound) {
		t.Fatalf("expected user-not-found error, got %v", err)
	}
}

func TestConversation_GetOrCreateMapsInternalRecipientError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	userRepo := repomocks.NewMockConversationUserRepository(ctrl)
	service := application.NewConversationService(nil, nil, userRepo)
	senderID := uuid.New()
	recipientID := uuid.New()

	userRepo.EXPECT().GetByID(ctx, entity.UserID(recipientID)).Return(nil, errors.New("db error"))

	_, err := service.GetOrCreate(ctx, senderID, recipientID)
	if !errors.Is(err, errs.ErrorInternal) {
		t.Fatalf("expected internal error, got %v", err)
	}
}

func TestConversation_GetOrCreateRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	cache := repomocks.NewMockConversationCache(ctrl)
	userRepo := repomocks.NewMockConversationUserRepository(ctrl)
	service := application.NewConversationService(repo, cache, userRepo)
	senderID := uuid.New()
	recipientID := uuid.New()

	userRepo.EXPECT().GetByID(ctx, entity.UserID(recipientID)).Return(testUser(recipientID, entity.UserRoleRegular), nil)
	repo.EXPECT().GetOrCreate(ctx, senderID, recipientID).Return(nil, errors.New("db error"))

	_, err := service.GetOrCreate(ctx, senderID, recipientID)
	if err == nil {
		t.Fatal("expected error from repo.GetOrCreate")
	}
}

// ── GetConversation ──────────────────────────────────────────────────────────

func TestConversation_GetConversationReturnsRepositoryConversation(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	service := application.NewConversationService(repo, nil, nil)
	convID := uuid.New()
	requesterID := uuid.New()
	conv := testConversation(convID, requesterID, uuid.New())

	repo.EXPECT().GetByIDForUser(ctx, convID, requesterID).Return(conv, nil)

	result, err := service.GetConversation(ctx, convID, requesterID)
	if err != nil {
		t.Fatalf("GetConversation returned error: %v", err)
	}
	if result.ID != conv.ID {
		t.Fatalf("expected conversation %s, got %s", conv.ID, result.ID)
	}
}

func TestConversation_GetConversationMapsRepositoryNotFound(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	service := application.NewConversationService(repo, nil, nil)
	convID := uuid.New()
	requesterID := uuid.New()

	repo.EXPECT().GetByIDForUser(ctx, convID, requesterID).Return(nil, repoerrs.ErrConversationNotFound)

	_, err := service.GetConversation(ctx, convID, requesterID)
	if !errors.Is(err, errs.ErrorConversationNotFound) {
		t.Fatalf("expected conversation-not-found error, got %v", err)
	}
}

func TestConversation_GetConversationMapsInternalError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	service := application.NewConversationService(repo, nil, nil)
	convID := uuid.New()
	requesterID := uuid.New()

	repo.EXPECT().GetByIDForUser(ctx, convID, requesterID).Return(nil, errors.New("db error"))

	_, err := service.GetConversation(ctx, convID, requesterID)
	if !errors.Is(err, errs.ErrorInternal) {
		t.Fatalf("expected internal error, got %v", err)
	}
}

// ── GetInbox ─────────────────────────────────────────────────────────────────

func TestConversation_GetInboxFallsBackToRepoAndCaches(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	cache := repomocks.NewMockConversationCache(ctrl)
	service := application.NewConversationService(repo, cache, nil)
	userID := uuid.New()
	convs := []*aggregate.Conversation{testConversation(uuid.New(), userID, uuid.New())}

	cache.EXPECT().GetInbox(ctx, userID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByUserID(ctx, userID, uint64(20), uint64(0)).Return(convs, nil)
	cache.EXPECT().SetInbox(ctx, userID, convs).Return(nil)

	result, err := service.GetInbox(ctx, userID, 20, 0)
	if err != nil {
		t.Fatalf("GetInbox returned error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 conversation, got %d", len(result))
	}
}

func TestConversation_GetInboxUsesCache(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	cache := repomocks.NewMockConversationCache(ctrl)
	service := application.NewConversationService(nil, cache, nil)
	userID := uuid.New()
	convs := []*aggregate.Conversation{testConversation(uuid.New(), userID, uuid.New())}

	cache.EXPECT().GetInbox(ctx, userID).Return(convs, nil)

	result, err := service.GetInbox(ctx, userID, 20, 0)
	if err != nil {
		t.Fatalf("GetInbox returned error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 conversation, got %d", len(result))
	}
}

func TestConversation_GetInboxLaterPageSkipsCache(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	service := application.NewConversationService(repo, nil, nil)
	userID := uuid.New()
	convs := []*aggregate.Conversation{testConversation(uuid.New(), userID, uuid.New())}

	repo.EXPECT().GetByUserID(ctx, userID, uint64(10), uint64(10)).Return(convs, nil)

	result, err := service.GetInbox(ctx, userID, 10, 10)
	if err != nil {
		t.Fatalf("GetInbox returned error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 conversation, got %d", len(result))
	}
}

func TestConversation_GetInboxRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	cache := repomocks.NewMockConversationCache(ctrl)
	service := application.NewConversationService(repo, cache, nil)
	userID := uuid.New()

	cache.EXPECT().GetInbox(ctx, userID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByUserID(ctx, userID, uint64(20), uint64(0)).Return(nil, errors.New("db error"))

	_, err := service.GetInbox(ctx, userID, 20, 0)
	if err == nil {
		t.Fatal("expected error from repo")
	}
}

// ── DeleteInbox ───────────────────────────────────────────────────────────────

func TestConversation_DeleteInboxInvalidatesCache(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	cache := repomocks.NewMockConversationCache(ctrl)
	service := application.NewConversationService(repo, cache, nil)
	userID := uuid.New()

	repo.EXPECT().DeleteInbox(ctx, userID).Return(nil)
	cache.EXPECT().InvalidateInbox(ctx, userID).Return(nil)

	if err := service.DeleteInbox(ctx, userID); err != nil {
		t.Fatalf("DeleteInbox returned error: %v", err)
	}
}

func TestConversation_DeleteInboxRepoError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	service := application.NewConversationService(repo, nil, nil)
	userID := uuid.New()

	repo.EXPECT().DeleteInbox(ctx, userID).Return(errors.New("db error"))

	if err := service.DeleteInbox(ctx, userID); err == nil {
		t.Fatal("expected error from repo")
	}
}

// ── DeleteConversation ────────────────────────────────────────────────────────

func TestConversation_DeleteConversationUsesCachedConversation(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	cache := repomocks.NewMockConversationCache(ctrl)
	service := application.NewConversationService(repo, cache, nil)
	convID := uuid.New()
	userAID := uuid.New()
	userBID := uuid.New()
	conv := testConversation(convID, userAID, userBID)

	cache.EXPECT().GetConversation(ctx, convID).Return(conv, nil)
	repo.EXPECT().DeleteByID(ctx, convID).Return(nil)
	cache.EXPECT().InvalidateConversation(ctx, convID, userAID, userBID).Return(nil)

	if err := service.DeleteConversation(ctx, convID); err != nil {
		t.Fatalf("DeleteConversation returned error: %v", err)
	}
}

func TestConversation_DeleteConversationCacheMissFallsToRepo(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	cache := repomocks.NewMockConversationCache(ctrl)
	service := application.NewConversationService(repo, cache, nil)
	convID := uuid.New()
	userAID := uuid.New()
	userBID := uuid.New()
	conv := testConversation(convID, userAID, userBID)

	cache.EXPECT().GetConversation(ctx, convID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByID(ctx, convID).Return(conv, nil)
	cache.EXPECT().SetConversation(ctx, conv).Return(nil)
	repo.EXPECT().DeleteByID(ctx, convID).Return(nil)
	cache.EXPECT().InvalidateConversation(ctx, convID, userAID, userBID).Return(nil)

	if err := service.DeleteConversation(ctx, convID); err != nil {
		t.Fatalf("DeleteConversation returned error: %v", err)
	}
}

func TestConversation_DeleteConversationRepoDeleteError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	cache := repomocks.NewMockConversationCache(ctrl)
	service := application.NewConversationService(repo, cache, nil)
	convID := uuid.New()
	conv := testConversation(convID, uuid.New(), uuid.New())

	cache.EXPECT().GetConversation(ctx, convID).Return(conv, nil)
	repo.EXPECT().DeleteByID(ctx, convID).Return(errors.New("db error"))

	if err := service.DeleteConversation(ctx, convID); err == nil {
		t.Fatal("expected error from repo.DeleteByID")
	}
}

func TestConversation_DeleteConversationGetByIDNotFound(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	cache := repomocks.NewMockConversationCache(ctrl)
	service := application.NewConversationService(repo, cache, nil)
	convID := uuid.New()

	cache.EXPECT().GetConversation(ctx, convID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByID(ctx, convID).Return(nil, repoerrs.ErrConversationNotFound)

	err := service.DeleteConversation(ctx, convID)
	if !errors.Is(err, errs.ErrorConversationNotFound) {
		t.Fatalf("expected conversation-not-found error, got %v", err)
	}
}

func TestConversation_DeleteConversationGetByIDInternalError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	cache := repomocks.NewMockConversationCache(ctrl)
	service := application.NewConversationService(repo, cache, nil)
	convID := uuid.New()

	cache.EXPECT().GetConversation(ctx, convID).Return(nil, errors.New("cache miss"))
	repo.EXPECT().GetByID(ctx, convID).Return(nil, errors.New("db error"))

	err := service.DeleteConversation(ctx, convID)
	if !errors.Is(err, errs.ErrorInternal) {
		t.Fatalf("expected internal error, got %v", err)
	}
}

// ── DeleteConversationForUser ─────────────────────────────────────────────────

func TestConversation_DeleteConversationForUserInvalidatesParticipantViews(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	cache := repomocks.NewMockConversationCache(ctrl)
	service := application.NewConversationService(repo, cache, nil)
	convID := uuid.New()
	userAID := uuid.New()
	userBID := uuid.New()
	conv := testConversation(convID, userAID, userBID)

	repo.EXPECT().GetByIDForUser(ctx, convID, userAID).Return(conv, nil)
	repo.EXPECT().DeleteByIDForUser(ctx, convID, userAID).Return(nil)
	cache.EXPECT().InvalidateConversation(ctx, convID, userAID, userBID).Return(nil)
	cache.EXPECT().InvalidateInbox(ctx, userAID).Return(nil)

	if err := service.DeleteConversationForUser(ctx, convID, userAID); err != nil {
		t.Fatalf("DeleteConversationForUser returned error: %v", err)
	}
}

func TestConversation_DeleteConversationForUserNotFound(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	service := application.NewConversationService(repo, nil, nil)
	convID := uuid.New()
	userID := uuid.New()

	repo.EXPECT().GetByIDForUser(ctx, convID, userID).Return(nil, repoerrs.ErrConversationNotFound)

	err := service.DeleteConversationForUser(ctx, convID, userID)
	if !errors.Is(err, errs.ErrorConversationNotFound) {
		t.Fatalf("expected conversation-not-found error, got %v", err)
	}
}

func TestConversation_DeleteConversationForUserInternalError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	service := application.NewConversationService(repo, nil, nil)
	convID := uuid.New()
	userID := uuid.New()

	repo.EXPECT().GetByIDForUser(ctx, convID, userID).Return(nil, errors.New("db error"))

	err := service.DeleteConversationForUser(ctx, convID, userID)
	if !errors.Is(err, errs.ErrorInternal) {
		t.Fatalf("expected internal error, got %v", err)
	}
}

func TestConversation_DeleteConversationForUserDeleteError(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	repo := repomocks.NewMockConversationRepository(ctrl)
	cache := repomocks.NewMockConversationCache(ctrl)
	service := application.NewConversationService(repo, cache, nil)
	convID := uuid.New()
	userAID := uuid.New()
	userBID := uuid.New()
	conv := testConversation(convID, userAID, userBID)

	repo.EXPECT().GetByIDForUser(ctx, convID, userAID).Return(conv, nil)
	repo.EXPECT().DeleteByIDForUser(ctx, convID, userAID).Return(errors.New("db error"))

	if err := service.DeleteConversationForUser(ctx, convID, userAID); err == nil {
		t.Fatal("expected error from repo.DeleteByIDForUser")
	}
}
