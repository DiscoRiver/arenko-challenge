package main

import (
	"errors"
	"fmt"
)

var (
	/*
		Typically, I would define these per battery implementation, or add it to the Battery interface to allow flexibility
		when defining batteries that may like to specify different values (is battery overclocking a thing?), but I'm
		leaving this here to avoid over-complicating the design at this stage. We assume all batteries adhere to this limit.
	*/
	maxChargeRate = 1.0
	minChargeRate = -1.0

	// TODO: ErrChargeRateInvalid should be defined where the Battery interface is defined, probably as an interface method to get/set.
	ErrChargeRateInvalid = errors.New("charge rate is invalid")
)

/*
For the purpose of this test, I'm created two battery implementation which I've placed here for readability.

Typically, these implementations would exist elsewhere, likely in their own brand-specific packages. I used
Energizer and Eneloop here because I have little familiarity with industrial batteries.
*/

// Eneloop defines Battery functionality for Eneloop brand batteries.
type Eneloop struct {
	chargeRate float64
	messages   chan string
	Battery
}

func NewEneloop() *Eneloop {
	return &Eneloop{
		chargeRate: 0.0,
		messages:   make(chan string),
	}
}

func (b *Eneloop) SetCharging(rate float64) error {
	if ok, err := isValidChargeRate(rate); ok && err == nil {
		b.chargeRate = rate
		b.messages <- fmt.Sprintf("charging rate set to %.1f", rate)
	} else {
		return err
	}
	return nil
}

// Energizer defines Battery functionality for Energizer brand batteries.
type Energizer struct {
	chargeRate float64
	messages   chan string
	Battery
}

func NewEnergizer() *Energizer {
	return &Energizer{
		chargeRate: 0.0,
		messages:   make(chan string),
	}
}

func (b *Energizer) SetCharging(rate float64) error {
	if ok, err := isValidChargeRate(rate); ok && err == nil {
		b.chargeRate = rate
		// We can normalise this string using the Battery interface, since we want messages to remain
		// consistent across battery types.
		b.messages <- fmt.Sprintf("charging rate set to %.1f", rate)
	} else {
		return err
	}
	return nil
}

/*
isValidChargeRate checks to ensure rate is within the upper and lower bounds of our defined charge rate values,
and returns false and ErrChargeRateInvalid if it exceeds them.

Utilise `errors.Is` to identify the underlying error type.
*/
func isValidChargeRate(rate float64) (bool, error) {
	if rate > maxChargeRate {
		return false, fmt.Errorf("%w: value %.2f exceeds permitted maximum value %.2f", ErrChargeRateInvalid, rate, maxChargeRate)
	} else if rate < minChargeRate {
		return false, fmt.Errorf("%w: value %.2f exceeds permitted minimum value %.2f", ErrChargeRateInvalid, rate, minChargeRate)
	}

	return true, nil
}
