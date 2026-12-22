// Package config is the user service's configuration.
package config

import (
	"time"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/cache/redis"
	"github.com/estmaxime/parkly/services/shared/httpserver"
	"github.com/estmaxime/parkly/services/shared/kafka"
	"github.com/estmaxime/parkly/services/shared/observability"
	"github.com/estmaxime/parkly/services/shared/storage/postgres"
	"github.com/estmaxime/parkly/services/shared/storage/s3"

	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"

	"github.com/estmaxime/parkly/services/user/internal/oauth"
)

// Config is configs/config.yaml, overridden by .env and the environment.
type Config struct {
	HTTP  httpserver.Config `yaml:"http_server" validate:"required"`
	DB    postgres.Config   `yaml:"db"          validate:"required"`
	Redis redis.Config      `yaml:"redis"       validate:"required"`
	Kafka kafka.Config      `yaml:"kafka"       validate:"required"`
	// Auth is how this service checks access tokens, its own included. Its
	// issuer is also the one Tokens signs with.
	Auth   auth.VerifierConfig     `yaml:"auth"   validate:"required"`
	Tokens TokensConfig            `yaml:"tokens" validate:"required"`
	Google oauth.GoogleOAuthConfig `yaml:"google" validate:"required"`
	S3     s3.Config               `yaml:"s3"     validate:"required"`
	Admin  AdminConfig             `yaml:"admin"  validate:"required"`

	// GRPC is where other services call this one; the gateway never routes to it.
	GRPC sharedgrpc.ServerConfig `yaml:"grpc_server" validate:"required"`
	// ServiceCallers are the services that may call this one over gRPC.
	ServiceCallers auth.ServiceCallersConfig `yaml:"service_callers" validate:"required"`

	// Observability is the logs, traces and metrics of this service. Every value has a default.
	Observability observability.Config `yaml:"observability"`
}

// TokensConfig is how this service issues access and refresh tokens.
type TokensConfig struct {
	// PrivateKeyFile is the Ed25519 private key (PEM) access tokens are signed
	// with. Only this service holds it.
	PrivateKeyFile string `yaml:"private_key_file" validate:"required" env:"AUTH_PRIVATE_KEY_FILE"`
	// KeyID is the "kid" tokens are signed under. auth.public_key_files must map
	// it to the private key's public half, here and in every other service.
	KeyID      string        `yaml:"key_id"      validate:"required" env:"AUTH_KEY_ID"`
	AccessTTL  time.Duration `yaml:"access_ttl"  validate:"required" env:"AUTH_ACCESS_TOKEN_TTL"  env-default:"15m"`
	RefreshTTL time.Duration `yaml:"refresh_ttl" validate:"required" env:"AUTH_REFRESH_TOKEN_TTL" env-default:"168h"`
}

// AdminConfig is the admin account created at startup when its email is free.
type AdminConfig struct {
	Email    string `yaml:"email"    validate:"required,email"        env:"ADMIN_EMAIL"`
	Password string `yaml:"password" validate:"required,min=8,max=72" env:"ADMIN_PASSWORD"`
}
