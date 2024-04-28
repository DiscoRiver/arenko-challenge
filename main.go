package main

import (
	"fmt"
	"log"
	"time"
)

var (
	checkCarbonIntensityDelay = 30 * time.Minute
)

func main() {
	log.Println("service started")

	battery1 := NewEneloop()
	battery2 := NewEnergizer()
	batteries := []Battery{battery1, battery2}

	logChan := fanInMessages(battery1.messages, battery2.messages)
	go func() {
		log.Println("ready to receive messages from batteries")
		for {
			select {
			case message := <-logChan:
				log.Println(message)
			}
		}
	}()

	for {
		log.Println("checking carbon intensity")

		currentCarbonIntensity := getCurrentCarbonIntensity()
		if len(currentCarbonIntensity.Data) != 1 {
			log.Fatalf("expected exactly one carbon intensity result, got %d\n", len(currentCarbonIntensity.Data))
		}

		currentCarbonIndex := currentCarbonIntensity.Data[0].Intensity.Index
		log.Println("current carbon intensity is", currentCarbonIndex)

		if chargeRate, err := getChargeRateFromIntensityIndex(currentCarbonIndex); err == nil {
			log.Println("setting charge rate for batteries")

			for i := range batteries {
				err := batteries[i].SetCharging(chargeRate)
				if err != nil {
					log.Println("could not set charge rate:", err)
				}
			}
		}

		log.Println("next rate adjustment occurs at", time.Now().Add(checkCarbonIntensityDelay))

		/*
			Sleep for 30 minutes. If I was designing this as an AWS microservice, I would
			implement SQS and subscribe a battery service that would update connected batteries.
		*/
		time.Sleep(checkCarbonIntensityDelay)
	}

}

func fanInMessages(battery1, battery2 <-chan string) <-chan string {
	c := make(chan string)
	go func() {
		for {
			select {
			case s := <-battery1:
				c <- fmt.Sprintf("battery1: %s", s)
			case s := <-battery2:
				c <- fmt.Sprintf("battery2: %s", s)
			}
		}
	}()
	return c
}
