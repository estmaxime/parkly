package handler

import (
	"context"
	"fmt"
	"github.com/PureTeamLead/parkly/internal/config"
	"github.com/PureTeamLead/parkly/pkg/payment/stripe"
	"github.com/PureTeamLead/parkly/pkg/storage/object/s3"
	"net/http"
	"time"

	healthlib "github.com/hellofresh/health-go/v5"
	healthPg "github.com/hellofresh/health-go/v5/checks/postgres"
	heatlhRedis "github.com/hellofresh/health-go/v5/checks/redis"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

const readinessTimeout = 3 * time.Second

// HealthHandler serves /health (liveness) and /ready (readiness).
type HealthHandler struct {
	l        *zap.Logger
	registry *healthlib.Health
}

func NewHealthHandler(l *zap.Logger, cfg *config.Config, s3Client *s3.S3Client, stripeClient *stripe.Client) (*HealthHandler, error) {
	h, err := healthlib.New(healthlib.WithComponent(healthlib.Component{
		Name:    "parkly-app",
		Version: "v1.0",
	}), healthlib.WithSystemInfo())
	if err != nil {
		return nil, fmt.Errorf("failed to create health handler: %w", err)
	}

	_ = h.Register(healthlib.Config{
		Name:      "postgresql",
		Timeout:   readinessTimeout,
		SkipOnErr: false,
		Check: healthPg.New(healthPg.Config{
			DSN: fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
				cfg.DB.Username, cfg.DB.Password, cfg.DB.Host, cfg.DB.Port, cfg.DB.Database),
		}),
	})

	_ = h.Register(healthlib.Config{
		Name:      "redis",
		Timeout:   readinessTimeout,
		SkipOnErr: true,
		Check: heatlhRedis.New(heatlhRedis.Config{
			DSN: fmt.Sprintf("redis://%s:%s@%s:%d/%d",
				cfg.RedisConfig.Username, cfg.RedisConfig.Password, cfg.RedisConfig.Host, cfg.RedisConfig.Port, cfg.RedisConfig.Database),
		}),
	})

	_ = h.Register(healthlib.Config{
		Name:      "s3",
		Timeout:   readinessTimeout,
		SkipOnErr: false,
		Check: func(ctx context.Context) error {
			return s3Client.TestConnection(ctx)
		},
	})

	_ = h.Register(healthlib.Config{
		Name:      "stripe",
		Timeout:   readinessTimeout,
		SkipOnErr: false,
		Check: func(ctx context.Context) error {
			return stripeClient.TestConnection(ctx)
		},
	})

	return &HealthHandler{registry: h, l: l}, nil
}

// Health is the liveness probe. The process is alive if it can serve HTTP —
// no dependency checks needed.
func (h *HealthHandler) Health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func (h *HealthHandler) Ready(c echo.Context) error {
	h.registry.HandlerFunc(c.Response().Writer, c.Request())
	return nil
}
