package flood

func (s *Service) GateCapacity() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.sequence)
}

func (s *Service) ClampTarget(target int) int {
	capacity := s.GateCapacity()
	if target < 0 {
		return 0
	}
	if target > capacity {
		return capacity
	}
	return target
}
