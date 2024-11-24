// Copyright © 2024-present DiscoRiver. All Rights Reserved.

package core

import (
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog"

	"github.com/discoriver/arenko-challenge/internal/util/config"
)

type Essentials struct {
	Logger    zerolog.Logger
	Validator *validator.Validate
	Config    *config.Config
}
