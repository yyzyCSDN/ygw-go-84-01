package hoist

const defaultForceLimit = 120.0

func (s *Service) forceLimit(gateID string) float64 {
	return defaultForceLimit
}

func (s *Service) OverForce(gateID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.hoists[gateID]
	if !ok {
		return false
	}
	return h.Force > s.forceLimit(gateID)
}

func (s *Service) ForceMargin(gateID string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.hoists[gateID]
	if !ok {
		return 0
	}
	return s.forceLimit(gateID) - h.Force
}
