package gate

func (s *Service) OpenAll() error {
	for _, id := range s.List() {
		if err := s.Open(id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) CloseAll() error {
	for _, id := range s.List() {
		if err := s.Close(id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) FaultCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := 0
	for _, g := range s.gates {
		if g.IsFault() {
			total++
		}
	}
	return total
}
