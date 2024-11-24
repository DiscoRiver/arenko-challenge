// Copyright © 2024-present DiscoRiver. All Rights Reserved.

package battery

import "time"

// Charger is an interface for assets able to charge or discharge.
type Charger interface {
	SetCharging(rate float64) error
}

// Battery is an interface providing common battery functionality.
type Battery interface {
	Charge(duration time.Duration)
	Discharge(duration time.Duration)
	GetSoC() int

	Charger
}
