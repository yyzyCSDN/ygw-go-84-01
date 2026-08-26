package alarm

func (s *Service) ActiveByKind() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]int)
	for _, a := range s.alarms {
		if a.Active {
			out[a.Kind]++
		}
	}
	return out
}

func (s *Service) GateAlarms(gateID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := 0
	for _, a := range s.alarms {
		if a.GateID == gateID && a.Active {
			total++
		}
	}
	return total
}
