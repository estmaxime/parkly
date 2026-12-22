package httpserver

import "time"

//nolint:lll // struct tags
type Config struct {
	Host        string        `yaml:"host"         validate:"required,hostname_rfc1123|ip" env:"HTTP_HOST"         env-default:"0.0.0.0"`
	Port        string        `yaml:"port"         validate:"required"                     env:"HTTP_PORT"         env-default:"8080"`
	RWTimeout   time.Duration `yaml:"rw_timeout"   validate:"required,min=0"               env:"HTTP_RW_TIMEOUT"   env-default:"15s"`
	IdleTimeout time.Duration `yaml:"idle_timeout" validate:"required,min=0"               env:"HTTP_IDLE_TIMEOUT" env-default:"60s"`
	BodyLimit   string        `yaml:"body_limit" validate:"required" env:"HTTP_BODY_LIMIT" env-default:"2M"`
	CORS        CORSConfig    `yaml:"cors"       validate:"required"`
}

//nolint:lll // struct tags
type CORSConfig struct {
	AllowedOrigins   []string `yaml:"allowed_origins"   validate:"required,min=1,dive,required" env:"HTTP_CORS_ALLOWED_ORIGINS" env-default:"http://localhost:3000,http://localhost:8081" env-separator:","`
	AllowedMethods   []string `yaml:"allowed_methods"   validate:"required,min=1,dive,required" env:"HTTP_CORS_ALLOWED_METHODS" env-default:"GET,POST,PUT,PATCH,DELETE,OPTIONS"           env-separator:","`
	AllowedHeaders   []string `yaml:"allowed_headers"   validate:"required,min=1,dive,required" env:"HTTP_CORS_ALLOWED_HEADERS" env-default:"Authorization,Content-Type,X-Request-ID"     env-separator:","`
	ExposedHeaders   []string `yaml:"exposed_headers"   validate:"required,min=1,dive,required" env:"HTTP_CORS_EXPOSED_HEADERS" env-default:"X-Request-ID"                                env-separator:","`
	AllowCredentials bool     `yaml:"allow_credentials" env:"HTTP_CORS_ALLOW_CREDENTIALS"       env-default:"true"`
	MaxAgeSeconds    int      `yaml:"max_age_seconds"   validate:"gte=0"                        env:"HTTP_CORS_MAX_AGE_SECONDS" env-default:"300"`
}
