package gate_test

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

func TestManualStateSyncedToAuto(t *testing.T) {
	rec := record.NewRecorder(t.TempDir())
	op := opening.NewService()
	al := alarm.NewService(rec)
	hs := hoist.NewService(op, al)
	gs := gate.NewService(hs, al, rec)
	gs.Register("g1")
	gs.Register("g2")
	gs.SetManual("g1", true)
	if err := gs.Open("g1"); err != nil {
		t.Fatalf("manual open failed: %v", err)
	}
	fs := flood.NewService(gs, lock.NewService(), rec)
	if err := fs.SetTarget(0); err != nil {
		t.Fatalf("set target 0: %v", err)
	}
	st, _ := gs.State("g1")
	if st != model.GateOpen {
		t.Fatal("manual gate must not be auto-closed")
	}
}
