package hoist

func (s *Service) ForceHistory(gateID string) []float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.hoists[gateID]
	if !ok {
		return nil
	}
	return append([]float64{}, h.ForceHistory...)
}

func (s *Service) RecordForce(gateID string, force float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.hoists[gateID]
	if !ok {
		return
	}
	h.Force = force
	h.ForceHistory = append(h.ForceHistory, force)
}
