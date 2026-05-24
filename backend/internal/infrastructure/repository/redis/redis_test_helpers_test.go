package redis_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	pkgredis "github.com/PureTeamLead/parkly/pkg/cache/redis"
)

func newTestRedisClient(t *testing.T) *pkgredis.RedisClient {
	t.Helper()
	s := miniredis.RunT(t)
	port := mustParseInt(t, s.Port())
	cfg := &pkgredis.Config{
		Host:            s.Host(),
		Port:            port,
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
	}
	cl, err := pkgredis.NewClient(context.Background(), cfg)
	if err != nil {
		t.Fatalf("newTestRedisClient: %v", err)
	}
	return cl
}

func mustParseInt(t *testing.T, s string) int {
	t.Helper()
	var n int
	if _, err := fmt.Sscanf(s, "%d", &n); err != nil {
		t.Fatalf("parse port %q: %v", s, err)
	}
	return n
}
