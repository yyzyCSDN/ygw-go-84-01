package opening

import "gatehoist/internal/model"

func (s *Service) History(gateID string, limit int) []model.OpeningSample {
	s.mu.Lock()
	defer s.mu.Unlock()
	history := append([]model.OpeningSample{}, s.samples[gateID]...)
	if limit > 0 && len(history) > limit {
		history = history[len(history)-limit:]
	}
	return history
}

func (s *Service) Trend(gateID string) int {
	history := s.History(gateID, 2)
	if len(history) < 2 {
		return 0
	}
	diff := history[len(history)-1].Percent - history[len(history)-2].Percent
	if diff > 0 {
		return 1
	}
	if diff < 0 {
		return -1
	}
	return 0
}

func (s *Service) Average(gateID string) int {
	history := s.History(gateID, 0)
	if len(history) == 0 {
		return 0
	}
	total := 0
	for _, sample := range history {
		total += sample.Percent
	}
	return total / len(history)
}
