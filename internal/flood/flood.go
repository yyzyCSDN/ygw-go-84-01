package flood

import (
	"sync"
	"time"

	"gatehoist/internal/gate"
	"gatehoist/internal/lock"
	"gatehoist/internal/model"
	"gatehoist/internal/record"
)

type Service struct {
	mu         sync.Mutex
	gates      *gate.Service
	locks      *lock.Service
	recorder   *record.Recorder
	target     int
	sequence   []GateCommand
	lastHash   uint64
	state      model.FloodState
	waitBudget time.Duration
}

func NewService(gates *gate.Service, locks *lock.Service, recorder *record.Recorder) *Service {
	return &Service{
		gates:      gates,
		locks:      locks,
		recorder:   recorder,
		state:      model.FloodIdle,
		waitBudget: 20 * time.Second,
	}
}

func (s *Service) SetWaitBudget(budget time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.waitBudget = budget
}

func (s *Service) Target() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.target
}

func (s *Service) Sequence() []GateCommand {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]GateCommand{}, s.sequence...)
}

func (s *Service) State() model.FloodState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state
}

func (s *Service) Begin() error {
	if s.Discharging() {
		s.recorder.WriteEvent(model.Event{Kind: "flood_begin_blocked", GateID: "", Detail: "already discharging"})
		return model.ErrInvalidTransition
	}
	if err := s.locks.BeginFlood(); err != nil {
		return err
	}
	s.transition(model.FloodSequencing)
	s.recorder.WriteEvent(model.Event{Kind: "flood_begin", GateID: "", Detail: "sequencing requested"})
	s.recorder.WriteEvent(model.Event{Kind: "flood_sequencing", GateID: "", Detail: "begin"})
	return nil
}

func (s *Service) End() {
	if !s.Discharging() && s.State() != model.FloodSequencing {
		s.recorder.WriteEvent(model.Event{Kind: "flood_end_skipped", GateID: "", Detail: "not active"})
		return
	}
	s.locks.EndFlood()
	s.transition(model.FloodIdle)
	s.recorder.WriteEvent(model.Event{Kind: "flood_idle", GateID: "", Detail: "end"})
}

func (s *Service) transition(to model.FloodState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == to || !model.CanTransitionFlood(s.state, to) {
		return
	}
	from := s.state
	s.state = to
	s.recorder.WriteEvent(model.Event{Kind: "flood_transition", GateID: "", Detail: from.String() + "->" + to.String()})
	s.recorder.WriteEvent(model.Event{Kind: "flood_state", GateID: "", Detail: to.String()})
}
