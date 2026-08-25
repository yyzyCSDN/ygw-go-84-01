package hoist

import (
	"time"

	"gatehoist/internal/model"
)

type Positioner interface {
	Reached(gateID string, dir model.DriveDirection) bool
}

type defaultPositioner struct{}

func (defaultPositioner) Reached(gateID string, dir model.DriveDirection) bool {
	return true
}

func (s *Service) Drive(gateID string, dir model.DriveDirection, budget time.Duration) error {
	h, ok := s.getHoist(gateID)
	if !ok {
		return model.ErrUnknownHoist
	}
	s.mu.Lock()
	s.driving[gateID] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.driving, gateID)
		s.mu.Unlock()
	}()
	deadline := time.Now().Add(budget)
	for {
		if s.positioner.Reached(gateID, dir) {
			return s.finishDrive(h, dir)
		}
		if time.Now().After(deadline) {
			// The in-position receipt never came back. Reset the hoist so it
			// releases the gate instead of stranding it half-open, and signal
			// the timeout so the caller faults the gate and may re-issue the
			// drive once it has been recovered.
			s.resetDrive(h)
			return model.ErrDriveTimeout
		}
		time.Sleep(s.pollInterval)
	}
}

// resetDrive releases the hoist after the in-position receipt failed to arrive
// within the drive budget. The holding force is dropped and the state is
// normalized so the hoist is free to be re-driven once the gate has recovered.
func (s *Service) resetDrive(h *model.Hoist) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h.Force = 0
	h.State = model.HoistNormal
}

func (s *Service) getHoist(gateID string) (*model.Hoist, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.hoists[gateID]
	return h, ok
}

func (s *Service) finishDrive(h *model.Hoist, dir model.DriveDirection) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if dir == model.DriveClose {
		h.Force = 0
	} else {
		h.Force = 10
	}
	h.State = model.HoistNormal
	return nil
}

