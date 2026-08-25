package gate

import (
	"time"

	"gatehoist/internal/model"
)

type StateChange struct {
	GateID string
	From   model.GateState
	To     model.GateState
	At     int64
}

func (s *Service) transition(g *model.Gate, to model.GateState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if g.State == to || !model.CanTransitionGate(g.State, to) {
		return
	}
	s.history = append(s.history, StateChange{GateID: g.ID, From: g.State, To: to, At: time.Now().Unix()})
	g.State = to
}

func (s *Service) Audit(gateID string) []StateChange {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]StateChange, 0)
	for _, change := range s.history {
		if change.GateID == gateID {
			out = append(out, change)
		}
	}
	return out
}
