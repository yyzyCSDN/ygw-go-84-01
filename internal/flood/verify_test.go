package flood_test

import (
	"testing"

	"gatehoist/internal/alarm"
	"gatehoist/internal/flood"
	"gatehoist/internal/gate"
	"gatehoist/internal/hoist"
	"gatehoist/internal/lock"
	"gatehoist/internal/model"
	"gatehoist/internal/opening"
	"gatehoist/internal/record"
)

func TestFloodSeqRedispatchedOnTarget(t *testing.T) {
	rec := record.NewRecorder(t.TempDir())
	op := opening.NewService()
	al := alarm.NewService(rec)
	hs := hoist.NewService(op, al)
	gs := gate.NewService(hs, al, rec)
	for _, id := range []string{"gate1", "gate2", "gate3"} {
		gs.Register(id)
	}
	fs := flood.NewService(gs, lock.NewService(), rec)
	if err := fs.SetTarget(1); err != nil {
		t.Fatalf("set target 1: %v", err)
	}
	if err := fs.SetTarget(3); err != nil {
		t.Fatalf("set target 3: %v", err)
	}
	st, _ := gs.State("gate3")
	if st != model.GateOpen {
		t.Fatal("gate3 must be open after target update")
	}
}
