package opening_test

import (
	"testing"

	"gatehoist/internal/opening"
)

func TestStaleTelemetryNotOverwritten(t *testing.T) {
	op := opening.NewService()
	op.RecordAt("g1", 95, 100)
	op.RecordAt("g1", 10, 50)
	latest, ok := op.Latest("g1")
	if !ok {
		t.Fatal("expected a sample")
	}
	if latest.Percent != 95 {
		t.Fatalf("stale telemetry must not overwrite fresh, got %d", latest.Percent)
	}
}
