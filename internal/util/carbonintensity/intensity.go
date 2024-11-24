// Copyright © 2024-present DiscoRiver. All Rights Reserved.

package carbonintensity

import (
	"encoding/json"
	"errors"
	"net/http"
)

var (
	ErrNoCarbonIntensity = errors.New("no carbon intensity data found")
	ErrIndexNotInMap     = errors.New("index not in map")
)

// Response is the response from a successful call
// to https://carbon-intensity.github.io/api-definitions/#get-intensity
type Response struct {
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
func FetchCarbonIntensity() (string, error) {
	/*
		I didn't want to get too hung up on too much logic surrounding the actual call to the API, as I wanted
		to spend more time with the Battery interface. Keeping things simple here.
	*/
	resp, err := http.Get("https://api.carbonintensity.org.uk/intensity")
	if err != nil {
		return "", err
	}

	var intensityStruct Response
	err = json.NewDecoder(resp.Body).Decode(&intensityStruct)
	if err != nil {
		return "", err
	}

	if len(intensityStruct.Data) == 0 {
		return "", ErrNoCarbonIntensity
	}

	return intensityStruct.Data[0].Intensity.Index, nil
}
