package model

import "testing"

func TestGateTransitions(t *testing.T) {
	if !CanTransitionGate(GateClosed, GateOpening) {
		t.Fatal("closed must be able to open")
	}
	if !CanTransitionGate(GateOpening, GateOpen) {
		t.Fatal("opening must reach open")
	}
	if CanTransitionGate(GateOpen, GateOpening) {
		t.Fatal("open must not jump back to opening")
	}
}

func TestHoistTransitions(t *testing.T) {
	if !CanTransitionHoist(HoistNormal, HoistOverload) {
		t.Fatal("normal must be able to overload")
	}
	if !CanTransitionHoist(HoistOverload, HoistTripped) {
		t.Fatal("overload must be able to trip")
	}
	if !CanTransitionHoist(HoistTripped, HoistReset) {
		t.Fatal("tripped must be able to reset")
	}
	if CanTransitionHoist(HoistTripped, HoistNormal) {
		t.Fatal("tripped must pass through reset")
	}
}

func TestFloodTransitions(t *testing.T) {
	if !CanTransitionFlood(FloodIdle, FloodSequencing) {
		t.Fatal("idle must reach sequencing")
	}
	if !CanTransitionFlood(FloodSequencing, FloodDischarging) {
		t.Fatal("sequencing must reach discharging")
	}
}

func TestStateStrings(t *testing.T) {
	if GateOpen.String() != "open" {
		t.Fatalf("unexpected gate string: %s", GateOpen.String())
	}
	if HoistTripped.String() != "tripped" {
		t.Fatalf("unexpected hoist string: %s", HoistTripped.String())
	}
	if FloodDischarging.String() != "discharging" {
		t.Fatalf("unexpected flood string: %s", FloodDischarging.String())
	}
	if DriveOpen.String() != "open" {
		t.Fatalf("unexpected direction string: %s", DriveOpen.String())
	}
}
