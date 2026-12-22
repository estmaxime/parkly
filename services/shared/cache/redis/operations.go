package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/estmaxime/parkly/services/shared/observability"
)

func (cl *Client) HealthCheck(ctx context.Context) error {
	if err := cl.c.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	return nil
}

func (cl *Client) Exists(ctx context.Context, keys ...string) (bool, error) {
	count, err := cl.c.Exists(ctx, keys...).Result()

	return count > 0, err
}

func (cl *Client) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	err := cl.c.Set(ctx, key, value, ttl).Err()

	return cl.handleErr(err)
}

func (cl *Client) Get(ctx context.Context, key string, value any) error {
	err := cl.c.Get(ctx, key).Scan(value)

	return cl.handleErr(err)
}

// StructSet hash structures (struct fields, maps, key-value string pairs).
func (cl *Client) StructSet(ctx context.Context, key string, ttl time.Duration, values ...any) error {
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

// StructFieldGet a concrete field from the hashed struct.
func (cl *Client) StructFieldGet(ctx context.Context, key, field string, result any) error {
	err := cl.c.HGet(ctx, key, field).Scan(result)

	return cl.handleErr(err)
}

// SetJSON marshals value to JSON and stores the bytes under key with the given TTL.
func (cl *Client) SetJSON(ctx context.Context, key string, value any, ttl time.Duration) error {
	const op = "RedisClient.SetJSON"

	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("%s: marshal: %w", op, err)
	}

	return cl.handleErr(cl.c.Set(ctx, key, data, ttl).Err())
}

// GetJSON fetches the raw bytes stored under key and unmarshals them into dest.
func (cl *Client) GetJSON(ctx context.Context, key string, dest any) error {
	const op = "RedisClient.GetJSON"

	data, err := cl.c.Get(ctx, key).Bytes()
	cl.lookups.Add(ctx, key, lookupResult(err))

	if err != nil {
		return cl.handleErr(err)
	}

	if err = json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("%s: unmarshal: %w", op, err)
	}

	return nil
}

// Delete the pair by key.
func (cl *Client) Delete(ctx context.Context, keys ...string) error {
	err := cl.c.Del(ctx, keys...).Err()

	return cl.handleErr(err)
}

// ZAdd adds a single member with the given score to the sorted set at key.
func (cl *Client) ZAdd(ctx context.Context, key string, score float64, member string) error {
	return cl.handleErr(cl.c.ZAdd(ctx, key, redis.Z{Score: score, Member: member}).Err())
}

// ZRem removes one or more members from the sorted set at key.
func (cl *Client) ZRem(ctx context.Context, key string, members ...string) error {
	args := make([]any, len(members))
	for i, m := range members {
		args[i] = m
	}

	return cl.handleErr(cl.c.ZRem(ctx, key, args...).Err())
}

// ZRemRangeByRank removes all elements in the sorted set stored at key with rank
// between start and stop. Rank 0 is the lowest-scoring element.
func (cl *Client) ZRemRangeByRank(ctx context.Context, key string, start, stop int64) error {
	return cl.handleErr(cl.c.ZRemRangeByRank(ctx, key, start, stop).Err())
}

// Expire sets a timeout on key. Returns an error if the key does not exist.
func (cl *Client) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return cl.handleErr(cl.c.Expire(ctx, key, ttl).Err())
}

// Incr increments the integer value at key by 1 and returns the new value.
// If the key does not exist it is set to 0 before the operation.
func (cl *Client) Incr(ctx context.Context, key string) (int64, error) {
	val, err := cl.c.Incr(ctx, key).Result()
	if err != nil {
		return 0, cl.handleErr(err)
	}

	return val, nil
}

// Decr decrements the integer value at key by 1 and returns the new value.
// If the key does not exist it is set to 0 before the operation.
func (cl *Client) Decr(ctx context.Context, key string) (int64, error) {
	val, err := cl.c.Decr(ctx, key).Result()
	if err != nil {
		return 0, cl.handleErr(err)
	}

	return val, nil
}

// GetInt returns the integer value stored at key.
func (cl *Client) GetInt(ctx context.Context, key string) (int64, error) {
	val, err := cl.c.Get(ctx, key).Int64()
	if err != nil {
		return 0, cl.handleErr(err)
	}

	return val, nil
}

// Pipeline for batch operations.
func (cl *Client) Pipeline() redis.Pipeliner {
	return cl.c.Pipeline()
}

// TxPipeline Transaction support.
func (cl *Client) TxPipeline() redis.Pipeliner {
	return cl.c.TxPipeline()
}

func (cl *Client) Close(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		errCh <- cl.c.Close()
	}()

	select {
	case <-ctx.Done():
		return fmt.Errorf("close redis client: %w", ctx.Err())
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("close redis client: %w", err)
		}

		return nil
	}
}

func lookupResult(err error) observability.CacheResult {
	switch {
	case err == nil:
		return observability.CacheHit
	case errors.Is(err, redis.Nil):
		return observability.CacheMiss
	default:
		return observability.CacheError
	}
}

func (cl *Client) handleErr(err error) error {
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
