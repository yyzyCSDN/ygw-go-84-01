package record

import "gatehoist/internal/model"

func (r *Recorder) EventCount() (int, error) {
	events, err := r.journal.ListRecent(0)
	if err != nil {
		return 0, err
	}
	return len(events), nil
}

func (r *Recorder) LastEvent() (model.Event, bool) {
	events, err := r.journal.ListRecent(1)
	if err != nil || len(events) == 0 {
		return model.Event{}, false
	}
	return events[0], true
}

func (r *Recorder) DistinctHashes() int {
	events, err := r.journal.ListRecent(0)
	if err != nil {
		return 0
	}
	seen := make(map[uint64]struct{}, len(events))
	for _, ev := range events {
		seen[ev.Hash] = struct{}{}
	}
	return len(seen)
}
