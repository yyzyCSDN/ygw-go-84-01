package hoist

import (
	"context"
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
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return s.cancelDrive(h)
		case <-ticker.C:
			if s.positioner.Reached(gateID, dir) {
				return s.finishDrive(h, dir)
			}
		}
	}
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

func (s *Service) cancelDrive(h *model.Hoist) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	h.State = model.HoistReset
	h.Force = 0
	h.ForceHistory = nil
	return model.ErrDriveTimeout
}
