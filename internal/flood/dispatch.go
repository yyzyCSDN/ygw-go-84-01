package flood

import (
	"strconv"
	"time"

	"gatehoist/internal/model"
)

func (s *Service) SetTarget(target int) error {
	gateIDs := s.gates.List()
	newSeq := buildSequence(gateIDs, target)
	newHash := sequenceHash(newSeq)
	s.mu.Lock()
	changed := newHash != s.lastHash
	s.target = target
	s.sequence = newSeq
	s.lastHash = newHash
	s.mu.Unlock()
	if !changed {
		return nil
	}
	s.recorder.WriteEvent(model.Event{Kind: "flood_target", GateID: "", Detail: strconv.Itoa(target)})
	return s.Dispatch()
}

func (s *Service) Dispatch() error {
	s.mu.Lock()
	seq := append([]GateCommand{}, s.sequence...)
	s.mu.Unlock()
	changed := false
	for _, cmd := range seq {
		// 值班员现场手动控制该闸门时，编排让位：不下发驱动，避免覆盖手动操作。
		if s.manualHeld(cmd.GateID) {
			s.recorder.WriteEvent(model.Event{Kind: "flood_manual_skip", GateID: cmd.GateID, Detail: "manual override active, dispatch yields"})
			continue
		}
		desired := cmd.Opening > 0
		currentlyOpen := s.gates.IsOpen(cmd.GateID)
		if desired && !currentlyOpen {
			if err := s.gates.Open(cmd.GateID); err != nil {
				return err
			}
			changed = true
		}
		if !desired && currentlyOpen {
			if err := s.gates.Close(cmd.GateID); err != nil {
				return err
			}
			changed = true
		}
	}
	if changed {
		s.transition(model.FloodDischarging)
	}
	return nil
}

func (s *Service) WaitForPosition(gateID string, budget time.Duration) error {
	deadline := time.Now().Add(budget)
	for {
		if s.positionReached(gateID) {
			return nil
		}
		if time.Now().After(deadline) {
			s.recorder.WriteEvent(model.Event{Kind: "flood_wait_timeout", GateID: gateID, Detail: "position not reached within budget"})
			s.recorder.WriteEvent(model.Event{Kind: "flood_wait_abort", GateID: gateID, Detail: "aborting sequence step"})
			s.transition(model.FloodIdle)
			s.mu.Lock()
			s.sequence = nil
			s.mu.Unlock()
			return model.ErrFloodTimeout
		}
		time.Sleep(time.Millisecond)
	}
}

func (s *Service) positionReached(gateID string) bool {
	return s.gates.IsSettled(gateID)
}

// manualHeld 报告闸门是否处于值班员现场手动控制。
// 编排在手动期间必须让位，避免自动下发动作覆盖手动操作。
func (s *Service) manualHeld(gateID string) bool {
	manual, ok := s.gates.Manual(gateID)
	return ok && manual
}
