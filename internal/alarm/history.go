package alarm

import "gatehoist/internal/model"

func (s *Service) List() []model.Alarm {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]model.Alarm{}, s.history...)
}

func (s *Service) Kind(gateID, kind string) (model.Alarm, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.alarms[storeKey(gateID, kind)]
	return a, ok
}

func (s *Service) RestoreAll(gateID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, a := range s.alarms {
		if a.GateID == gateID {
			if err := s.store.Save(gateID, a.Kind, false); err != nil {
				return err
			}
			delete(s.alarms, key)
		}
	}
	s.recorder.WriteEvent(model.Event{Kind: "alarm_restore_all", GateID: gateID, Detail: "all"})
	return nil
}
