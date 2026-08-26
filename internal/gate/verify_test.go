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

type stuckPositioner struct{}

func (stuckPositioner) Reached(gateID string, dir model.DriveDirection) bool {
	return false
}

func TestRecoveryUsesLatestSnapshot(t *testing.T) {
	rec := record.NewRecorder(t.TempDir())
	op := opening.NewService()
	al := alarm.NewService(rec)
	hs := hoist.NewService(op, al)
	hs.SetPositioner(stuckPositioner{})
	gs := gate.NewService(hs, al, rec)
	gs.Register("g1")
	gs.SetDriveBudget(5 * time.Millisecond)
	_ = gs.Open("g1")
	snap := gs.Snapshot()
	_ = al.Clear("g1", model.AlarmFault)
	_ = gs.Reset("g1")
	gs.Recover(snap)
	if st, _ := gs.State("g1"); st == model.GateFault {
		t.Fatal("recovery must not re-fault a restored gate")
	}
}
