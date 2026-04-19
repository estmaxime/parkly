package http_server

import (
	"context"
	systemtls "crypto/tls"
	"errors"
	"fmt"
	"github.com/PureTeamLead/parkly/pkg/tls"
	"net/http"
	"time"

	"go.uber.org/zap"
)

type CORSConfig struct {
	AllowedOrigins   []string `yaml:"allowed_origins"   env:"HTTP_CORS_ALLOWED_ORIGINS"   env-separator:"," env-default:"http://localhost:3000,http://localhost:8081" validate:"required,min=1,dive,required"`
	AllowedMethods   []string `yaml:"allowed_methods"   env:"HTTP_CORS_ALLOWED_METHODS"   env-separator:"," env-default:"GET,POST,PUT,PATCH,DELETE,OPTIONS" validate:"required,min=1,dive,required"`
	AllowedHeaders   []string `yaml:"allowed_headers"   env:"HTTP_CORS_ALLOWED_HEADERS"   env-separator:"," env-default:"Authorization,Content-Type,X-Request-ID" validate:"required,min=1,dive,required"`
	ExposedHeaders   []string `yaml:"exposed_headers"   env:"HTTP_CORS_EXPOSED_HEADERS"   env-separator:"," env-default:"X-Request-ID" validate:"required,min=1,dive,required"`
	AllowCredentials bool     `yaml:"allow_credentials" env:"HTTP_CORS_ALLOW_CREDENTIALS" env-default:"true"`
	MaxAgeSeconds    int      `yaml:"max_age_seconds"   env:"HTTP_CORS_MAX_AGE_SECONDS"   env-default:"300" validate:"gte=0"`
}

type ServerConfig struct {
	Host        string        `yaml:"host"         env:"HTTP_HOST"         env-default:"0.0.0.0" validate:"required,hostname_rfc1123|ip"`
	Port        string        `yaml:"port"         env:"HTTP_PORT"         env-default:"8080"    validate:"required"`
	RWTimeout   time.Duration `yaml:"rw_timeout"   env:"HTTP_RW_TIMEOUT"   env-default:"15s"     validate:"required,min=0"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env:"HTTP_IDLE_TIMEOUT" env-default:"60s"     validate:"required,min=0"`
	CORS        CORSConfig    `yaml:"cors"         validate:"required"`
}

type SwaggerConfig struct {
	Enabled bool `yaml:"enabled" env:"SWAGGER_ENABLED" env-default:"false"`
}

type Server struct {
	srv    *http.Server
	logger *zap.Logger
	certs  *tls.ManagerConfig
}

func NewServer(cfg *ServerConfig, handler http.Handler, logger *zap.Logger, certs *tls.ManagerConfig) *Server {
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
		certs:  certs,
	}
}

func (s *Server) Run() error {
	if !s.certs.EnableTLS {
		return s.runHTTP()
	}
	return s.runHTTPS()
}

func (s *Server) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.srv.Shutdown(ctx); err != nil {
		s.logger.Error("server shutdown failed", zap.Error(err))
	}
}

func (s *Server) runHTTP() error {
	err := s.srv.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("failed server serving: %w", err)
	}
	return nil
}

func (s *Server) runHTTPS() error {
	m, err := tls.GetCertManager(s.certs)
	if err != nil {
		return fmt.Errorf("failed to get TLS config: %w", err)
	}

	go func() {
		certSrvErr := http.ListenAndServe(":80", m.HTTPHandler(s.srv.Handler))
		if certSrvErr != nil {
			s.logger.Error("failed to serving HTTP server for TLS challenge", zap.Error(certSrvErr))
		}
	}()

	tlsConfig := m.TLSConfig()
	tlsConfig.MinVersion = systemtls.VersionTLS12
	s.srv.TLSConfig = tlsConfig

	err = s.srv.ListenAndServeTLS("", "")
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		//s.logger.Error("Failed server serving with TLS", zap.Error(err))
		return fmt.Errorf("failed server serving with TLS: %w", err)
	}
	return nil
}
