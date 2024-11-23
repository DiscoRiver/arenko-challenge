package carbonintensity

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// CarbonIntensityResponse is the response from a successful call to https://carbon-intensity.github.io/api-definitions/#get-intensity
type CarbonIntensityResponse struct {
	Data []struct {
		From      string `json:"from"`
		To        string `json:"to"`
		Intensity struct {
			Forecast int    `json:"forecast"`
			Actual   int    `json:"actual"`
			Index    string `json:"index"`
		} `json:"intensity"`
	} `json:"data"`
}

/*
getCurrentCarbonIntensity calls the resource https://api.carbonintensity.org.uk/intensity and processes
the response.

Doc: https://carbon-intensity.github.io/api-definitions/#get-intensity
*/
func getCurrentCarbonIntensity() CarbonIntensityResponse {
	/*
		I didn't want to get too hung up on too much logic surrounding the actual call to the API, as I wanted
		to spend more time with the Battery interface. Keeping things simple here.
	*/
	resp, err := http.Get("https://api.carbonintensity.org.uk/intensity")
	if err != nil {
		log.Fatalln(err)
	}

	var intensityStruct CarbonIntensityResponse
	err = json.NewDecoder(resp.Body).Decode(&intensityStruct)
	if err != nil {
		log.Fatalln(err)
	}
	return intensityStruct
}

/*
getChargeRateFromIntensityIndex translates the index from CarbonIntensityResponse, which indicates
carbon intensity on the grid, into a float64 value corresponding to the appropriate charge rate
for the battery, and returns it.

The lower the carbon intensity, the higher the charge rate should be. When carbon intensity is high,
charge rate should be a negative number to indicate discharge of the battery onto the grid.
*/
func getChargeRateFromIntensityIndex(index string) (float64, error) {
	conversionMap := map[string]float64{
		"very low":  +1.0,
		"low":       +0.5,
		"moderate":  +0.0,
		"high":      -0.5,
		"very high": -1.0,
	}

	if v, ok := conversionMap[index]; !ok {
		return 0, fmt.Errorf("index does not exist in map")
	} else {
		return v, nil
	}
}
