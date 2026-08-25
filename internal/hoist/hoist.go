package hoist

import (
	"sync"
	"time"

	"gatehoist/internal/alarm"
	"gatehoist/internal/model"
	"gatehoist/internal/opening"
)

const overloadOpeningThreshold = 90

type Service struct {
	mu          sync.Mutex
	hoists      map[string]*model.Hoist
	opening     *opening.Service
	alarm       *alarm.Service
	driving     map[string]bool
	positioner  Positioner
	pollInterval time.Duration
}

func NewService(op *opening.Service, alarms *alarm.Service) *Service {
	s := &Service{
		hoists:      make(map[string]*model.Hoist),
		opening:     op,
		alarm:       alarms,
		driving:     make(map[string]bool),
		positioner:  defaultPositioner{},
		pollInterval: time.Millisecond,
	}
	return s
}

func (s *Service) Register(gateID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.hoists[gateID]; !ok {
		s.hoists[gateID] = &model.Hoist{ID: gateID, State: model.HoistNormal}
	}
}

func (s *Service) State(gateID string) (model.HoistState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.hoists[gateID]
	if !ok {
		return model.HoistNormal, false
	}
	return h.State, true
}

func (s *Service) Driving(gateID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.driving[gateID]
}

func (s *Service) Ready(gateID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.hoists[gateID]
	if !ok {
		return true
	}
	return h.State == model.HoistNormal || h.State == model.HoistReset
}

func (s *Service) SetPositioner(p Positioner) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.positioner = p
}

func (s *Service) Reset(gateID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.hoists[gateID]
	if !ok {
		return model.ErrUnknownHoist
	}
	if !model.CanTransitionHoist(h.State, model.HoistReset) && h.State != model.HoistReset {
		return model.ErrInvalidTransition
	}
	h.State = model.HoistReset
	return nil
}

func (s *Service) Force(gateID string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, ok := s.hoists[gateID]
	if !ok {
		return 0
	}
	return h.Force
}


func (s *Service) openingPercent(gateID string) int {
	// Always read the latest telemetry sample so that protection checks
	// reflect the current opening instead of a stale cached value.
	sample, ok := s.opening.Latest(gateID)
	if !ok {
		return 0
	}
	return sample.Percent
}
