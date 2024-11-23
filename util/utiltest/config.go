package utiltest

import (
	"github.com/caarlos0/env/v6"
	"github.com/discoriver/arenko-challenge/util/config"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"testing"
)

// GetTestConfig returns default and valid config.
func GetTestConfig(tb testing.TB) *config.Config {
	tb.Helper()

	var cfg config.Config

	err := env.Parse(&cfg, env.Options{
		Prefix: uuid.NewString(),
	})
	require.NoError(tb, err)

	err = RequireValidate(tb).Struct(&cfg)
	require.NoError(tb, err)

	return &cfg
}
