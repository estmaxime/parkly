package dto_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
	domainerrs "github.com/estmaxime/parkly/services/user/internal/domain/errs"
	"github.com/estmaxime/parkly/services/user/internal/repository/postgres/dto"
)

func TestUserRoundTrip(t *testing.T) {
	t.Parallel()

	key, contentType := "users/1/avatar.png", "image/png"
	now := time.Now().UTC()

	user := &entity.User{
		ID:                entity.NewUserID(),
		Firstname:         "Ada",
		Lastname:          "Lovelace",
		Password:          "hash",
		Email:             "ada@parkly.test",
		AvatarStorageKey:  &key,
		AvatarContentType: &contentType,
		Role:              entity.OwnerRole,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	got, err := dto.UserFromEntity(user).ToEntity()
	if err != nil {
		t.Fatalf("ToEntity: %v", err)
	}

	if *got.AvatarStorageKey != key || *got.AvatarContentType != contentType || got.Password != "hash" ||
		got.Role != entity.OwnerRole || got.ID != user.ID || !got.CreatedAt.Equal(now) {
		t.Fatalf("round trip changed the user: %+v", got)
	}
}

func TestUserWithoutPassword(t *testing.T) {
	t.Parallel()

	user, err := entity.NewOAuthUser("Ada", "Lovelace", "ada@parkly.test", entity.UserRoleRegular)
	if err != nil {
		t.Fatalf("NewOAuthUser: %v", err)
	}

	row := dto.UserFromEntity(user)
	if row.Password != nil {
		t.Fatalf("an OAuth user must be stored with a NULL password, got %q", *row.Password)
	}

	got, err := row.ToEntity()
	if err != nil || got.Password != "" || got.AvatarStorageKey != nil {
		t.Fatalf("ToEntity: %+v, %v", got, err)
	}
}

func TestUserUnknownRole(t *testing.T) {
	t.Parallel()

	row := &dto.User{ID: uuid.New(), Role: "superuser"}

	if _, err := row.ToEntity(); !errors.Is(err, domainerrs.ErrInvalidUserRole) {
		t.Fatalf("expected ErrInvalidUserRole, got %v", err)
	}
}
