package config

import (
	"fmt"
	"github.com/PureTeamLead/parkly/internal/infrastructure/cache/redis"
	httpserver "github.com/PureTeamLead/parkly/internal/transport/http-server"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/PureTeamLead/parkly/pkg/validation"
	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
	"log"
)

type Config struct {
	StorageDriver      string                  `yaml:"storage_driver" env:"STORAGE_DRIVER" env-default:"firestore" validate:"required,oneof=firestore postgres"`
	FirestoreProjectID string                  `yaml:"firestore_project_id" env:"FIREBASE_PROJECT_ID" validate:"required_if=StorageDriver firestore"`
	DB                 postgres.Config         `yaml:"db" validate:"required"`
	RedisConfig        redis.Config            `yaml:"redis" validate:"required"`
	SigningKey         string                  `yaml:"signing_key" env:"SIGNING_KEY" validate:"required"`
	HTTP               httpserver.ServerConfig `yaml:"http_server" validate:"required"`
}

func Load(path string, v validation.Validator) (*Config, error) {
	const op = "config.Load"
	var cfg Config

	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return nil, fmt.Errorf("%s: error reading config file: %w", op, err)
	}

	if err := loadEnvs(); err != nil {
		log.Println("WARN: error on loading envs: ", err.Error())
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("%s: error parsing environment variables: %w", op, err)
	}

	if err := cfg.validate(v); err != nil {
		return nil, fmt.Errorf("%s: config validation failed: %w", op, err)
	}

	return &cfg, nil
}

func loadEnvs() error {
	if err := godotenv.Overload(); err != nil {
		return fmt.Errorf("error loading environment variables from .env file: %w", err)
	}

	return nil
}

func (cfg *Config) validate(v validation.Validator) error {
	return v.Validate(cfg)
}
