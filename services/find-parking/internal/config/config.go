// Package config is the find-parking service's configuration.
package config

import (
	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"
	"github.com/estmaxime/parkly/services/shared/kafka"
	"github.com/estmaxime/parkly/services/shared/observability"
	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"
)

// Config is configs/config.yaml, overridden by .env and the environment.
type Config struct {
	HTTP  httpserver.Config `yaml:"http_server" validate:"required"`
	DB    postgres.Config   `yaml:"db"          validate:"required"`
	Kafka kafka.Config      `yaml:"kafka"       validate:"required"`

	// ServiceKey is how this service proves who it is to the ones it calls.
	ServiceKey     auth.ServiceKeyConfig   `yaml:"service_key"     validate:"required"`
	BookingPayment sharedgrpc.ClientConfig `yaml:"booking_payment" validate:"required" env-prefix:"BOOKING_PAYMENT_"`

	// Observability is the logs, traces and metrics of this service. Every value has a default.
	Observability observability.Config `yaml:"observability"`
}
