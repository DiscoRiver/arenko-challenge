package utiltest

import (
	"github.com/discoriver/arenko-challenge/util/appvalidator"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
	"testing"
)

// RequireValidate is a test helper for creating *validator.Validate.
func RequireValidate(tb testing.TB) *validator.Validate {
	tb.Helper()

	v, err := appvalidator.New()
	require.NoError(tb, err)

	return v
}

// Require the given value not to be nil. It returns this value.
//
// nolint: ireturn // Generics.
func Require[T any](tb testing.TB, val T) T {
	tb.Helper()

	require.NotNil(tb, val)

	return val
}
