package redis

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"

	"github.com/estmaxime/parkly/services/shared/observability"
)

type Client struct {
	c       *redis.Client
	lookups observability.CacheLookups
}

func NewClient(ctx context.Context, cfg *Config) (*Client, error) {
	const op = "redis.NewClient"

	client := redis.NewClient(&redis.Options{
		Addr:            net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Username:        cfg.Username,
		Password:        cfg.Password,
		MaxRetries:      cfg.Retries,
		Protocol:        cfg.Protocol,
		DB:              cfg.Database,
		MinRetryBackoff: cfg.MinRetryBackoff,
		MaxRetryBackoff: cfg.MaxRetryBackoff,
		DialTimeout:     cfg.DialTimeout,
		ReadTimeout:     cfg.ReadTimeout,
		WriteTimeout:    cfg.WriteTimeout,
		PoolSize:        cfg.PoolSize,
		MinIdleConns:    cfg.MinIdleConns,
	})

	if err := instrument(client); err != nil {
		return nil, fmt.Errorf("%s: %w", op, errors.Join(err, client.Close()))
	}

	c := &Client{c: client, lookups: observability.NewCacheLookups()}

	// Test connection
	testCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := c.HealthCheck(testCtx); err != nil {
		return nil, fmt.Errorf("%s: failed to connect Redis: %w", op, err)
	}

	return c, nil
}

// instrument traces every command and measures the connection pool. Spans have the command's
// name only: its arguments are the cached users and listings.
func instrument(client *redis.Client) error {
	if err := redisotel.InstrumentTracing(client, redisotel.WithDBStatement(false), redisotel.WithDialFilter(true)); err != nil {
		return fmt.Errorf("trace redis: %w", err)
	}

	if err := redisotel.InstrumentMetrics(client); err != nil {
		return fmt.Errorf("measure redis: %w", err)
	}

	return nil
}
