package cache

import (
	"context"
	"time"
)

// Basically the interface should be used in all repositories. In rare cases injection of pointer for implementation,
// for example Redis, could be used to access specific methods, such as Pub/Sub, TxPipeline, etc.

type Cache interface {
	HealthCheck(ctx context.Context) error
	Exists(ctx context.Context, keys ...string) (bool, error)
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	Get(ctx context.Context, key string, value any) error
	Delete(ctx context.Context, keys ...string) error
	Close(ctx context.Context) error
}
