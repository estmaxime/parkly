package redis

import (
	"time"
)

type Config struct {
	// Connection
	Host     string `yaml:"host"     validate:"required,hostname|ip"     env:"REDIS_HOST"     env-default:"127.0.0.1"`
	Port     int    `yaml:"port"     validate:"required,min=1,max=65535" env:"REDIS_PORT"     env-default:"6379"`
	Username string `yaml:"username" validate:"omitempty"                env:"REDIS_USERNAME"`
	Password string `yaml:"password" validate:"required"                 env:"REDIS_PASSWORD"`
	Database int    `yaml:"database" validate:"min=0,max=15"             env:"REDIS_DATABASE" env-default:"0"` // Redis supports DB 0-15
	Protocol int    `yaml:"protocol" validate:"required,oneof=2 3"       env:"REDIS_PROTOCOL" env-default:"3"`

	// Timeouts — sensible production bounds (1s–30s)
	DialTimeout  time.Duration `yaml:"dial_timeout"  validate:"required,min=1000000000,max=30000000000" env:"REDIS_DIAL_TIMEOUT"  env-default:"5s"`
	ReadTimeout  time.Duration `yaml:"read_timeout"  validate:"required,min=1000000000,max=30000000000" env:"REDIS_READ_TIMEOUT"  env-default:"3s"`
	WriteTimeout time.Duration `yaml:"write_timeout" validate:"required,min=1000000000,max=30000000000" env:"REDIS_WRITE_TIMEOUT" env-default:"3s"`

	// Retries
	Retries         int           `yaml:"retries"           validate:"min=1,max=10"                                  env:"REDIS_RETRIES"           env-default:"3"`
	MinRetryBackoff time.Duration `yaml:"min_retry_backoff" validate:"required,min=1000000,ltefield=MaxRetryBackoff" env:"REDIS_MIN_RETRY_BACKOFF" env-default:"8ms"`
	MaxRetryBackoff time.Duration `yaml:"max_retry_backoff" validate:"required,min=1000000,max=30000000000"          env:"REDIS_MAX_RETRY_BACKOFF" env-default:"512ms"`

	// Connection pool
	PoolSize     int `yaml:"pool_size"      validate:"required,min=1,max=1000" env:"REDIS_POOL_SIZE"      env-default:"10"`
	MinIdleConns int `yaml:"min_idle_conns" validate:"min=0,ltefield=PoolSize" env:"REDIS_MIN_IDLE_CONNS" env-default:"2"`
}
