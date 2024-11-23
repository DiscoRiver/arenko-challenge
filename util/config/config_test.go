package config_test

import (
	"github.com/discoriver/arenko-challenge/util/config"
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

// nolint: paralleltest // Cannot be run in parallel, because of environment variables.
func TestReadConfig(t *testing.T) {
	t.Setenv("CARBON_INTENSITY_INTERVAL", "20m")

	cfg, err := config.Read()
	if assert.NoError(t, err) && assert.NotNil(t, cfg) {
		assert.Equal(t, 20*time.Minute, cfg.CarbonIntensityInterval)
	}
}
