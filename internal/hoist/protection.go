package hoist

import "gatehoist/internal/model"

func (s *Service) DetectOverload(gateID string) bool {
	s.mu.Lock()
	h, ok := s.hoists[gateID]
	overload := false
	if !ok {
		s.mu.Unlock()
		return false
	}
	if s.openingPercent(gateID) >= overloadOpeningThreshold {
		overload = true
		if h.State == model.HoistNormal {
			h.State = model.HoistOverload
		}
	}
	s.mu.Unlock()
	if overload {
		s.alarm.Raise(gateID, model.AlarmOverload, "opening stuck beyond threshold")
	}
	return overload
}

func (s *Service) Trip(gateID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.hoists[gateID]
	if !ok {
		return model.ErrUnknownHoist
	}
	if !model.CanTransitionHoist(h.State, model.HoistTripped) {
		return model.ErrInvalidTransition
	}
	h.State = model.HoistTripped
	return nil
}

func (s *Service) Recover(gateID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.hoists[gateID]
	if !ok {
		return model.ErrUnknownHoist
	}
	if h.State == model.HoistTripped {
		if err := s.alarm.Restore(gateID, model.AlarmOverload); err != nil {
			s.alarm.Raise(gateID, model.AlarmFault, err.Error())
			return err
		}
		h.State = model.HoistReset
		h.Force = 0
		h.ForceHistory = nil
		s.alarm.RecordRestore(gateID)
		return nil
	}
	if h.State == model.HoistReset {
		h.State = model.HoistNormal
		return nil
	}
	if h.State == model.HoistNormal {
		return nil
	}
	return model.ErrInvalidTransition
}

func (s *Service) ExpectedForce(gateID string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	percent := s.openingPercent(gateID)
	return float64(percent) * 0.35
}
