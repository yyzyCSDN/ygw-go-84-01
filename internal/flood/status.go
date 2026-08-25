package flood

import "gatehoist/internal/model"

func (s *Service) Progress() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	done := 0
	for _, cmd := range s.sequence {
		if cmd.Opening <= 0 {
			continue
		}
		if !s.gates.Has(cmd.GateID) {
			s.recorder.WriteEvent(model.Event{Kind: "flood_unknown_gate", GateID: cmd.GateID, Detail: "skip unregistered gate"})
			continue
		}
		g := s.gates.Get(cmd.GateID)
		if g.IsOpen() {
			done++
		} else {
			s.recorder.WriteEvent(model.Event{Kind: "flood_progress_pending", GateID: cmd.GateID, Detail: "gate not yet open"})
		}
	}
	return done
}

func (s *Service) GateOpening(gateID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, cmd := range s.sequence {
		if cmd.GateID == gateID {
			return cmd.Opening
		}
	}
	return 0
}

func (s *Service) Discharging() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state == model.FloodDischarging
}
