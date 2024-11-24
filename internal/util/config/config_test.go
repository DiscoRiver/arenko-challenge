// Copyright © 2024-present DiscoRiver. All Rights Reserved.

package config_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/discoriver/arenko-challenge/internal/util/config"
)

// nolint: paralleltest // Cannot be run in parallel, because of environment variables.
func TestReadConfig(t *testing.T) {
	t.Setenv("CARBON_INTENSITY_INTERVAL", "20m")

	cfg, err := config.Read()
	if assert.NoError(t, err) && assert.NotNil(t, cfg) {
		assert.Equal(t, 20*time.Minute, cfg.CarbonIntensityInterval)
	}
}
