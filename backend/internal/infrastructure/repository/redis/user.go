package redis

import (
	"context"
	"fmt"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/PureTeamLead/parkly/pkg/cache/redis"
	"github.com/google/uuid"
	"time"
)

const (
	userKeyPrefix = "users:"
)

type UserRepository struct {
	rds *redis.RedisClient
	ttl time.Duration
}

func NewUserRepository(rds *redis.RedisClient, ttl time.Duration) *UserRepository {
	return &UserRepository{
		rds: rds,
		ttl: ttl,
	}
}

func (r *UserRepository) SetUser(ctx context.Context, user *entities.User) error {
	const op = "redis.(UserRepository).SetUser"
	if err := r.rds.SetJSON(ctx, userKeyPrefix+user.ID.String(), user, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	const op = "redis.(UserRepository).GetByID"
	var user entities.User
	if err := r.rds.GetJSON(ctx, userKeyPrefix+id.String(), &user); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return &user, nil
}

func (r *UserRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	const op = "redis.(UserRepository).DeleteUser"
	if err := r.rds.Delete(ctx, userKeyPrefix+id.String()); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
