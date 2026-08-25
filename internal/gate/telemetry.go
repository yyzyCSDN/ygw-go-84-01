package gate

func (s *Service) SetOpening(gateID string, percent int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.gates[gateID]
	if !ok {
		return nil
	}
	g.Opening = percent
	return nil
}

func (s *Service) Opening(gateID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.gates[gateID]
	if !ok {
		return 0
	}
	return g.Opening
}

func (s *Service) Openings() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]int, len(s.gates))
	for id, g := range s.gates {
		out[id] = g.Opening
	}
	return out
}
