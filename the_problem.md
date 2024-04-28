## Requirements Outline
- Control for two batteries, `battery-a` & `battery-b`
  - When carbon intensity of the grid is `low`, charge battery with the low carbon energy
  - When carbon intensity of the grid is `high`, discharge energy into the grid to offset high carbon energy

- The batteries should adhere to this interface;
```go
/*
Charger is an interface onto a battery or any other type of asset which is able to charge or discharge.

A value of +1.0 tells the Charger to draw energy from the grid at its max rate. A value of -1.0 tells the Charger to dump energy into the grid at its max rate.
 */
type Charger interface {
SetCharging(float64) error
}
```

- Intensity can be obtained using this resource `https://carbon-intensity.github.io/api-definitions/#intensity`
  - Code should pull the current carbon intensity and update the battery every half-hour.

## Initial thoughts

It would be easy to simply set the charge rate to +1.0 or -1.0 when carbon on the grid is `low` or `high` respectively, and `+0.0` when it's neither value, but I suspect an inverse relationship between the carbon on the grid and the charge rate would be more acceptable.

The `intensity` values according to https://carbon-intensity.github.io/api-definitions/#intensity-1 can be `very low`, `low`, `moderate`, `high`, and `very high`, giving use a simple relationship of `+1.0`, `+0.5`, `+0.0`, `-0.5`, `-1.0` for each level of intensity. 

Since the requirements are vague with _how much_ to charge/discharge the battery when carbon is `high` or `low`, I'm taking this design approach as I think it better reflects what I'd expect in production. However, there is room for improvement, and in reality, the relationship between carbon on the grid and [dis]charge rate is almost certainly more complex.

