package appvalidator_test

import (
	"github.com/discoriver/arenko-challenge/util/appvalidator"
	"github.com/discoriver/arenko-challenge/util/utiltest"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestNewValidate(t *testing.T) {
	t.Parallel()

	v, err := appvalidator.New()
	if assert.NoError(t, err) {
		assert.NotNil(t, v)
	}
}

func TestLogLevel(t *testing.T) {
	t.Parallel()

	validLevels := [...]zerolog.Level{
		zerolog.TraceLevel,
		zerolog.DebugLevel,
		zerolog.InfoLevel,
		zerolog.WarnLevel,
		zerolog.ErrorLevel,
		zerolog.FatalLevel,
		zerolog.PanicLevel,
	}

	invalidLevels := [...]string{
		"invalid",
		"",
		"Trac",
		"debugg",
	}

	v := utiltest.RequireValidate(t)

	for _, lvl := range validLevels {
		err := v.Var(lvl.String(), "loglevel")
		assert.NoError(t, err)
	}

	for _, lvl := range invalidLevels {
		err := v.Var(lvl, "loglevel")
		assert.Error(t, err)
	}
}
