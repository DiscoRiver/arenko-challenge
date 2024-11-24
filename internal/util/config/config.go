// Copyright © 2024-present DiscoRiver. All Rights Reserved.

package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v6"
)

type Config struct {
	// nolint: lll
	CarbonIntensityInterval time.Duration `env:"CARBON_INTENSITY_INTERVAL" envDefault:"30m" description:"Interval between carbon intensity polling"`
}

// Read reads config from environment variables.
func Read() (cfg *Config, err error) {
	cfg = new(Config)

	// Use only `env` and `envDefault` tags, due to simplicity
	// and config generation.
	if err = env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("parsing: %w", err)
	}

	return cfg, nil
}
