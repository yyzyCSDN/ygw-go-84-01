package gate

import (
	"sync"
	"time"

	"gatehoist/internal/alarm"
	"gatehoist/internal/hoist"
	"gatehoist/internal/model"
	"gatehoist/internal/record"
)

type Service struct {
	mu          sync.Mutex
	gates       map[string]*model.Gate
	hoists      *hoist.Service
	alarms      *alarm.Service
	recorder    *record.Recorder
	driveBudget time.Duration
	history     []StateChange
}

func NewService(hoists *hoist.Service, alarms *alarm.Service, recorder *record.Recorder) *Service {
	return &Service{
		gates:       make(map[string]*model.Gate),
		hoists:      hoists,
		alarms:      alarms,
		recorder:    recorder,
		driveBudget: 20 * time.Second,
	}
}

func (s *Service) Register(gateID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.gates[gateID]; !ok {
		s.gates[gateID] = &model.Gate{ID: gateID, State: model.GateClosed}
		s.hoists.Register(gateID)
	}
}

func (s *Service) SetDriveBudget(budget time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.driveBudget = budget
}

func (s *Service) State(gateID string) (model.GateState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.gates[gateID]
	if !ok {
		return model.GateClosed, false
	}
	return g.State, true
}

func (s *Service) Get(gateID string) *model.Gate {
	s.mu.Lock()
	defer s.mu.Unlock()
	if g, ok := s.gates[gateID]; ok {
		return g
	}
	return emptyGate(gateID)
}

func emptyGate(gateID string) *model.Gate {
	g := &model.Gate{ID: gateID}
	g.State = model.GateClosed
	g.Opening = 0
	g.Manual = false
	return g
}

func (s *Service) Has(gateID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.gates[gateID]
	return ok
}

func (s *Service) IsOpen(gateID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.gates[gateID]
	if !ok {
		return false
	}
	return g.IsOpen()
}

func (s *Service) IsSettled(gateID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.gates[gateID]
	if !ok {
		return true
	}
	return g.IsOpen() || g.IsClosed()
}

func (s *Service) List() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := make([]string, 0, len(s.gates))
	for id := range s.gates {
		ids = append(ids, id)
	}
	return ids
}

func (s *Service) SetManual(gateID string, manual bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.gates[gateID]
	if !ok {
		return model.ErrUnknownGate
	}
	g.Manual = manual
	return nil
}

func (s *Service) Manual(gateID string) (bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.gates[gateID]
	if !ok {
		return false, false
	}
	return g.Manual, true
}

func (s *Service) Open(gateID string) error {
	g, ok := s.getGate(gateID)
	if !ok {
		return model.ErrUnknownGate
	}
	if !s.hoists.Ready(gateID) {
		s.recorder.WriteEvent(model.Event{Kind: "gate_open_blocked", GateID: gateID, Detail: "hoist not ready"})
		return model.ErrOverload
	}
	_ = s.recorder.RecordRun(gateID, "open")
	s.transition(g, model.GateOpening)
	if err := s.hoists.Drive(gateID, model.DriveOpen, s.driveBudget); err != nil {
		s.transition(g, model.GateFault)
		if err == model.ErrDriveTimeout {
			s.recorder.WriteEvent(model.Event{Kind: "gate_open_timeout", GateID: gateID, Detail: err.Error()})
		} else {
			s.alarms.Raise(gateID, model.AlarmFault, err.Error())
		}
		return err
	}
	s.transition(g, model.GateOpen)
	return nil
}

func (s *Service) Close(gateID string) error {
	g, ok := s.getGate(gateID)
	if !ok {
		return model.ErrUnknownGate
	}
	_ = s.recorder.RecordRun(gateID, "close")
	s.transition(g, model.GateClosing)
	s.recorder.WriteEvent(model.Event{Kind: "gate_close_start", GateID: gateID, Detail: "closing"})
	if err := s.hoists.Drive(gateID, model.DriveClose, s.driveBudget); err != nil {
		s.transition(g, model.GateFault)
		s.recorder.WriteEvent(model.Event{Kind: "gate_close_failed", GateID: gateID, Detail: err.Error()})
		if _, alarmErr := s.alarms.RaiseCloseFailure(gateID, err); alarmErr != nil {
			s.recorder.WriteEvent(model.Event{Kind: "close_alarm_failed", GateID: gateID, Detail: alarmErr.Error()})
		}
		return err
	}
	s.transition(g, model.GateClosed)
	s.recorder.WriteEvent(model.Event{Kind: "gate_closed", GateID: gateID, Detail: "closed"})
	return nil
}

func (s *Service) Reset(gateID string) error {
	g, ok := s.getGate(gateID)
	if !ok {
		return model.ErrUnknownGate
	}
	if g.IsMoving() {
		return model.ErrInvalidTransition
	}
	if err := s.hoists.Recover(gateID); err != nil {
		return err
	}
	if err := s.alarms.Clear(gateID, model.AlarmFault); err != nil {
		return err
	}
	s.transition(g, model.GateClosed)
	s.recorder.WriteEvent(model.Event{Kind: "gate_reset", GateID: gateID, Detail: "reset"})
	return nil
}

func (s *Service) getGate(gateID string) (*model.Gate, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.gates[gateID]
	return g, ok
}
