package handler

import (
	"net/http"
	"testing"

	"github.com/PureTeamLead/parkly/internal/config"
	rediscfg "github.com/PureTeamLead/parkly/pkg/cache/redis"
	postgrescfg "github.com/PureTeamLead/parkly/pkg/storage/postgres"
	healthlib "github.com/hellofresh/health-go/v5"
	"go.uber.org/zap"
)

func TestHealthHandlerHealth(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		wantStatus int
	}{
		{name: "alive", wantStatus: http.StatusOK},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, c, rec := newJSONContext(t, http.MethodGet, "/health", "")
			h := &HealthHandler{l: zap.NewNop()}
			if err := h.Health(c); err != nil {
				t.Fatalf("Health: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d", testCase.wantStatus, rec.Code)
			}
		})
	}
}

func TestNewHealthHandler(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
		cfg  *config.Config
	}{
		{
			name: "registers dependency checks",
			cfg: &config.Config{
				DB:          postgrescfg.Config{Username: "user", Password: "pass", Host: "127.0.0.1", Port: 5432, Database: "parkly"},
				RedisConfig: rediscfg.Config{Host: "127.0.0.1", Port: 6379, Password: "pass", Database: 0},
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			h, err := NewHealthHandler(zap.NewNop(), testCase.cfg, nil, nil)
			if err != nil {
				t.Fatalf("NewHealthHandler: %v", err)
			}
			if h == nil || h.registry == nil {
				t.Fatal("expected initialized health handler")
			}
		})
	}
}

func TestHealthHandlerReady(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		wantStatus int
	}{
		{name: "ready with empty registry", wantStatus: http.StatusOK},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			registry, err := healthlib.New()
			if err != nil {
				t.Fatalf("create health registry: %v", err)
			}
			_, c, rec := newJSONContext(t, http.MethodGet, "/ready", "")
			h := &HealthHandler{l: zap.NewNop(), registry: registry}
			if err := h.Ready(c); err != nil {
				t.Fatalf("Ready: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}
}
