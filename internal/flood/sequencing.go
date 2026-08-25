package flood

import "gatehoist/internal/model"

func (s *Service) Discharge() error {
	if err := s.Begin(); err != nil {
		return err
	}
	s.mu.Lock()
	seq := append([]GateCommand{}, s.sequence...)
	budget := s.waitBudget
	s.mu.Unlock()
	for _, cmd := range seq {
		if cmd.Opening <= 0 {
			continue
		}
		if err := s.gates.Open(cmd.GateID); err != nil {
			return err
		}
		if err := s.WaitForPosition(cmd.GateID, budget); err != nil {
			return err
		}
	}
	s.transition(model.FloodDischarging)
	return nil
}

func (s *Service) Abort() {
	s.End()
	s.mu.Lock()
	s.sequence = nil
	s.mu.Unlock()
}
