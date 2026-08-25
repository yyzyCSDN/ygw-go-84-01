package opening

import (
	"sync"
	"time"

	"gatehoist/internal/model"
)

type Service struct {
	mu        sync.Mutex
	samples   map[string][]model.OpeningSample
	listeners []func(string)
	rejected  map[string]int
	lastAt    int64
}

func NewService() *Service {
	return &Service{samples: make(map[string][]model.OpeningSample), rejected: make(map[string]int)}
}

func (s *Service) Record(gateID string, percent int) model.OpeningSample {
	s.mu.Lock()
	at := time.Now().UnixNano()
	if at <= s.lastAt {
		at = s.lastAt + 1
	}
	s.lastAt = at
	s.mu.Unlock()
	return s.RecordAt(gateID, percent, at)
}

func (s *Service) RecordAt(gateID string, percent int, at int64) model.OpeningSample {
	sample := model.OpeningSample{GateID: gateID, Percent: clamp(percent), At: at}
	s.mu.Lock()
	history := s.samples[gateID]
	if !shouldAccept(history, at) {
		s.rejected[gateID]++
		s.mu.Unlock()
		if len(history) == 0 {
			return sample
		}
		return history[len(history)-1]
	}
	changed := len(history) == 0 || history[len(history)-1].Percent != sample.Percent
	s.samples[gateID] = append(history, sample)
	s.mu.Unlock()
	if !changed {
		return sample
	}
	s.notify(gateID)
	return sample
}

func (s *Service) Rejected(gateID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rejected[gateID]
}

func (s *Service) notify(gateID string) {
	s.mu.Lock()
	listeners := append([]func(string){}, s.listeners...)
	s.mu.Unlock()
	for _, fn := range listeners {
		fn(gateID)
	}
}

func (s *Service) Latest(gateID string) (model.OpeningSample, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	history, ok := s.samples[gateID]
	if !ok || len(history) == 0 {
		return model.OpeningSample{}, false
	}
	return history[len(history)-1], true
}

func (s *Service) OnChange(fn func(string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.listeners = append(s.listeners, fn)
}

func (s *Service) SampleCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := 0
	for _, history := range s.samples {
		total += len(history)
	}
	return total
}

func clamp(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
