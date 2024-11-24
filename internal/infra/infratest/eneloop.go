// Copyright © 2024-present DiscoRiver. All Rights Reserved.

package infratest

import (
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/discoriver/arenko-challenge/internal/infra/battery/eneloop"
	"github.com/discoriver/arenko-challenge/internal/util/appvalidator"
)

func GetTestEneloopBattery() *eneloop.Eneloop {
	validator, err := appvalidator.New()
	if err != nil {
		return nil
	}

	return eneloop.NewBattery(eneloop.Essentials{
		Name:        uuid.NewString(),
		SoC:         50,
		MaxCapacity: 100,
		MinCapacity: 0,
		ChargeRate:  50,
		Logger:      zerolog.Logger{},
		Validator:   validator,
	})
}
