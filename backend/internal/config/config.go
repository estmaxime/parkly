package config

import (
	"errors"
	"fmt"
	"time"

	redisRepo "github.com/PureTeamLead/parkly/internal/infrastructure/repository/redis"
	httpserver "github.com/PureTeamLead/parkly/internal/transport/http-server"
	"github.com/PureTeamLead/parkly/pkg/cache/redis"
	"github.com/PureTeamLead/parkly/pkg/payment/stripe"
	"github.com/PureTeamLead/parkly/pkg/storage/object/s3"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/PureTeamLead/parkly/pkg/validation"
	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
	"log"
	"os"
)

type Config struct {
	DB                   postgres.Config            `yaml:"db"                    validate:"required"`
	RedisConfig          redis.Config               `yaml:"redis"                 validate:"required"`
	S3                   s3.Config                  `yaml:"s3"                    validate:"required"`
	SigningKey           string                     `yaml:"signing_key"           env:"SIGNING_KEY"          validate:"required,min=32"`
	AccessTokenDuration  time.Duration              `yaml:"access_token_duration" env:"JWT_ACCESS_DURATION"  env-default:"15m"  validate:"required,gt=0"`
	RefreshTokenDuration time.Duration              `yaml:"refresh_token_duration" env:"JWT_REFRESH_DURATION" env-default:"168h" validate:"required,gt=0"`
	GoogleOAuth          GoogleOAuthConfig          `yaml:"google_oauth"          validate:"required"`
	HTTP                 httpserver.ServerConfig    `yaml:"http_server"           validate:"required"`
	CacheTTL             redisRepo.TTL              `yaml:"cache_ttl"             validate:"required"`
	Swagger              httpserver.SwaggerConfig   `yaml:"swagger"`
	Admin                AdminCreds                 `yaml:"admin"                 validate:"required"`
	Stripe               stripe.Config              `yaml:"stripe"`
	LocalStorage         LocalStorageConfig         `yaml:"local_storage"`
}

type LocalStorageConfig struct {
	Dir           string `yaml:"dir"              env:"LOCAL_STORAGE_DIR"              env-default:"./uploads"`
	MaxFileSizeMB int64  `yaml:"max_file_size_mb" env:"LOCAL_STORAGE_MAX_FILE_SIZE_MB" env-default:"10"`
}

type GoogleOAuthConfig struct {
	ClientID string `yaml:"client_id" env:"GOOGLE_CLIENT_ID" validate:"required"`
}

type AdminCreds struct {
	Email    string `yaml:"email" env:"ADMIN_EMAIL" validate:"required,email"`
	Password string `yaml:"password" env:"ADMIN_PASSWORD" validate:"required,min=8"`
	DeviceID string `yaml:"device_id" env:"ADMIN_DEVICE_ID" validate:"required"`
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
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("error loading environment variables from .env file: %w", err)
	}
	return nil
}

func (cfg *Config) validate(v validation.Validator) error {
	return v.Validate(cfg)
}
