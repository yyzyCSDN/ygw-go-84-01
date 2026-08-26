package flood_test

import (
	"testing"

	"gatehoist/internal/model"
)

func TestFloodTransitionValid(t *testing.T) {
	if model.CanTransitionFlood(model.FloodDischarging, model.FloodSequencing) {
		t.Fatal("flood state machine must not allow discharging -> sequencing")
	}
}
