package redis_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/redis"
	pkgredis "github.com/PureTeamLead/parkly/pkg/cache/redis"
)

func newTestUser() *entity.User {
	return &entity.User{
		ID:        entity.UserID(uuid.New()),
		Email:     "redis@example.com",
		Password:  "hash",
		Firstname: "Redis",
		Lastname:  "Test",
		Role:      entity.UserRoleRegular,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}

func TestUserRepository_SetAndGetUser(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewUserRepository(cl)
	ctx := context.Background()

	user := newTestUser()

	if err := repo.SetUser(ctx, user); err != nil {
		t.Fatalf("SetUser: %v", err)
	}

	got, err := repo.GetByID(ctx, uuid.UUID(user.ID))
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Email != user.Email {
		t.Errorf("email mismatch: want %v got %v", user.Email, got.Email)
	}
}

func TestUserRepository_DeleteUser(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewUserRepository(cl)
	ctx := context.Background()

	user := newTestUser()

	if err := repo.SetUser(ctx, user); err != nil {
		t.Fatalf("SetUser: %v", err)
	}
	if err := repo.DeleteUser(ctx, uuid.UUID(user.ID)); err != nil {
		t.Fatalf("DeleteUser: %v", err)
	}

	_, err := repo.GetByID(ctx, uuid.UUID(user.ID))
	if !errors.Is(err, pkgredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got: %v", err)
	}
}

func TestUserRepository_GetByID_NotFound(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewUserRepository(cl)
	ctx := context.Background()

	_, err := repo.GetByID(ctx, uuid.New())
	if !errors.Is(err, pkgredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound for missing key, got: %v", err)
	}
}
