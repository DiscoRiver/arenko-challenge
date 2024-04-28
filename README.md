# Arenko Challenge

This tool pulls data on grid carbon intensity from https://carbon-intensity.github.io/api-definitions/#carbon-intensity-api-v2-0-0 and translates the intensity `index` into a value used to determine the charge (or discharge) of a battery to (or from) the grid.

The mapping of `index` to a charge rate is as follows;

```go
conversionMap := map[string]float64{
		"very low":  +1.0,
		"low":       +0.5,
		"moderate":  +0.0,
		"high":      -0.5,
		"very high": -1.0,
	}
```

Justification for this mapping is provided in `the_problem.md`

# Build and Run

## Docker

Run `./build_and_run.sh` to deploy and run the application with docker. You will be presented with a terminal prompt for the container, where you can run `arenko-challenge` to start the application.

## Raw

To run on your local machine, assuming you have go version `1.22` installed and configured correctly, use `go run .` within this directory.

# Notes for Reviewers

Currently, I have 3 outstanding technical assessments to complete, so in the interest of time, I wanted to primarily focus on the `Battery` interface and ensuring this was as elegant and  flexible as possible within the boundaries of the prompt. I hope I achieved that, but I understand there is room for improvement in some other areas. I have tried to add comments where possible to outline things I would change given more time. 

Also, this microservice would ideally be defined architecturally, specifically with regards to obtaining the current carbon intensity from the API, so I didn't focus too much on providing extensive error handling and retry logic for this.

Finally, I didn't really need to use channels, but I felt it was important for me to sell my understanding.

They say art is never finished, only abandoned, right?

Overall I had fun, and I hope I demonstrated my capability as a Go Engineer. As always I welcome feedback.
