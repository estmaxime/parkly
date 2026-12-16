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

func newTestMessage(convID entity.ConversationID) *aggregate.Message {
	return &aggregate.Message{
		ID:             entity.MessageID(uuid.New()),
		ConversationID: convID,
		SenderID:       entity.UserID(uuid.New()),
		Content:        "Hello world",
		Status:         entity.MessageStatusSent,
		SentAt:         time.Now().UTC(),
		IsEdited:       false,
	}
}

func TestMessageRepository_AddAndGetMessage(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewMessageRepository(cl)
	ctx := context.Background()

	convID := entity.ConversationID(uuid.New())
	msg := newTestMessage(convID)

	if err := repo.AddMessage(ctx, msg); err != nil {
		t.Fatalf("AddMessage: %v", err)
	}

	got, err := repo.GetMessage(ctx, uuid.UUID(msg.ID))
	if err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	if got.Content != msg.Content {
		t.Errorf("Content mismatch: want %v got %v", msg.Content, got.Content)
	}
}

func TestMessageRepository_GetMessage_NotFound(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewMessageRepository(cl)
	ctx := context.Background()

	_, err := repo.GetMessage(ctx, uuid.New())
	if !errors.Is(err, pkgredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound for missing key, got: %v", err)
	}
}

func TestMessageRepository_RemoveMessage(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewMessageRepository(cl)
	ctx := context.Background()

	convID := entity.ConversationID(uuid.New())
	msg := newTestMessage(convID)

	if err := repo.AddMessage(ctx, msg); err != nil {
		t.Fatalf("AddMessage: %v", err)
	}

	if err := repo.RemoveMessage(ctx, uuid.UUID(msg.ID), uuid.UUID(convID)); err != nil {
		t.Fatalf("RemoveMessage: %v", err)
	}

	_, err := repo.GetMessage(ctx, uuid.UUID(msg.ID))
	if !errors.Is(err, pkgredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound after remove, got: %v", err)
	}
}

func TestMessageRepository_UnreadCounter(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewMessageRepository(cl)
	ctx := context.Background()

	convID := uuid.New()
	readerID := uuid.New()

	// Initial count should be 0 (cache miss returns 0)
	count, err := repo.GetUnreadCount(ctx, convID, readerID)
	if err != nil {
		t.Fatalf("GetUnreadCount: %v", err)
	}
	if count != 0 {
		t.Errorf("expected 0 unread count initially, got %d", count)
	}

	// Increment twice
	if err = repo.IncrUnread(ctx, convID, readerID); err != nil {
		t.Fatalf("IncrUnread: %v", err)
	}
	if err = repo.IncrUnread(ctx, convID, readerID); err != nil {
		t.Fatalf("IncrUnread: %v", err)
	}

	count, err = repo.GetUnreadCount(ctx, convID, readerID)
	if err != nil {
		t.Fatalf("GetUnreadCount: %v", err)
	}
	if count != 2 {
		t.Errorf("expected 2 unread count, got %d", count)
	}

	// Decrement once
	if err = repo.DecrUnread(ctx, convID, readerID); err != nil {
		t.Fatalf("DecrUnread: %v", err)
	}

	count, err = repo.GetUnreadCount(ctx, convID, readerID)
	if err != nil {
		t.Fatalf("GetUnreadCount: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 unread count after decrement, got %d", count)
	}
}
