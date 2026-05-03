package config

import (
	"errors"
	"fmt"
	"github.com/PureTeamLead/parkly/pkg/oauth"
	"github.com/PureTeamLead/parkly/pkg/storage/object/local"
	"github.com/PureTeamLead/parkly/pkg/tls"
	"time"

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
	DB                   postgres.Config          `yaml:"db"                    validate:"required"`
	RedisConfig          redis.Config             `yaml:"redis"                 validate:"required"`
	S3                   s3.Config                `yaml:"s3"                    validate:"required"`
	SigningKey           string                   `yaml:"signing_key"           env:"SIGNING_KEY"          validate:"required,min=32"`
	AccessTokenDuration  time.Duration            `yaml:"access_token_duration" env:"JWT_ACCESS_DURATION"  env-default:"15m"  validate:"required,gt=0"`
	RefreshTokenDuration time.Duration            `yaml:"refresh_token_duration" env:"JWT_REFRESH_DURATION" env-default:"168h" validate:"required,gt=0"`
	GoogleOAuth          oauth.GoogleOAuthConfig  `yaml:"google_oauth"          validate:"required"`
	HTTP                 httpserver.ServerConfig  `yaml:"http_server"           validate:"required"`
	Swagger              httpserver.SwaggerConfig `yaml:"swagger" validate:"required"`
	Admin                AdminCreds               `yaml:"admin"                 validate:"required"`
	Stripe               stripe.Config            `yaml:"stripe" validate:"required"`
	LocalStorage         local.StorageConfig      `yaml:"local_storage" validate:"required"`
	TLSManager           tls.ManagerConfig        `yaml:"tls_manager"           validate:"required"`
	TURN                 TURNConfig               `yaml:"turn"`
	Notifications        NotificationsConfig      `yaml:"notifications"`
}

type AdminCreds struct {
	Email    string `yaml:"email" env:"ADMIN_EMAIL" validate:"required,email"`
	Password string `yaml:"password" env:"ADMIN_PASSWORD" validate:"required,min=8"`
	DeviceID string `yaml:"device_id" env:"ADMIN_DEVICE_ID" validate:"required"`
}

type TURNConfig struct {
	Enabled    bool   `yaml:"enabled"    env:"TURN_ENABLED"    env-default:"false"`
	URL        string `yaml:"url"        env:"TURN_URL"`
	Username   string `yaml:"username"   env:"TURN_USERNAME"`
	Credential string `yaml:"credential" env:"TURN_CREDENTIAL"`
}

type NotificationsConfig struct {
	ExpoEndpoint    string        `yaml:"expo_endpoint"     env:"EXPO_PUSH_ENDPOINT"     env-default:"https://exp.host/--/api/v2/push/send"`
	ExpoAccessToken string        `yaml:"expo_access_token" env:"EXPO_PUSH_ACCESS_TOKEN"`
	ExpoTimeout     time.Duration `yaml:"expo_timeout"      env:"EXPO_PUSH_TIMEOUT"      env-default:"10s" validate:"omitempty,gt=0"`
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
