package hoist_test

import (
	"testing"
	"time"

	"gatehoist/internal/alarm"
	"gatehoist/internal/hoist"
	"gatehoist/internal/model"
	"gatehoist/internal/opening"
	"gatehoist/internal/record"
)

type stuckPositioner struct{}

func (stuckPositioner) Reached(gateID string, dir model.DriveDirection) bool {
	return false
}

func TestHoistTimeoutRecovers(t *testing.T) {
	rec := record.NewRecorder(t.TempDir())
	op := opening.NewService()
	al := alarm.NewService(rec)
	hs := hoist.NewService(op, al)
	hs.Register("g1")
	hs.SetPositioner(stuckPositioner{})
	err := hs.Drive("g1", model.DriveOpen, 5*time.Millisecond)
	if err != model.ErrDriveTimeout {
		t.Fatalf("expected drive timeout, got %v", err)
	}
	if hs.Driving("g1") {
		t.Fatal("hoist must not remain driving after timeout")
	}
}
