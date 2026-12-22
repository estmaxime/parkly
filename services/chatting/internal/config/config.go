// Package config is the chatting service's configuration.
package config

import (
	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"
	"github.com/estmaxime/parkly/services/shared/kafka"
	"github.com/estmaxime/parkly/services/shared/observability"
	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"

	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/handler"
)

// Config is configs/config.yaml, overridden by .env and the environment.
type Config struct {
	HTTP  httpserver.Config   `yaml:"http_server" validate:"required"`
	DB    postgres.Config     `yaml:"db"          validate:"required"`
	Kafka kafka.Config        `yaml:"kafka"       validate:"required"`
	Auth  auth.VerifierConfig `yaml:"auth"        validate:"required"`
	TURN  handler.TURNConfig  `yaml:"turn"`

	// ServiceKey is how this service proves who it is to the ones it calls.
	ServiceKey  auth.ServiceKeyConfig   `yaml:"service_key"  validate:"required"`
	UserService sharedgrpc.ClientConfig `yaml:"user_service" validate:"required" env-prefix:"USER_SERVICE_"`

	// Observability is the logs, traces and metrics of this service. Every value has a default.
	Observability observability.Config `yaml:"observability"`
}
