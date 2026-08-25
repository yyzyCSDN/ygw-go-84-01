package lock

import "gatehoist/internal/model"

func (s *Service) BeginFlood() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.generating || s.flooding {
		return model.ErrLockConflict
	}
	s.flooding = true
	return nil
}

func (s *Service) EndFlood() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.flooding = false
}

func (s *Service) BeginGenerate() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.flooding {
		return model.ErrLockConflict
	}
	s.generating = true
	return nil
}

func (s *Service) EndGenerate() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.generating = false
}
