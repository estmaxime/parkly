package expo

import "time"

// Config is the expo block of the service config.
//
//nolint:lll // struct tags
type Config struct {
	Endpoint    string        `yaml:"expo_endpoint"     env:"EXPO_PUSH_ENDPOINT"     env-default:"https://exp.host/--/api/v2/push/send"`
	AccessToken string        `yaml:"expo_access_token" env:"EXPO_PUSH_ACCESS_TOKEN"`
	Timeout     time.Duration `yaml:"expo_timeout"      validate:"omitempty,gt=0"    env:"EXPO_PUSH_TIMEOUT"                            env-default:"10s"`
	MaxRetries  int           `yaml:"expo_max_retries"  validate:"omitempty,gte=0"   env:"EXPO_PUSH_MAX_RETRIES"                        env-default:"3"`
}
