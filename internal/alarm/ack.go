package alarm

import "gatehoist/internal/model"

func (s *Service) Acknowledge(gateID, kind string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.alarms[storeKey(gateID, kind)]
	if !ok {
		return nil
	}
	a.Active = false
	s.alarms[storeKey(gateID, kind)] = a
	s.recorder.WriteEvent(model.Event{Kind: "alarm_ack", GateID: gateID, Detail: kind})
	return nil
}

func (s *Service) Acknowledged(gateID, kind string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.alarms[storeKey(gateID, kind)]
	if !ok {
		return false
	}
	return !a.Active
}
