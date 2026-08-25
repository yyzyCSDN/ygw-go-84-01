package record

import "gatehoist/internal/model"

func (r *Recorder) EventsByKind() (map[string]int, error) {
	events, err := r.journal.ListRecent(0)
	if err != nil {
		return nil, err
	}
	out := make(map[string]int)
	for _, ev := range events {
		out[ev.Kind]++
	}
	return out, nil
}

func (r *Recorder) GateEvents(gateID string) ([]model.Event, error) {
	events, err := r.journal.ListRecent(0)
	if err != nil {
		return nil, err
	}
	out := make([]model.Event, 0)
	for _, ev := range events {
		if ev.GateID == gateID {
			out = append(out, ev)
		}
	}
	return out, nil
}
