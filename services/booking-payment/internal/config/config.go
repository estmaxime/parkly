// Package config is the booking-payment service's configuration.
package config

import (
	"time"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/cache/redis"
	"github.com/estmaxime/parkly/services/shared/httpserver"
	"github.com/estmaxime/parkly/services/shared/kafka"
	"github.com/estmaxime/parkly/services/shared/observability"
	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"

	"github.com/estmaxime/parkly/services/booking-payment/internal/payment/stripe"
)

// Config is configs/config.yaml, overridden by .env and the environment.
type Config struct {
	HTTP            httpserver.Config     `yaml:"http_server"      validate:"required"`
	DB              postgres.Config       `yaml:"db"               validate:"required"`
	Redis           redis.Config          `yaml:"redis"            validate:"required"`
	Kafka           kafka.Config          `yaml:"kafka"            validate:"required"`
	Auth            auth.VerifierConfig   `yaml:"auth"             validate:"required"`
	Stripe          stripe.Config         `yaml:"stripe"           validate:"required"`
	BookingReminder BookingReminderConfig `yaml:"booking_reminder"`

	// GRPC is where other services call this one; the gateway never routes to it.
	GRPC sharedgrpc.ServerConfig `yaml:"grpc_server" validate:"required"`
	// ServiceCallers are the services that may call this one over gRPC.
	ServiceCallers auth.ServiceCallersConfig `yaml:"service_callers" validate:"required"`
	// ServiceKey is how this service proves who it is to the ones it calls.
	ServiceKey       auth.ServiceKeyConfig   `yaml:"service_key"       validate:"required"`
	UserService      sharedgrpc.ClientConfig `yaml:"user_service"      validate:"required" env-prefix:"USER_SERVICE_"`
	ParkingOperation sharedgrpc.ClientConfig `yaml:"parking_operation" validate:"required" env-prefix:"PARKING_OPERATION_"`

	// Observability is the logs, traces and metrics of this service. Every value has a default.
	Observability observability.Config `yaml:"observability"`
}

// BookingReminderConfig sets up the job that publishes the bookings that have
// ended, which the notification service answers with a "leave a review" push.
type BookingReminderConfig struct {
	Enabled bool `yaml:"enabled" env:"BOOKING_REMINDER_ENABLED" env-default:"true"`
	// CheckInterval is how often the job looks for bookings that have ended.
	CheckInterval time.Duration `yaml:"check_interval" validate:"gt=0" env:"BOOKING_REMINDER_CHECK_INTERVAL" env-default:"1m"`
}
