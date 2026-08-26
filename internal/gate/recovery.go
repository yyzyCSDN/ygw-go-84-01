package gate

import "gatehoist/internal/model"

type Snapshot struct {
	Gates map[string]model.Gate
}

func (s *Service) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap := Snapshot{Gates: make(map[string]model.Gate)}
	for id, g := range s.gates {
		snap.Gates[id] = *g
	}
	return snap
}

func (s *Service) Recover(snap Snapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, g := range snap.Gates {
		restored := g
		s.gates[id] = &restored
	}
}
