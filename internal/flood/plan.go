package flood

type Plan struct {
	Target   int
	Sequence []GateCommand
	Hash     uint64
}

func (s *Service) BuildPlan(target int) Plan {
	gateIDs := s.gates.List()
	seq := buildSequence(gateIDs, target)
	return Plan{Target: target, Sequence: seq, Hash: sequenceHash(seq)}
}

func (s *Service) PlanCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := 0
	for _, cmd := range s.sequence {
		if cmd.Opening > 0 {
			total++
		}
	}
	return total
}
