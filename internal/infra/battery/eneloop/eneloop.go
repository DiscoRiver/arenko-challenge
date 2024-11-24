// Copyright © 2024-present DiscoRiver. All Rights Reserved.

package eneloop

import (
	"fmt"
	"sync"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog"

	"github.com/discoriver/arenko-challenge/internal/infra/battery"
)

type Eneloop struct {
	Essentials
	mu sync.Mutex

	battery.Battery
}

type Essentials struct {
	Name        string
	SoC         int // State of Charge as a percentage
	MaxCapacity int
	MinCapacity int

	ChargeRate    float64 // MW per hour
	MaxChargeRate float64 // MW per hour

	Logger    zerolog.Logger
	Validator *validator.Validate
}

// NewBattery creates a new battery instance.
func NewBattery(essentials Essentials) *Eneloop {
	return &Eneloop{
		Essentials: essentials,
	}
}

// Charge increases the battery's SoC based on the charge rate.
func (b *Eneloop) Charge(duration time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()

	chargeAmount := int(b.ChargeRate * duration.Hours())
	newSoC := b.SoC + chargeAmount

	if newSoC > b.MaxCapacity {
		b.SoC = b.MaxCapacity
	} else {
		b.SoC = newSoC
	}

	b.Logger.Printf("[%s] Charging: New SoC = %d%%\n", b.Name, b.SoC)
}

// Discharge decreases the battery's SoC based on the discharge rate.
func (b *Eneloop) Discharge(duration time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()

	dischargeAmount := int(b.ChargeRate * duration.Hours())
	newSoC := b.SoC - dischargeAmount

	if newSoC < b.MinCapacity {
		b.SoC = b.MinCapacity
	} else {
		b.SoC = newSoC
	}

	b.Logger.Printf("[%s] Discharging: New SoC = %d%%\n", b.Name, b.SoC)
}

func (b *Eneloop) SetCharging(rate float64) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	err := b.Validator.Var(rate, "gte=-1,lte=1")
	if err != nil {
		b.Logger.Error().Err(fmt.Errorf("[%s] Set charge rate: %w", b.Name, err))

		return err
	}

	// Using rate against MaxChargeRate prevents being able to set the value out of bounds.
	b.ChargeRate = b.MaxChargeRate * rate

	return nil
}

// GetSoC retrieves the current state of charge.
func (b *Eneloop) GetSoC() int {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.SoC
}
