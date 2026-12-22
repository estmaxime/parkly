package redis_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/user/internal/repository/errs"
	"github.com/estmaxime/parkly/services/user/internal/repository/redis"
)

func newTestUser() *entity.User {
	key, contentType := "users/1/avatar.png", "image/png"

	return &entity.User{
		ID:                entity.NewUserID(),
		Email:             "redis@example.com",
		Password:          "hash",
		Firstname:         "Redis",
		Lastname:          "Test",
		AvatarStorageKey:  &key,
		AvatarContentType: &contentType,
		Role:              entity.UserRoleRegular,
		CreatedAt:         time.Now().UTC(),
		UpdatedAt:         time.Now().UTC(),
	}
}

func TestUserRepository_SetAndGetUser(t *testing.T) {
	t.Parallel()

	repo := redis.NewUserRepository(newTestRedisClient(t))
	user := newTestUser()

	if err := repo.SetUser(t.Context(), user); err != nil {
		t.Fatalf("SetUser: %v", err)
	}

	got, err := repo.GetByID(t.Context(), user.ID.UUID())
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}

	if got.Email != user.Email || got.Role != user.Role || *got.AvatarStorageKey != *user.AvatarStorageKey {
		t.Errorf("cached user differs: want %+v got %+v", user, got)
	}
}

func TestUserRepository_DeleteUser(t *testing.T) {
	t.Parallel()

	repo := redis.NewUserRepository(newTestRedisClient(t))
	user := newTestUser()

	if err := repo.SetUser(t.Context(), user); err != nil {
		t.Fatalf("SetUser: %v", err)
	}

	if err := repo.DeleteUser(t.Context(), user.ID.UUID()); err != nil {
		t.Fatalf("DeleteUser: %v", err)
	}

	if _, err := repo.GetByID(t.Context(), user.ID.UUID()); !errors.Is(err, repoerrs.ErrCacheMiss) {
		t.Errorf("expected ErrCacheMiss after delete, got: %v", err)
	}
}

func TestUserRepository_GetByID_Miss(t *testing.T) {
	t.Parallel()

	repo := redis.NewUserRepository(newTestRedisClient(t))

	if _, err := repo.GetByID(t.Context(), uuid.New()); !errors.Is(err, repoerrs.ErrCacheMiss) {
		t.Errorf("expected ErrCacheMiss for a missing key, got: %v", err)
	}
}
