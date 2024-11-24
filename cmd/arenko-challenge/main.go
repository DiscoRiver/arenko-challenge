// Copyright © 2024-present DiscoRiver. All Rights Reserved.

package main

import (
	"os"
	"sync"
	"time"

	"github.com/discoriver/arenko-challenge/internal/util/config"

	"github.com/rs/zerolog"

	"github.com/discoriver/arenko-challenge/internal/infra/battery/eneloop"
	"github.com/discoriver/arenko-challenge/internal/util/appvalidator"
	"github.com/discoriver/arenko-challenge/internal/util/carbonintensity"
)

func main() {
	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()

	validator, err := appvalidator.New()
	if err != nil {
		logger.Fatal().Err(err).Msg("could not create validator")
	}

	cfg, err := config.Read()
	if err != nil {
		logger.Fatal().Err(err).Msg("could not read config")
	}

	// Initialize batteries
	batteryA := eneloop.NewBattery(eneloop.Essentials{
		Name:        "Battery-A",
		SoC:         50,
		MaxCapacity: 100,
		MinCapacity: 0,
		ChargeRate:  50, // fixed rate
		Logger:      logger,
		Validator:   validator,
	})

	batteryB := eneloop.NewBattery(eneloop.Essentials{
		Name:        "Battery-B",
		SoC:         50,
		MaxCapacity: 100,
		MinCapacity: 0,
		ChargeRate:  50, // fixed rate
		Logger:      logger,
		Validator:   validator,
	})

	// Goroutine to simulate battery charging/discharging
	var wg sync.WaitGroup
	wg.Add(1)

	logger.Info().Msgf("Carbon Intensity Inverval is %v", cfg.CarbonIntensityInterval)

	go func() {
		defer wg.Done()
		ticker := time.NewTicker(cfg.CarbonIntensityInterval)
		defer ticker.Stop()

		// This for loop syntax is a quick and dirty way to have an initial execution before waiting 30 minutes.
		for ; true; <-ticker.C {
			intensity, err := carbonintensity.FetchCarbonIntensity()
			if err != nil {
				logger.Info().Msgf("fetching carbon intensity: %v", err)

				continue
			}

			logger.Info().Msgf("Carbon Intensity: %s\n", intensity)

			// The requirements only account for "low" and "high" thresholds, so I haven't included others.
			if intensity == "low" { // Example threshold for "low" intensity
				batteryA.Charge(30 * time.Minute)
				batteryB.Charge(30 * time.Minute)
			} else if intensity == "high" {
				batteryA.Discharge(30 * time.Minute)
				batteryB.Discharge(30 * time.Minute)
			}
		}
	}()

	wg.Wait()
}
