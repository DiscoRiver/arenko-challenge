// Copyright © 2024-present DiscoRiver. All Rights Reserved.

package battery

// Charger is an interface for assets able to charge or discharge.
type Charger interface {
	SetCharging(float64) error
}

// Battery is an interface providing common battery functionality.
type Battery interface {
	Charger
}
