package config

import (
	"fmt"
	redisRepo "github.com/PureTeamLead/parkly/internal/infrastructure/repository/redis"
	httpserver "github.com/PureTeamLead/parkly/internal/transport/http-server"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handlers"
	"github.com/PureTeamLead/parkly/pkg/cache/redis"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/PureTeamLead/parkly/pkg/validation"
	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
	"log"
)

type Config struct {
	DB          postgres.Config             `yaml:"db" validate:"required"`
	RedisConfig redis.Config                `yaml:"redis" validate:"required"`
	JWT         handlers.JWTConfig          `yaml:"jwt" validate:"required"`
	Cookie      handlers.CookieConfig       `yaml:"cookie"`
	GoogleOAuth handlers.OAuthHandlerConfig `yaml:"google_oauth" validate:"required"`
	HTTP        httpserver.ServerConfig     `yaml:"http_server" validate:"required"`
	CacheTTL    redisRepo.TTL               `yaml:"cache_ttl" validate:"required"`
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
