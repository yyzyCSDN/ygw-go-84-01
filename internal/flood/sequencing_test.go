package flood

import (
	"testing"
	"time"

	"gatehoist/internal/alarm"
	"gatehoist/internal/gate"
	"gatehoist/internal/hoist"
	"gatehoist/internal/lock"
	"gatehoist/internal/opening"
	"gatehoist/internal/record"
)

// newTestService 装配一个可驱动到 GateOpen 的编排服务用于测试让位行为。
// hoist 默认 positioner 立即返回到位，因此 gate.Open 可成功完成。
func newTestService(t *testing.T, gateIDs ...string) (*Service, *gate.Service, *record.Recorder) {
	t.Helper()
	dir := t.TempDir()
	recorder := record.NewRecorder(dir)
	alarmSvc := alarm.NewService(recorder)
	hoistSvc := hoist.NewService(opening.NewService(), alarmSvc)
	gateSvc := gate.NewService(hoistSvc, alarmSvc, recorder)
	for _, id := range gateIDs {
		gateSvc.Register(id)
	}
	lockSvc := lock.NewService()
	floodSvc := NewService(gateSvc, lockSvc, recorder)
	// 缩短等待预算，避免超时分支拖慢测试。
	floodSvc.SetWaitBudget(2 * time.Second)
	return floodSvc, gateSvc, recorder
}

// TestDispatchYieldsToManualGate 验证编排 Dispatch 在闸门被现场手动控制时让位：
// 手动闸门保持原态（closed），不被自动下发的 open 动作覆盖。
func TestDispatchYieldsToManualGate(t *testing.T) {
	svc, gates, _ := newTestService(t, "gate1", "gate2")

	// 目标开 2 孔，序列对 gate1、gate2 均要求 open。
	if err := svc.SetTarget(2); err != nil {
		t.Fatalf("SetTarget: %v", err)
	}

	// 重置为 closed，模拟一次干净开局。
	gates.Close("gate1")
	gates.Close("gate2")

	// 值班员现场手动控制 gate1：手动标记置位，编排不得覆盖。
	if err := gates.SetManual("gate1", true); err != nil {
		t.Fatalf("SetManual: %v", err)
	}

	if err := svc.Dispatch(); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}

	// 手动闸门应保持 closed（编排让位，未下发 open）。
	if open := gates.IsOpen("gate1"); open {
		t.Fatalf("manual gate1 should be left untouched, got open")
	}
	// 非手动闸门应被编排正常驱动到 open。
	if open := gates.IsOpen("gate2"); !open {
		t.Fatalf("non-manual gate2 should be driven open by dispatch")
	}
}

// TestDischargeYieldsToManualGate 验证 Discharge 同样在手动闸门上让位：
// 手动闸门不被驱动、不被等待到位，编排继续处理其余闸门。
func TestDischargeYieldsToManualGate(t *testing.T) {
	svc, gates, _ := newTestService(t, "gate1", "gate2")

	if err := svc.SetTarget(2); err != nil {
		t.Fatalf("SetTarget: %v", err)
	}
	// 重置干净开局。
	gates.Close("gate1")
	gates.Close("gate2")

	// 值班员手动控制 gate1。
	if err := gates.SetManual("gate1", true); err != nil {
		t.Fatalf("SetManual: %v", err)
	}

	if err := svc.Discharge(); err != nil {
		t.Fatalf("Discharge: %v", err)
	}

	// 手动闸门保持 closed，编排未覆盖。
	if open := gates.IsOpen("gate1"); open {
		t.Fatalf("manual gate1 should be left untouched, got open")
	}
	// 非手动闸门正常被驱动开启。
	if open := gates.IsOpen("gate2"); !open {
		t.Fatalf("non-manual gate2 should be driven open by discharge")
	}
}

// TestDispatchNoManualDrivesAll 验证无手动标记时编排回归正常：所有目标闸门被驱动。
func TestDispatchNoManualDrivesAll(t *testing.T) {
	svc, gates, _ := newTestService(t, "gate1", "gate2")

	if err := svc.SetTarget(2); err != nil {
		t.Fatalf("SetTarget: %v", err)
	}
	gates.Close("gate1")
	gates.Close("gate2")

	if err := svc.Dispatch(); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if !gates.IsOpen("gate1") || !gates.IsOpen("gate2") {
		t.Fatalf("both gates should be open when none is manual")
	}
}

// TestDispatchLogsManualSkip 验证编排让位时记录 flood_manual_skip 事件，
// 便于现场事后追溯为何某孔闸门未参与自动编排。
func TestDispatchLogsManualSkip(t *testing.T) {
	svc, gates, recorder := newTestService(t, "gate1", "gate2")

	if err := svc.SetTarget(2); err != nil {
		t.Fatalf("SetTarget: %v", err)
	}
	gates.Close("gate1")
	gates.Close("gate2")
	if err := gates.SetManual("gate1", true); err != nil {
		t.Fatalf("SetManual: %v", err)
	}

	if err := svc.Dispatch(); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}

	events, err := recorder.ListEvents(0)
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	var sawSkip bool
	for _, ev := range events {
		if ev.Kind == "flood_manual_skip" && ev.GateID == "gate1" {
			sawSkip = true
		}
	}
	if !sawSkip {
		t.Fatalf("expected flood_manual_skip event for gate1, got events: %+v", events)
	}
}
