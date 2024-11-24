// Copyright © 2024-present DiscoRiver. All Rights Reserved.

package eneloop_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/discoriver/arenko-challenge/internal/infra/infratest"
)

func TestCharge(t *testing.T) {
	t.Parallel()

	battery := infratest.GetTestEneloopBattery()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		battery.Charge(20 * time.Minute)

		assert.Equal(t, 66, battery.GetSoC())
	})

	t.Run("charge bound not exceeded", func(t *testing.T) {
		t.Parallel()

		battery.Charge(200 * time.Hour)

		assert.Equal(t, 100, battery.GetSoC())
	})
}

func TestDischarge(t *testing.T) {
	t.Parallel()

	battery := infratest.GetTestEneloopBattery()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		battery.Discharge(20 * time.Minute)

		assert.Equal(t, 34, battery.GetSoC())
	})

	t.Run("discharge bound not exceeded", func(t *testing.T) {
		t.Parallel()

		battery.Discharge(200 * time.Hour)

		assert.Equal(t, 0, battery.GetSoC())
	})
}

func TestSetCharging(t *testing.T) {
	t.Parallel()

	battery := infratest.GetTestEneloopBattery()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		err := battery.SetCharging(0.5)
		require.NoError(t, err)

		assert.Equal(t, battery.MaxChargeRate/2, battery.ChargeRate)
	})

	t.Run("validated", func(t *testing.T) {
		t.Parallel()

		prevChargeRate := battery.ChargeRate

		err := battery.SetCharging(1.5)
		assert.Error(t, err)

		assert.Equal(t, prevChargeRate, battery.ChargeRate)
	})
}
