package lock

import "gatehoist/internal/model"

func (s *Service) ResolveConflict(flood bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if flood {
		if s.generating {
			s.generating = false
		}
		s.flooding = true
		return nil
	}
	if s.flooding {
		return model.ErrLockConflict
	}
	s.generating = true
	return nil
}

func (s *Service) ActiveMode() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.flooding {
		return "flood"
	}
	if s.generating {
		return "generate"
	}
	return "idle"
}
