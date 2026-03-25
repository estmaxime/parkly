package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/redis/go-redis/v9"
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
	err := cl.c.Set(ctx, key, value, ttl).Err()
	return cl.handleErr(err)
}

func (cl *RedisClient) Get(ctx context.Context, key string, value any) error {
	err := cl.c.Get(ctx, key).Scan(value)
	return cl.handleErr(err)
}

// StructSet hash structures (struct fields, maps, key-value string pairs)
func (cl *RedisClient) StructSet(ctx context.Context, key string, ttl time.Duration, values ...any) error {
	if err := cl.c.HSet(ctx, key, values...).Err(); err != nil {
		return cl.handleErr(err)
	}

	if ttl > 0 {
		if err := cl.c.Expire(ctx, key, ttl).Err(); err != nil {
			return cl.handleErr(err)
		}
	}
	return nil
}

// StructFieldGet a concrete field from the hashed struct
func (cl *RedisClient) StructFieldGet(ctx context.Context, key string, field string, result any) error {
	err := cl.c.HGet(ctx, key, field).Scan(result)
	return cl.handleErr(err)
}

// SetJSON marshals value to JSON and stores the bytes under key with the given TTL.
func (cl *RedisClient) SetJSON(ctx context.Context, key string, value any, ttl time.Duration) error {
	const op = "RedisClient.SetJSON"
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("%s: marshal: %w", op, err)
	}
	return cl.handleErr(cl.c.Set(ctx, key, data, ttl).Err())
}

// GetJSON fetches the raw bytes stored under key and unmarshals them into dest.
func (cl *RedisClient) GetJSON(ctx context.Context, key string, dest any) error {
	const op = "RedisClient.GetJSON"
	data, err := cl.c.Get(ctx, key).Bytes()
	if err != nil {
		return cl.handleErr(err)
	}
	if err = json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("%s: unmarshal: %w", op, err)
	}
	return nil
}

// Delete the pair by key
func (cl *RedisClient) Delete(ctx context.Context, keys ...string) error {
	err := cl.c.Del(ctx, keys...).Err()
	return cl.handleErr(err)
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

func (cl *RedisClient) handleErr(err error) error {
	if err == nil {
		return nil
	}

	var netErr net.Error
	switch {
	case errors.Is(err, redis.Nil):
		return ErrNotFound
	case errors.Is(err, context.DeadlineExceeded):
		return ErrOpTimeout
	case errors.Is(err, redis.ErrInvalidCommand):
		return ErrInvalidCmd
	case errors.As(err, &netErr):
		return ErrCacheUnavailable
	default:
		return ErrUnknown
	}
}
