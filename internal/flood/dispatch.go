package flood

import (
	"time"

	"gatehoist/internal/model"
)

func (s *Service) SetTarget(target int) error {
	gateIDs := s.gates.List()
	newSeq := buildSequence(gateIDs, target)
	hash := sequenceHash(newSeq)
	s.mu.Lock()
	s.target = target
	s.sequence = newSeq
	// 目标变化会生成新的启闭顺序；仅当顺序确实改变时才重新下发，避免对同一目标重复动作。
	changed := hash != s.lastHash
	s.lastHash = hash
	s.mu.Unlock()
	if !changed {
		return nil
	}
	return s.Dispatch()
}

func (s *Service) Dispatch() error {
	s.mu.Lock()
	seq := append([]GateCommand{}, s.sequence...)
	s.mu.Unlock()
	changed := false
	for _, cmd := range seq {
		if !s.gates.AutoDriveAllowed(cmd.GateID) {
			s.recorder.WriteEvent(model.Event{Kind: "flood_skip", GateID: cmd.GateID, Detail: "auto drive blocked"})
			continue
		}
		desired := cmd.Opening > 0
		current, ok := s.gates.State(cmd.GateID)
		if !ok {
			continue
		}
		currentlyOpen := current == model.GateOpen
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
