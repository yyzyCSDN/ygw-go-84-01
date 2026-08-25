package gate

import "gatehoist/internal/model"

func (s *Service) Summary() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]int)
	for _, g := range s.gates {
		switch g.State {
		case model.GateOpen:
			out["open"]++
		case model.GateClosed:
			out["closed"]++
		case model.GateOpening, model.GateClosing:
			out["moving"]++
		case model.GateFault:
			out["fault"]++
		}
		if g.Manual {
			out["manual"]++
		}
	}
	return out
}
