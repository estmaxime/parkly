package redis

import (
	"errors"
	"fmt"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/redis/go-redis/v9"
	"net"
)

import (
	"context"
	"time"
)

func (cl *RedisClient) HealthCheck(ctx context.Context) error {
	if err := cl.c.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	return nil
}

func (cl *RedisClient) Exists(ctx context.Context, keys ...string) (bool, error) {
	count, err := cl.c.Exists(ctx, keys...).Result()
	return count > 0, err
}

func (cl *RedisClient) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	const op = "redis.Set"
	err := cl.c.Set(ctx, key, value, ttl).Err()
	return cl.handleErr(op, err)
}

func (cl *RedisClient) Get(ctx context.Context, key string, value any) error {
	const op = "redis.Get"
	err := cl.c.Get(ctx, key).Scan(value)
	return cl.handleErr(op, err)
}

// StructSet hash structures(struct fields, maps, key-value string pairs)
func (cl *RedisClient) StructSet(ctx context.Context, key string, ttl time.Duration, values ...any) error {
	const op = "redis.StructSet"
	if err := cl.c.HSet(ctx, key, values...).Err(); err != nil {
		return cl.handleErr(op, err)
	}

	if ttl > 0 {
		if err := cl.c.Expire(ctx, key, ttl).Err(); err != nil {
			return cl.handleErr(op, err)
		}
	}
	return nil
}

// StructFieldGet a concrete field from the hashed struct
func (cl *RedisClient) StructFieldGet(ctx context.Context, key string, field string, result any) error {
	const op = "redis.StructFieldGet"
	err := cl.c.HGet(ctx, key, field).Scan(result)
	return cl.handleErr(op, err)
}

// Delete the pair by key
func (cl *RedisClient) Delete(ctx context.Context, keys ...string) error {
	const op = "redis.Delete"
	err := cl.c.Del(ctx, keys...).Err()
	return cl.handleErr(op, err)
}

// Pipeline for batch operations
func (cl *RedisClient) Pipeline() redis.Pipeliner {
	return cl.c.Pipeline()
}

// TxPipeline Transaction support
func (cl *RedisClient) TxPipeline() redis.Pipeliner {
	return cl.c.TxPipeline()
}

func (cl *RedisClient) Close(ctx context.Context) error {
	return utils.StopWithContext(ctx, cl.c.Close)
}

func (cl *RedisClient) handleErr(op string, err error) error {
	if err == nil {
		return nil
	}

	var netErr net.Error
	switch {
	case errors.Is(err, redis.Nil):
		return fmt.Errorf("%s: %w", op, ErrNotFound)
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("%s: %w", op, ErrOpTimeout)
	case errors.Is(err, redis.ErrInvalidCommand):
		return fmt.Errorf("%s: %w", op, ErrInvalidCmd)
	case errors.As(err, &netErr):
		return fmt.Errorf("%s: %w", op, ErrCacheUnavailable)
	default:
		return fmt.Errorf("%s: unknown error: %w", op, err)
	}
}
