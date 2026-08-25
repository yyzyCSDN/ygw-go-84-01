package gate

import (
	"errors"
	"testing"
	"time"

	"gatehoist/internal/alarm"
	"gatehoist/internal/hoist"
	"gatehoist/internal/model"
	"gatehoist/internal/opening"
	"gatehoist/internal/record"
)

// stuckPositioner simulates an in-position receipt that never arrives, so the
// hoist must fall back to its hard drive timeout instead of stranding the gate.
type stuckPositioner struct{}

func (stuckPositioner) Reached(gateID string, dir model.DriveDirection) bool { return false }

// reachPositioner reports the in-position receipt immediately, letting a drive
// complete on the first poll. It is swapped in to prove the gate can be
// re-driven after a timeout-induced fault has been reset.
type reachPositioner struct{}

func (reachPositioner) Reached(gateID string, dir model.DriveDirection) bool { return true }

func newTestGateService(t *testing.T) (*Service, *hoist.Service) {
	t.Helper()
	recorder := record.NewRecorder(t.TempDir())
	alarms := alarm.NewService(recorder)
	hoists := hoist.NewService(opening.NewService(), alarms)
	svc := NewService(hoists, alarms, recorder)
	svc.SetDriveBudget(20 * time.Millisecond)
	return svc, hoists
}

// TestOpenTimeoutFaultsAndRedrives reproduces the reported deadlock: the
// in-position receipt never comes back, so the gate must fault (not be left
// half-open reporting success), and after a reset the open action must be
// re-issuable.
func TestOpenTimeoutFaultsAndRedrives(t *testing.T) {
	svc, hoists := newTestGateService(t)
	svc.Register("gate1")
	hoists.SetPositioner(stuckPositioner{})

	// Drive never reaches position -> hard timeout -> gate faults.
	err := svc.Open("gate1")
	if !errors.Is(err, model.ErrDriveTimeout) {
		t.Fatalf("open should fail with ErrDriveTimeout, got %v", err)
	}
	if st, _ := svc.State("gate1"); st != model.GateFault {
		t.Fatalf("gate should be faulted after a drive timeout, got %v", st)
	}
	if hoists.Driving("gate1") {
		t.Fatal("hoist must release the gate (clear driving) after a timeout")
	}

	// Reset recovers the hoist and returns the gate to closed, clearing the
	// way for the open action to be re-issued.
	if err := svc.Reset("gate1"); err != nil {
		t.Fatalf("reset after timeout failed: %v", err)
	}
	if st, _ := svc.State("gate1"); st != model.GateClosed {
		t.Fatalf("gate should be closed after reset, got %v", st)
	}

	// Swap in a positioner whose receipt does arrive, then re-issue the open.
	hoists.SetPositioner(reachPositioner{})
	if err := svc.Open("gate1"); err != nil {
		t.Fatalf("re-drive after reset should succeed, got %v", err)
	}
	if st, _ := svc.State("gate1"); st != model.GateOpen {
		t.Fatalf("gate should be open after a successful re-drive, got %v", st)
	}
}
