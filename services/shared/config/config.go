// Package config loads a service's configuration: the YAML file, then .env,
// then environment variables (which override both), then validation.
package config

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"

	"github.com/estmaxime/parkly/services/shared/validation"
)

// Load returns a service's configuration as a T, a struct with yaml, env,
// env-default and validate tags: config.Load[Config](path). It reads the YAML
// file at path, a .env file in the working directory if there is one, and the
// environment, then validates the result.
func Load[T any](path string) (*T, error) {
	var cfg T
	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return nil, fmt.Errorf("read config file %s: %w", path, err)
	}

	if err := godotenv.Overload(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("read environment: %w", err)
	}

	v, err := validation.NewValidator()
	if err != nil {
		return nil, fmt.Errorf("create validator: %w", err)
	}

	if err := v.Validate(&cfg); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}
