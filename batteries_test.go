package main

import (
	"testing"
)

var (
	batteryTests = []struct {
		name    string
		rate    float64
		wantErr bool
	}{
		{"TestNeutralChargeRate", 0.0, false},
		{"TestMaxChargeRate", 1.0, false},
		{"TestMinChargeRate", -1.0, false},
		{"TestExceedsMaxChargeRate", 2.0, true},
		{"TestExceedsMinChargeRate", -2.0, true},
	}
)

func TestEneloop_SetCharging(t *testing.T) {
	for _, tt := range batteryTests {
		t.Run(tt.name, func(t *testing.T) {
			b := NewEneloop()

			// Receive message but do nothing with them here.
			messagesBlackHole(b.messages)

			if err := b.SetCharging(tt.rate); (err != nil) != tt.wantErr {
				t.Errorf("SetCharging() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestEnergizer_SetCharging(t *testing.T) {
	for _, tt := range batteryTests {
		t.Run(tt.name, func(t *testing.T) {
			b := NewEnergizer()

			// Receive message but do nothing with them here.
			messagesBlackHole(b.messages)

			if err := b.SetCharging(tt.rate); (err != nil) != tt.wantErr {
				t.Errorf("SetCharging() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func messagesBlackHole(c chan string) {
	// Receive message but do nothing with them here.
	go func() {
		for {
			select {
			case <-c:
			}
		}
	}()
}
