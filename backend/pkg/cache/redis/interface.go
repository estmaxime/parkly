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

// ZAdd adds a single member with the given score to the sorted set at key.
func (cl *RedisClient) ZAdd(ctx context.Context, key string, score float64, member string) error {
	return cl.handleErr(cl.c.ZAdd(ctx, key, redis.Z{Score: score, Member: member}).Err())
}

// ZRevRange returns members of the sorted set at key in descending score order,
// from index start to stop (both inclusive, 0-based).
func (cl *RedisClient) ZRevRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	res, err := cl.c.ZRevRange(ctx, key, start, stop).Result()
	if err != nil {
		return nil, cl.handleErr(err)
	}
	return res, nil
}

// ZRem removes one or more members from the sorted set at key.
func (cl *RedisClient) ZRem(ctx context.Context, key string, members ...string) error {
	args := make([]any, len(members))
	for i, m := range members {
		args[i] = m
	}
	return cl.handleErr(cl.c.ZRem(ctx, key, args...).Err())
}

// ZRemRangeByRank removes all elements in the sorted set stored at key with rank
// between start and stop. Rank 0 is the lowest-scoring element.
func (cl *RedisClient) ZRemRangeByRank(ctx context.Context, key string, start, stop int64) error {
	return cl.handleErr(cl.c.ZRemRangeByRank(ctx, key, start, stop).Err())
}

// Expire sets a timeout on key. Returns an error if the key does not exist.
func (cl *RedisClient) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return cl.handleErr(cl.c.Expire(ctx, key, ttl).Err())
}

// Incr increments the integer value at key by 1 and returns the new value.
// If the key does not exist it is set to 0 before the operation.
func (cl *RedisClient) Incr(ctx context.Context, key string) (int64, error) {
	val, err := cl.c.Incr(ctx, key).Result()
	if err != nil {
		return 0, cl.handleErr(err)
	}
	return val, nil
}

// Decr decrements the integer value at key by 1 and returns the new value.
// If the key does not exist it is set to 0 before the operation.
func (cl *RedisClient) Decr(ctx context.Context, key string) (int64, error) {
	val, err := cl.c.Decr(ctx, key).Result()
	if err != nil {
		return 0, cl.handleErr(err)
	}
	return val, nil
}

// GetInt returns the integer value stored at key.
func (cl *RedisClient) GetInt(ctx context.Context, key string) (int64, error) {
	val, err := cl.c.Get(ctx, key).Int64()
	if err != nil {
		return 0, cl.handleErr(err)
	}
	return val, nil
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
