// Copyright © 2024-present DiscoRiver. All Rights Reserved.

package utiltest

import (
	"testing"

	"github.com/caarlos0/env/v6"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/discoriver/arenko-challenge/internal/util/config"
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
