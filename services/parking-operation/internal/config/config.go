// Package config is the parking-operation service's configuration.
package config

import (
	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/cache/redis"
	"github.com/estmaxime/parkly/services/shared/httpserver"
	"github.com/estmaxime/parkly/services/shared/kafka"
	"github.com/estmaxime/parkly/services/shared/observability"
	"github.com/estmaxime/parkly/services/shared/storage/postgres"
	"github.com/estmaxime/parkly/services/shared/storage/s3"

	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"
)

// Config is configs/config.yaml, overridden by .env and the environment.
type Config struct {
	HTTP  httpserver.Config   `yaml:"http_server" validate:"required"`
	DB    postgres.Config     `yaml:"db"          validate:"required"`
	Redis redis.Config        `yaml:"redis"       validate:"required"`
	Kafka kafka.Config        `yaml:"kafka"       validate:"required"`
	Auth  auth.VerifierConfig `yaml:"auth"        validate:"required"`
	S3    s3.Config           `yaml:"s3"          validate:"required"`

	// GRPC is where other services call this one; the gateway never routes to it.
	GRPC sharedgrpc.ServerConfig `yaml:"grpc_server" validate:"required"`
	// ServiceCallers are the services that may call this one over gRPC.
	ServiceCallers auth.ServiceCallersConfig `yaml:"service_callers" validate:"required"`
	// ServiceKey is how this service proves who it is to the ones it calls.
	ServiceKey     auth.ServiceKeyConfig   `yaml:"service_key"     validate:"required"`
	UserService    sharedgrpc.ClientConfig `yaml:"user_service"    validate:"required" env-prefix:"USER_SERVICE_"`
	BookingPayment sharedgrpc.ClientConfig `yaml:"booking_payment" validate:"required" env-prefix:"BOOKING_PAYMENT_"`

	// Observability is the logs, traces and metrics of this service. Every value has a default.
	Observability observability.Config `yaml:"observability"`
}
