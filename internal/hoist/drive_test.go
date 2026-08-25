package hoist

import (
	"errors"
	"testing"
	"time"

	"gatehoist/internal/alarm"
	"gatehoist/internal/model"
	"gatehoist/internal/opening"
	"gatehoist/internal/record"
)

// stuckPositioner simulates an in-position receipt that never arrives. The
// hoist must therefore fall back to its hard drive timeout instead of looping
// forever or silently reporting success.
type stuckPositioner struct{}

func (stuckPositioner) Reached(gateID string, dir model.DriveDirection) bool {
	return false
}

func newTestService(t *testing.T) *Service {
	t.Helper()
	recorder := record.NewRecorder(t.TempDir())
	alarms := alarm.NewService(recorder)
	op := opening.NewService()
	return NewService(op, alarms)
}

// TestDriveTimeoutReleasesHoist is the regression guard for the half-open
// deadlock: when the in-position receipt never comes back, Drive must hit its
// hard timeout, surface ErrDriveTimeout (not a silent nil success), and reset
// the hoist so it releases the gate and is free to be re-driven afterwards.
func TestDriveTimeoutReleasesHoist(t *testing.T) {
	s := newTestService(t)
	s.Register("gate1")
	s.SetPositioner(stuckPositioner{})

	err := s.Drive("gate1", model.DriveOpen, 20*time.Millisecond)
	if !errors.Is(err, model.ErrDriveTimeout) {
		t.Fatalf("drive timeout: expected ErrDriveTimeout, got %v", err)
	}
	if s.Driving("gate1") {
		t.Fatal("hoist must not be left in the driving state after a timeout")
	}
	st, ok := s.State("gate1")
	if !ok || st != model.HoistNormal {
		t.Fatalf("hoist must be reset to normal after a timeout, got %v", st)
	}
	if f := s.Force("gate1"); f != 0 {
		t.Fatalf("hoist holding force must be released after a timeout, got %v", f)
	}
}

// TestDriveSuccessStillFinishes guards the happy path: when the receipt does
// arrive, Drive completes normally and reports no error.
func TestDriveSuccessStillFinishes(t *testing.T) {
	s := newTestService(t)
	s.Register("gate1")
	// defaultPositioner always reports Reached, so Drive finishes at once.

	if err := s.Drive("gate1", model.DriveOpen, time.Second); err != nil {
		t.Fatalf("unexpected drive error: %v", err)
	}
	if s.Driving("gate1") {
		t.Fatal("hoist must clear driving flag once a drive finishes")
	}
	if f := s.Force("gate1"); f != 10 {
		t.Fatalf("open drive should leave holding force at 10, got %v", f)
	}
}
