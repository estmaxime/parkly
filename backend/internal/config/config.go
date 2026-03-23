package config

import (
	"fmt"
	"log"
	"time"

	httpserver "github.com/PureTeamLead/parkly/internal/transport/http-server"
	"github.com/PureTeamLead/parkly/pkg/cache/redis"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/PureTeamLead/parkly/pkg/validation"
	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type JWTConfig struct {
	SigningKey           string        `yaml:"signing_key"            env:"SIGNING_KEY"          validate:"required"`
	AccessTokenDuration  time.Duration `yaml:"access_token_duration"  env:"JWT_ACCESS_DURATION"  env-default:"15m"  validate:"required,min=0"`
	RefreshTokenDuration time.Duration `yaml:"refresh_token_duration" env:"JWT_REFRESH_DURATION" env-default:"168h" validate:"required,min=0"`
}

type CookieConfig struct {
	Secure bool   `yaml:"secure" env:"COOKIE_SECURE" env-default:"false"`
	Domain string `yaml:"domain" env:"COOKIE_DOMAIN" env-default:""`
	Path   string `yaml:"path"   env:"COOKIE_PATH"   env-default:"/api"`
}

type GoogleOAuthConfig struct {
	ClientID     string `yaml:"client_id"     env:"GOOGLE_CLIENT_ID"`
	ClientSecret string `yaml:"client_secret" env:"GOOGLE_CLIENT_SECRET"`
	RedirectURL  string `yaml:"redirect_url"  env:"GOOGLE_REDIRECT_URL" env-default:"http://localhost:8080/api/auth/google/callback"`
}

type Config struct {
	DB          postgres.Config         `yaml:"db" validate:"required"`
	RedisConfig redis.Config            `yaml:"redis"                validate:"required"`
	JWT         JWTConfig               `yaml:"jwt"                  validate:"required"`
	Cookie      CookieConfig            `yaml:"cookie"`
	GoogleOAuth GoogleOAuthConfig       `yaml:"google_oauth"`
	HTTP        httpserver.ServerConfig `yaml:"http_server"          validate:"required"`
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
