package redis

import (
	"time"
)

type Config struct {
	// Connection
	Host     string `yaml:"host" json:"host" env:"REDIS_HOST" env-default:"127.0.0.1" validate:"required,hostname|ip"`
	Port     int    `yaml:"port" json:"port" env:"REDIS_PORT" env-default:"6379" validate:"required,min=1,max=65535"`
	Username string `yaml:"username" json:"username" env:"REDIS_USERNAME" validate:"omitempty"`
	Password string `yaml:"password" json:"password" env:"REDIS_PASSWORD" validate:"required"`
	Database int    `yaml:"database" json:"database" env:"REDIS_DATABASE" env-default:"0" validate:"min=0,max=15"` // Redis supports DB 0-15
	Protocol int    `yaml:"protocol" json:"protocol" env:"REDIS_PROTOCOL" env-default:"3" validate:"required,oneof=2 3"`

	// Timeouts — sensible production bounds (1s–30s)
	DialTimeout  time.Duration `yaml:"dial_timeout" json:"dial_timeout" env:"REDIS_DIAL_TIMEOUT" env-default:"5s" validate:"required,min=1000000000,max=30000000000"`
	ReadTimeout  time.Duration `yaml:"read_timeout" json:"read_timeout" env:"REDIS_READ_TIMEOUT" env-default:"3s" validate:"required,min=1000000000,max=30000000000"`
	WriteTimeout time.Duration `yaml:"write_timeout" json:"write_timeout" env:"REDIS_WRITE_TIMEOUT" env-default:"3s" validate:"required,min=1000000000,max=30000000000"`

	// Retries
	Retries         int           `yaml:"retries" json:"retries" env:"REDIS_RETRIES" env-default:"3" validate:"min=1,max=10"`
	MinRetryBackoff time.Duration `yaml:"min_retry_backoff" json:"min_retry_backoff" env:"REDIS_MIN_RETRY_BACKOFF" env-default:"8ms" validate:"required,min=1000000,ltefield=MaxRetryBackoff"`
	MaxRetryBackoff time.Duration `yaml:"max_retry_backoff" json:"max_retry_backoff" env:"REDIS_MAX_RETRY_BACKOFF" env-default:"512ms" validate:"required,min=1000000,max=30000000000"`

	// Connection pool
	PoolSize     int `yaml:"pool_size" json:"pool_size" env:"REDIS_POOL_SIZE" env-default:"10" validate:"required,min=1,max=1000"`
	MinIdleConns int `yaml:"min_idle_conns" json:"min_idle_conns" env:"REDIS_MIN_IDLE_CONNS" env-default:"2" validate:"min=0,ltefield=PoolSize"`
}
