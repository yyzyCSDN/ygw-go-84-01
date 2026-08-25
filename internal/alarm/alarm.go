package alarm

import (
	"fmt"
	"sync"
	"time"

	"gatehoist/internal/model"
	"gatehoist/internal/record"
)

type Service struct {
	mu       sync.Mutex
	recorder *record.Recorder
	store    Store
	alarms   map[string]model.Alarm
	history  []model.Alarm
	seq      int
}

func NewService(recorder *record.Recorder) *Service {
	return NewServiceWithStore(recorder, newMemoryStore())
}

func NewServiceWithStore(recorder *record.Recorder, store Store) *Service {
	return &Service{recorder: recorder, store: store, alarms: make(map[string]model.Alarm)}
}

func (s *Service) Raise(gateID, kind, message string) (model.Alarm, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.Save(gateID, kind, true); err != nil {
		return model.Alarm{}, err
	}
	s.seq++
	a := model.Alarm{
		ID:      fmt.Sprintf("alarm-%d", s.seq),
		GateID:  gateID,
		Kind:    kind,
		Active:  true,
		Message: message,
		At:      time.Now().Unix(),
	}
	s.alarms[storeKey(gateID, kind)] = a
	s.history = append(s.history, a)
	s.recorder.WriteEvent(model.Event{Kind: "alarm_raise", GateID: gateID, Detail: message})
	return a, nil
}

func (s *Service) RaiseCloseFailure(gateID string, cause error) (model.Alarm, error) {
	if cause == nil {
		cause = model.ErrCloseFailed
	}
	existing, ok := s.Kind(gateID, model.AlarmCloseFailed)
	if ok && existing.Active {
		return existing, nil
	}
	return s.Raise(gateID, model.AlarmCloseFailed, cause.Error())
}

func (s *Service) Clear(gateID, kind string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.Save(gateID, kind, false); err != nil {
		return err
	}
	delete(s.alarms, storeKey(gateID, kind))
	s.recorder.WriteEvent(model.Event{Kind: "alarm_clear", GateID: gateID, Detail: kind})
	return nil
}

func (s *Service) Restore(gateID, kind string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.Save(gateID, kind, false); err != nil {
		return err
	}
	if active, err := s.store.Load(gateID, kind); err != nil {
		return err
	} else if active {
		return model.ErrRestoreFailed
	}
	delete(s.alarms, storeKey(gateID, kind))
	s.recorder.WriteEvent(model.Event{Kind: "alarm_restore", GateID: gateID, Detail: kind})
	s.recorder.WriteEvent(model.Event{Kind: "restore_writeback", GateID: gateID, Detail: kind + " ok"})
	s.recorder.WriteEvent(model.Event{Kind: "restore_complete", GateID: gateID, Detail: kind + " cleared"})
	s.recorder.WriteEvent(model.Event{Kind: "restore_audit", GateID: gateID, Detail: kind + " verified"})
	s.recorder.WriteEvent(model.Event{Kind: "restore_committed", GateID: gateID, Detail: kind + " persisted"})
	return nil
}

func (s *Service) Active(gateID string) []model.Alarm {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]model.Alarm, 0)
	for _, a := range s.alarms {
		if a.GateID == gateID && a.Active {
			out = append(out, a)
		}
	}
	return out
}

func (s *Service) HasActive(gateID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range s.alarms {
		if a.GateID == gateID && a.Active {
			return true
		}
	}
	return false
}

func (s *Service) ActiveCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.alarms)
}

func (s *Service) RecordRestore(gateID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recorder.WriteEvent(model.Event{Kind: "hoist_restore", GateID: gateID, Detail: "restored"})
}
