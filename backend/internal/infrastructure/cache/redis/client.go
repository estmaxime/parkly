package redis

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9/maintnotifications"
	"net"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	c *redis.Client
}

func NewClient(ctx context.Context, cfg *Config) (*RedisClient, error) {
	const op = "redis.NewClient"

	client := redis.NewClient(&redis.Options{
		Addr:            net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Username:        cfg.Username, // use your Redis user. More info https://redis.io/docs/latest/operate/oss_and_stack/management/security/acl/
		Password:        cfg.Password, // use your Redis password
		MaxRetries:      cfg.Retries,
		Protocol:        cfg.Protocol, // Redis Protocol used, could be 2 or 3
		DB:              cfg.Database, // Number of database used, should be of type int
		MinRetryBackoff: cfg.MinRetryBackoff,
		MaxRetryBackoff: cfg.MaxRetryBackoff,
		DialTimeout:     cfg.DialTimeout,
		ReadTimeout:     cfg.ReadTimeout,
		WriteTimeout:    cfg.WriteTimeout,
		PoolSize:        cfg.PoolSize,
		MinIdleConns:    cfg.MinIdleConns,
		// Specifically for Redis maintenance
		MaintNotificationsConfig: &maintnotifications.Config{
			Mode:                       maintnotifications.ModeEnabled,
			EndpointType:               maintnotifications.EndpointTypeExternalIP,
			HandoffTimeout:             10 * time.Second,
			RelaxedTimeout:             10 * time.Second,
			PostHandoffRelaxedDuration: 10 * time.Second,
			MaxHandoffRetries:          5,
		},
	})

	c := &RedisClient{client}

	// Test connection
	testCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := c.HealthCheck(testCtx); err != nil {
		return nil, fmt.Errorf("%s: failed to connect Redis: %w", op, err)
	}

	return c, nil
}
