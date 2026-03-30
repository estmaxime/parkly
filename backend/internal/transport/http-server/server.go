package http_server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"
)

// TODO: add TLS for http server
// TODO: shutdown all handlers gracefully on server shutdown

type ServerConfig struct {
	Host        string        `yaml:"host"         env:"HTTP_HOST"         env-default:"0.0.0.0" validate:"required,hostname_rfc1123|ip"`
	Port        string        `yaml:"port"         env:"HTTP_PORT"         env-default:"8080"    validate:"required"`
	RWTimeout   time.Duration `yaml:"rw_timeout"   env:"HTTP_RW_TIMEOUT"   env-default:"15s"     validate:"required,min=0"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env:"HTTP_IDLE_TIMEOUT" env-default:"60s"     validate:"required,min=0"`
}

type SwaggerConfig struct {
	Enabled bool `yaml:"enabled" env:"SWAGGER_ENABLED" env-default:"false"`
}

type Server struct {
	srv    *http.Server
	logger *zap.Logger
}

func NewServer(cfg ServerConfig, handler http.Handler, logger *zap.Logger) *Server {
	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
	return &Server{
		srv: &http.Server{
			Addr:              addr,
			Handler:           handler,
			ReadHeaderTimeout: cfg.RWTimeout,
			ReadTimeout:       cfg.RWTimeout,
			WriteTimeout:      cfg.RWTimeout,
			IdleTimeout:       cfg.IdleTimeout,
		},
		logger: logger,
	}
}

func (s *Server) Run() {
	err := s.srv.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		s.logger.Error("Failed server serving", zap.Error(err))
	}
}

func (s *Server) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.srv.Shutdown(ctx); err != nil {
		s.logger.Error("server shutdown failed", zap.Error(err))
	}
}
