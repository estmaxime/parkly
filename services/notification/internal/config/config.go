// Package config is the notification service's configuration.
package config

import (
	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"
	"github.com/estmaxime/parkly/services/shared/kafka"
	"github.com/estmaxime/parkly/services/shared/observability"
	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	"github.com/estmaxime/parkly/services/notification/internal/push/expo"
)

// Config is configs/config.yaml, overridden by .env and the environment.
type Config struct {
	HTTP  httpserver.Config   `yaml:"http_server" validate:"required"`
	DB    postgres.Config     `yaml:"db"          validate:"required"`
	Kafka kafka.Config        `yaml:"kafka"       validate:"required"`
	Auth  auth.VerifierConfig `yaml:"auth"        validate:"required"`
	Expo  expo.Config         `yaml:"expo"`
	Email EmailConfig         `yaml:"email"       validate:"required"`

	// Observability is the logs, traces and metrics of this service. Every value has a default.
	Observability observability.Config `yaml:"observability"`
}
