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
	active := make(map[string]bool)
	for id := range snap.Gates {
		active[id] = s.alarms.HasActive(id)
	}
	s.recorder.WriteEvent(model.Event{Kind: "recovery_start", GateID: "", Detail: "rebuild gate states"})
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, g := range snap.Gates {
		restored := g
		if active[id] {
			restored.State = model.GateFault
		} else if restored.State == model.GateFault {
			restored.State = model.GateClosed
		}
		restored.Manual = false
		s.gates[id] = &restored
	}
}
