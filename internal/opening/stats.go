package opening

func (s *Service) Max(gateID string) int {
	history := s.History(gateID, 0)
	if len(history) == 0 {
		return 0
	}
	best := history[0].Percent
	for _, sample := range history[1:] {
		if sample.Percent > best {
			best = sample.Percent
		}
	}
	return best
}

func (s *Service) Min(gateID string) int {
	history := s.History(gateID, 0)
	if len(history) == 0 {
		return 0
	}
	best := history[0].Percent
	for _, sample := range history[1:] {
		if sample.Percent < best {
			best = sample.Percent
		}
	}
	return best
}

func (s *Service) Range(gateID string) int {
	return s.Max(gateID) - s.Min(gateID)
}

func (s *Service) LastChange(gateID string) int {
	history := s.History(gateID, 2)
	if len(history) < 2 {
		return 0
	}
	return history[len(history)-1].Percent - history[len(history)-2].Percent
}
