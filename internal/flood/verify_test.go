package flood_test

import (
	"testing"
	"time"

	"gatehoist/internal/alarm"
	"gatehoist/internal/flood"
	"gatehoist/internal/gate"
	"gatehoist/internal/hoist"
	"gatehoist/internal/lock"
	"gatehoist/internal/model"
	"gatehoist/internal/opening"
	"gatehoist/internal/record"
)

type stuckPositioner struct{}

func (stuckPositioner) Reached(gateID string, dir model.DriveDirection) bool {
	return false
}

func TestFloodWaitTimeoutHandled(t *testing.T) {
	rec := record.NewRecorder(t.TempDir())
	op := opening.NewService()
	al := alarm.NewService(rec)
	hs := hoist.NewService(op, al)
	hs.SetPositioner(stuckPositioner{})
	gs := gate.NewService(hs, al, rec)
	gs.Register("g1")
	gs.SetDriveBudget(5 * time.Millisecond)
	_ = gs.Open("g1")
	fs := flood.NewService(gs, lock.NewService(), rec)
	if err := fs.WaitForPosition("g1", 5*time.Millisecond); err == nil {
		t.Fatal("wait timeout must be treated as failure")
	}
}
