package redis_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	cache "github.com/estmaxime/parkly/services/shared/cache/redis"
)

func newTestRedisClient(t *testing.T) *cache.Client {
	t.Helper()

	s := miniredis.RunT(t)

	port, err := strconv.Atoi(s.Port())
	if err != nil {
		t.Fatalf("parse port %q: %v", s.Port(), err)
	}

	cl, err := cache.NewClient(context.Background(), &cache.Config{
		Host:            s.Host(),
		Port:            port,
		Username:        "",
		Password:        "",
		Database:        0,
		Protocol:        2,
		Retries:         1,
		MinRetryBackoff: 8 * time.Millisecond,
		MaxRetryBackoff: 512 * time.Millisecond,
		DialTimeout:     5 * time.Second,
		ReadTimeout:     3 * time.Second,
		WriteTimeout:    3 * time.Second,
		PoolSize:        5,
		MinIdleConns:    1,
	})
	if err != nil {
		t.Fatalf("newTestRedisClient: %v", err)
	}

	return cl
}
