// Package redis holds the user service's Redis cache of users.
package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/cache/redis"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/user/internal/repository/errs"
	"github.com/estmaxime/parkly/services/user/internal/service"
)

const userKeyPrefix = "users:"

// UserRepository caches users by ID in Redis.
type UserRepository struct {
	rds *redis.Client
	ttl time.Duration
}

var _ service.UserCache = (*UserRepository)(nil)

// NewUserRepository returns a UserRepository on rds.
func NewUserRepository(rds *redis.Client) *UserRepository {
	return &UserRepository{
		rds: rds,
		ttl: userTTL,
	}
}

// SetUser caches user.
func (r *UserRepository) SetUser(ctx context.Context, user *entity.User) error {
	const op = "redis.(UserRepository).SetUser"

	if err := r.rds.SetJSON(ctx, userKeyPrefix+user.ID.String(), user, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// GetByID returns the cached user, or ErrCacheMiss.
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	const op = "redis.(UserRepository).GetByID"

	var user entity.User
	if err := r.rds.GetJSON(ctx, userKeyPrefix+id.String(), &user); err != nil {
		if errors.Is(err, redis.ErrNotFound) {
			return nil, repoerrs.ErrCacheMiss
		}

		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &user, nil
}

// DeleteUser drops the cached user.
func (r *UserRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	const op = "redis.(UserRepository).DeleteUser"

	if err := r.rds.Delete(ctx, userKeyPrefix+id.String()); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
