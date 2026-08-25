package gate

import "gatehoist/internal/model"

func (s *Service) PreFlight(gateID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.gates[gateID]
	if !ok {
		return model.ErrUnknownGate
	}
	if g.IsMoving() {
		return model.ErrInvalidTransition
	}
	return nil
}

func (s *Service) IsInterlocked(gateID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.gates[gateID]
	if !ok {
		return false
	}
	return g.Manual || g.IsMoving()
}

