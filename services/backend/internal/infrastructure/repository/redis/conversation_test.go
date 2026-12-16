package redis_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/redis"
	pkgredis "github.com/PureTeamLead/parkly/pkg/cache/redis"
)

func newTestConversation() *aggregate.Conversation {
	now := time.Now().UTC()
	return &aggregate.Conversation{
		ID:        entity.ConversationID(uuid.New()),
		User1ID:   entity.UserID(uuid.New()),
		User2ID:   entity.UserID(uuid.New()),
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestConversationRepository_SetAndGetConversation(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewConversationRepository(cl)
	ctx := context.Background()

	conv := newTestConversation()

	if err := repo.SetConversation(ctx, conv); err != nil {
		t.Fatalf("SetConversation: %v", err)
	}

	got, err := repo.GetConversation(ctx, uuid.UUID(conv.ID))
	if err != nil {
		t.Fatalf("GetConversation: %v", err)
	}
	if got.ID != conv.ID {
		t.Errorf("ID mismatch: want %v got %v", conv.ID, got.ID)
	}
}

func TestConversationRepository_GetConversation_NotFound(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewConversationRepository(cl)
	ctx := context.Background()

	_, err := repo.GetConversation(ctx, uuid.New())
	if !errors.Is(err, pkgredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound for missing key, got: %v", err)
	}
}

func TestConversationRepository_SetAndGetInbox(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewConversationRepository(cl)
	ctx := context.Background()

	userID := uuid.New()
	convs := []*aggregate.Conversation{newTestConversation(), newTestConversation()}

	if err := repo.SetInbox(ctx, userID, convs); err != nil {
		t.Fatalf("SetInbox: %v", err)
	}

	got, err := repo.GetInbox(ctx, userID)
	if err != nil {
		t.Fatalf("GetInbox: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("expected 2 conversations, got %d", len(got))
	}
}

func TestConversationRepository_InvalidateConversation(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewConversationRepository(cl)
	ctx := context.Background()

	conv := newTestConversation()
	user1ID := uuid.UUID(conv.User1ID)
	user2ID := uuid.UUID(conv.User2ID)

	if err := repo.SetConversation(ctx, conv); err != nil {
		t.Fatalf("SetConversation: %v", err)
	}

	if err := repo.InvalidateConversation(ctx, uuid.UUID(conv.ID), user1ID, user2ID); err != nil {
		t.Fatalf("InvalidateConversation: %v", err)
	}

	_, err := repo.GetConversation(ctx, uuid.UUID(conv.ID))
	if !errors.Is(err, pkgredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound after invalidate, got: %v", err)
	}
}
