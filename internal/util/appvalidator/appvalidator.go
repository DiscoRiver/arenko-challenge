// Copyright © 2024-present DiscoRiver. All Rights Reserved.

package appvalidator

import (
	"github.com/go-playground/validator/v10"
)

// New creates *validator.Validate. It defines custom aliases.
func New() (*validator.Validate, error) {
	v := validator.New()

	v.RegisterAlias("loglevel", "oneof=trace debug info warn error fatal panic")

	return v, nil
}
