package hoist_test

import (
	"testing"

	"gatehoist/internal/alarm"
	"gatehoist/internal/hoist"
	"gatehoist/internal/opening"
	"gatehoist/internal/record"
)

func TestHoistCacheInvalidatedOnOpening(t *testing.T) {
	rec := record.NewRecorder(t.TempDir())
	op := opening.NewService()
	al := alarm.NewService(rec)
	hs := hoist.NewService(op, al)
	hs.Register("g1")
	op.Record("g1", 10)
	_ = hs.DetectOverload("g1")
	op.Record("g1", 95)
	if !hs.DetectOverload("g1") {
		t.Fatal("expected overload after opening update")
	}
}
