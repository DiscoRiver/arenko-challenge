package main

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

// Battery is an interface providing common battery functionality.
type Battery interface {
	/*
		Ideally we'd have a method set defined here to define battery behaviours.
	*/

	Charger
}
