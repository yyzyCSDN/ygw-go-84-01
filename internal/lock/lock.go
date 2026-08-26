package lock

import "sync"

type Service struct {
	mu         sync.Mutex
	flooding   bool
	generating bool
}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Flooding() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.flooding
}

func (s *Service) Generating() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.generating
}
