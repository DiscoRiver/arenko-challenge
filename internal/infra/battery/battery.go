package battery

// Charger is an interface for assets able to charge or discharge.
type Charger interface {
	SetCharging(float64) error
}

// Battery is an interface providing common battery functionality.
type Battery interface {
	Charger
}
