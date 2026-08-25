package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"gatehoist/internal/model"
)

type gateView struct {
	ID      string `json:"id"`
	State   string `json:"state"`
	Opening int    `json:"opening"`
	Manual  bool   `json:"manual"`
}

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}

func (a *App) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) listGates(w http.ResponseWriter, r *http.Request) {
	out := make([]gateView, 0)
	for _, id := range a.Gate.List() {
		st, _ := a.Gate.State(id)
		manual, _ := a.Gate.Manual(id)
		out = append(out, gateView{ID: id, State: st.String(), Opening: openingOf(st), Manual: manual})
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *App) openGate(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id"})
		return
	}
	if err := a.Gate.Open(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) closeGate(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id"})
		return
	}
	if err := a.Gate.Close(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) setManual(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id"})
		return
	}
	manual, err := strconv.ParseBool(r.URL.Query().Get("manual"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid manual"})
		return
	}
	if err := a.Gate.SetManual(id, manual); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) setTarget(w http.ResponseWriter, r *http.Request) {
	target, err := strconv.Atoi(r.URL.Query().Get("target"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid target"})
		return
	}
	target = a.Flood.ClampTarget(target)
	if err := a.Flood.SetTarget(target); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func openingOf(st model.GateState) int {
	if st == model.GateOpen {
		return 100
	}
	return 0
}

func (a *App) setOpening(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id"})
		return
	}
	percent, err := strconv.Atoi(r.URL.Query().Get("percent"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid percent"})
		return
	}
	a.Opening.Record(id, percent)
	if err := a.Gate.SetOpening(id, percent); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) listOpenings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.Gate.Openings())
}

func (a *App) floodStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"state":    a.Flood.State().String(),
		"target":   a.Flood.Target(),
		"progress": a.Flood.Progress(),
	})
}

func (a *App) listEvents(w http.ResponseWriter, r *http.Request) {
	if id := r.URL.Query().Get("id"); id != "" {
		events, err := a.Recorder.GateEvents(id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, events)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	events, err := a.Recorder.ListEvents(limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (a *App) listAlarms(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.Alarm.List())
}

func (a *App) tripHoist(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id"})
		return
	}
	if err := a.Hoist.Trip(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) recoverHoist(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id"})
		return
	}
	if err := a.Hoist.Recover(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) detectOverload(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"overload": a.Hoist.DetectOverload(id)})
}

func (a *App) lockStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"mode": a.Lock.ActiveMode()})
}

func (a *App) resolveLock(w http.ResponseWriter, r *http.Request) {
	flood := r.URL.Query().Get("mode") == "flood"
	if err := a.Lock.ResolveConflict(flood); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"mode": a.Lock.ActiveMode()})
}

func (a *App) saveSnapshot(w http.ResponseWriter, r *http.Request) {
	if err := a.Snapshot.Save(a.Gate.Snapshot()); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) loadSnapshot(w http.ResponseWriter, r *http.Request) {
	snap, err := a.Snapshot.Load()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	a.Gate.Recover(snap)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) openingHistory(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id"})
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	writeJSON(w, http.StatusOK, a.Opening.History(id, limit))
}

func (a *App) discharge(w http.ResponseWriter, r *http.Request) {
	if err := a.Flood.Discharge(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) abortFlood(w http.ResponseWriter, r *http.Request) {
	a.Flood.Abort()
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) ackAlarm(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	kind := r.URL.Query().Get("kind")
	if id == "" || kind == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id or kind"})
		return
	}
	if err := a.Alarm.Acknowledge(id, kind); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) forceHoist(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id"})
		return
	}
	if r.Method == http.MethodPost {
		force, err := strconv.ParseFloat(r.URL.Query().Get("force"), 64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid force"})
			return
		}
		a.Hoist.RecordForce(id, force)
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	writeJSON(w, http.StatusOK, a.Hoist.ForceHistory(id))
}

func (a *App) auditGate(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id"})
		return
	}
	writeJSON(w, http.StatusOK, a.Gate.Audit(id))
}

func (a *App) eventStats(w http.ResponseWriter, r *http.Request) {
	count, err := a.Recorder.EventCount()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	last, _ := a.Recorder.LastEvent()
	writeJSON(w, http.StatusOK, map[string]any{
		"count":    count,
		"distinct": a.Recorder.DistinctHashes(),
		"last":     last.Kind,
	})
}

func (a *App) forceStatus(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"over":   a.Hoist.OverForce(id),
		"margin": a.Hoist.ForceMargin(id),
		"expected": a.Hoist.ExpectedForce(id),
	})
}

func (a *App) openingStats(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"max":     a.Opening.Max(id),
		"min":     a.Opening.Min(id),
		"range":   a.Opening.Range(id),
		"average": a.Opening.Average(id),
		"trend":   a.Opening.Trend(id),
		"lastchange": a.Opening.LastChange(id),
	})
}

func (a *App) preflightGate(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id"})
		return
	}
	err := a.Gate.PreFlight(id)
	writeJSON(w, http.StatusOK, map[string]any{
		"ready":    err == nil,
		"interlocked": a.Gate.IsInterlocked(id),
	})
}

func (a *App) floodPlan(w http.ResponseWriter, r *http.Request) {
	target, _ := strconv.Atoi(r.URL.Query().Get("target"))
	plan := a.Flood.BuildPlan(target)
	writeJSON(w, http.StatusOK, plan)
}

func (a *App) batchGates(w http.ResponseWriter, r *http.Request) {
	op := r.URL.Query().Get("op")
	var err error
	if op == "open" {
		err = a.Gate.OpenAll()
	} else {
		err = a.Gate.CloseAll()
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) faultCount(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]int{"fault": a.Gate.FaultCount()})
}

func (a *App) gateSummary(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.Gate.Summary())
}

func (a *App) floodCapacity(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]int{"capacity": a.Flood.GateCapacity()})
}

func (a *App) eventsByKind(w http.ResponseWriter, r *http.Request) {
	byKind, err := a.Recorder.EventsByKind()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, byKind)
}

func (a *App) alarmSummary(w http.ResponseWriter, r *http.Request) {
	if id := r.URL.Query().Get("id"); id != "" {
		writeJSON(w, http.StatusOK, map[string]int{"active": a.Alarm.GateAlarms(id)})
		return
	}
	writeJSON(w, http.StatusOK, a.Alarm.ActiveByKind())
}
