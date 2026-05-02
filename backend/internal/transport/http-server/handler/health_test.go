package handler_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/PureTeamLead/parkly/internal/config"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/pkg/cache/redis"
	"github.com/PureTeamLead/parkly/pkg/payment/stripe"
	"github.com/PureTeamLead/parkly/pkg/storage/object/s3"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newTestHealthHandler(t *testing.T) *handler.HealthHandler {
	t.Helper()
	cfg := &config.Config{
		DB: postgres.Config{
			Username: "fake", Password: "fake",
			Host: "127.0.0.1", Port: 19999,
			Database: "fake",
		},
		RedisConfig: redis.Config{
			Host: "127.0.0.1", Port: 19998,
			Password:     "fake",
			DialTimeout:  time.Second,
			ReadTimeout:  time.Second,
			WriteTimeout: time.Second,
		},
	}
	s3Client, err := s3.NewClient(context.Background(), &s3.Config{
		AccessKeyID: "fake", SecretAccessKey: "fake",
		Region: "us-east-1", BucketName: "fake-bucket",
		Endpoint:                   "http://127.0.0.1:19997",
		UploadLinkExpirationTime:   15 * time.Minute,
		DownloadLinkExpirationTime: time.Hour,
		MaxUploadSizeMB:            10,
	})
	require.NoError(t, err)
	stripeClient := stripe.NewClient(context.Background(), &stripe.Config{
		SecretKey:     "sk_test_fakefakefakefakefakefakefakefakefakefakefakefakefakefakefake",
		WebhookSecret: "whsec_fakefakefakefakefakefakefakefakefakefakefakefakefakefake",
	})
	h, err := handler.NewHealthHandler(zap.NewNop(), cfg, s3Client, stripeClient)
	require.NoError(t, err)
	return h
}

func TestHealthHandler_NewHealthHandler(t *testing.T) {
	t.Run("creates handler successfully", func(t *testing.T) {
		h := newTestHealthHandler(t)
		assert.NotNil(t, h)
	})
}

func TestHealthHandler_Health(t *testing.T) {
	t.Run("returns 200 with status ok", func(t *testing.T) {
		e := newTestEcho(t)
		h := newTestHealthHandler(t)
		c, rec := jsonCtx(e, http.MethodGet, "/health", "")

		require.NoError(t, h.Health(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), "ok")
	})
}

func TestHealthHandler_Ready(t *testing.T) {
	// Not parallel: makes real TCP connection attempts
	t.Run("returns nil without panicking", func(t *testing.T) {
		e := newTestEcho(t)
		h := newTestHealthHandler(t)
		c, _ := jsonCtx(e, http.MethodGet, "/ready", "")

		err := h.Ready(c)
		require.NoError(t, err)
	})
}
