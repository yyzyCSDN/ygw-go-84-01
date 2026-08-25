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
		// 值班员现场手动控制该闸门时，编排让位：既不下发驱动也不等待到位，
		// 避免覆盖刚动的手动操作。手动闸门由现场负责，编排不参与。
		if s.manualHeld(cmd.GateID) {
			s.recorder.WriteEvent(model.Event{Kind: "flood_manual_skip", GateID: cmd.GateID, Detail: "manual override active, discharge yields"})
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
