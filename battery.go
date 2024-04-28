package main

import (
	"errors"
	"fmt"
)

var (
	maxChargeRate = 1.0
	minChargeRate = -1.0

	ErrChargeRateInvalid = errors.New("charge rate is invalid")
)

/*
Charger is an interface onto a battery or any other type of asset which is
able to charge or discharge.

A value of +1.0 tells the Charger to draw energy from the grid at its max
rate. A value of -1.0 tells the Charger to dump energy into the grid at its
max rate.
*/
type Charger interface {
	SetCharging(float64) error
}

type Battery interface {
	/*
		Ideally we'd have a method set defined here to define battery behaviours.
	*/

	Charger
}

type Battery1 struct {
	chargeRate float64

	Battery
}

func (b *Battery1) SetCharging(rate float64) error {
	if ok, err := isValidChargeRate(rate); ok && err == nil {
		b.chargeRate = rate
	} else {
		return err
	}
	return nil
}

func isValidChargeRate(rate float64) (bool, error) {
	if rate > maxChargeRate {
		return false, fmt.Errorf("%w: value %.2f exceeds permitted maximum value %.2f", ErrChargeRateInvalid, rate, maxChargeRate)
	} else if rate > minChargeRate {
		return false, fmt.Errorf("%w: value %.2f exceeds permitted minimum value %.2f", ErrChargeRateInvalid, rate, minChargeRate)
	}

	return true, nil
}
