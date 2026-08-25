package gate

import (
	"testing"
	"time"

	"gatehoist/internal/alarm"
	"gatehoist/internal/hoist"
	"gatehoist/internal/model"
	"gatehoist/internal/opening"
	"gatehoist/internal/record"
)

// stuckPositioner reports the gate has reached the open position but never
// reaches the close position, so Drive(DriveClose) times out on every attempt.
type stuckPositioner struct{}

func (stuckPositioner) Reached(gateID string, dir model.DriveDirection) bool {
	return dir == model.DriveOpen
}

func newTestService(t *testing.T) (*Service, *hoist.Service, *alarm.Service) {
	t.Helper()
	op := opening.NewService()
	recorder := record.NewRecorder(t.TempDir())
	alarms := alarm.NewService(recorder)
	hoists := hoist.NewService(op, alarms)
	gates := NewService(hoists, alarms, recorder)
	gates.SetDriveBudget(5 * time.Millisecond)
	return gates, hoists, alarms
}

// TestCloseFailureReportsAndKeepsGateOpen is the regression test for the bug
// where Close discarded the drive error, marked the gate closed, and returned
// nil even though the gate never moved. After the fix a close that cannot
// complete must: leave the gate in a non-closed state, raise a close_failed
// alarm, and return a non-nil error.
func TestCloseFailureReportsAndKeepsGateOpen(t *testing.T) {
	gates, hoists, alarms := newTestService(t)
	hoists.SetPositioner(stuckPositioner{})

	gates.Register("gate1")
	if err := gates.Open("gate1"); err != nil {
		t.Fatalf("open: %v", err)
	}
	if st, _ := gates.State("gate1"); st != model.GateOpen {
		t.Fatalf("precondition: gate must be open, got %s", st)
	}

	err := gates.Close("gate1")
	if err == nil {
		t.Fatal("Close must report an error when the gate does not move, got nil")
	}

	st, _ := gates.State("gate1")
	if st == model.GateClosed {
		t.Fatalf("gate must NOT be marked closed when close failed, got state %s", st)
	}
	if st != model.GateFault {
		t.Fatalf("gate must be in fault state after close failure, got %s", st)
	}

	if !alarms.HasActive("gate1") {
		t.Fatal("a close_failed alarm must be raised when close fails")
	}
	active := alarms.Active("gate1")
	found := false
	for _, a := range active {
		if a.Kind == model.AlarmCloseFailed {
			found = true
		}
	}
	if !found {
		t.Fatalf("close_failed alarm must be among active alarms, got %v", active)
	}
}

// TestCloseSuccessMarksClosed confirms the happy path still works: when the
// drive reaches the close position the gate is marked closed and no alarm is
// raised.
func TestCloseSuccessMarksClosed(t *testing.T) {
	gates, _, alarms := newTestService(t)
	gates.Register("gate1")
	if err := gates.Open("gate1"); err != nil {
		t.Fatalf("open: %v", err)
	}

	if err := gates.Close("gate1"); err != nil {
		t.Fatalf("close: %v", err)
	}

	st, _ := gates.State("gate1")
	if st != model.GateClosed {
		t.Fatalf("gate must be closed after successful close, got %s", st)
	}
	if alarms.HasActive("gate1") {
		t.Fatal("no alarm must be raised after a successful close")
	}
}
