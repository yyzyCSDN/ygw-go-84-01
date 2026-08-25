package gate_test

import (
	"testing"
	"time"

	"gatehoist/internal/alarm"
	"gatehoist/internal/gate"
	"gatehoist/internal/hoist"
	"gatehoist/internal/model"
	"gatehoist/internal/opening"
	"gatehoist/internal/record"
)

type closeFailsPositioner struct{}

func (closeFailsPositioner) Reached(gateID string, dir model.DriveDirection) bool {
	return dir == model.DriveOpen
}

func TestCloseErrorNotSwallowed(t *testing.T) {
	rec := record.NewRecorder(t.TempDir())
	op := opening.NewService()
	al := alarm.NewService(rec)
	hs := hoist.NewService(op, al)
	hs.SetPositioner(closeFailsPositioner{})
	gs := gate.NewService(hs, al, rec)
	gs.Register("g1")
	gs.SetDriveBudget(5 * time.Millisecond)
	if err := gs.Open("g1"); err != nil {
		t.Fatalf("open failed: %v", err)
	}
	if err := gs.Close("g1"); err == nil {
		t.Fatal("close failure must not be swallowed")
	}
	st, _ := gs.State("g1")
	if st == model.GateClosed {
		t.Fatal("gate must not report closed after failed close")
	}
}
