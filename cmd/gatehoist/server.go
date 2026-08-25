package main

import "net/http"

func newServer(app *App) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", app.healthz)
	mux.HandleFunc("/api/v1/gates", app.listGates)
	mux.HandleFunc("/api/v1/gates/open", app.openGate)
	mux.HandleFunc("/api/v1/gates/close", app.closeGate)
	mux.HandleFunc("/api/v1/gates/manual", app.setManual)
	mux.HandleFunc("/api/v1/gates/opening", app.setOpening)
	mux.HandleFunc("/api/v1/gates/openings", app.listOpenings)
	mux.HandleFunc("/api/v1/flood/target", app.setTarget)
	mux.HandleFunc("/api/v1/flood", app.floodStatus)
	mux.HandleFunc("/api/v1/flood/discharge", app.discharge)
	mux.HandleFunc("/api/v1/flood/abort", app.abortFlood)
	mux.HandleFunc("/api/v1/events", app.listEvents)
	mux.HandleFunc("/api/v1/events/stats", app.eventStats)
	mux.HandleFunc("/api/v1/alarms", app.listAlarms)
	mux.HandleFunc("/api/v1/alarms/ack", app.ackAlarm)
	mux.HandleFunc("/api/v1/hoists/trip", app.tripHoist)
	mux.HandleFunc("/api/v1/hoists/recover", app.recoverHoist)
	mux.HandleFunc("/api/v1/hoists/detect", app.detectOverload)
	mux.HandleFunc("/api/v1/hoists/force", app.forceHoist)
	mux.HandleFunc("/api/v1/hoists/forcestatus", app.forceStatus)
	mux.HandleFunc("/api/v1/lock", app.lockStatus)
	mux.HandleFunc("/api/v1/lock/resolve", app.resolveLock)
	mux.HandleFunc("/api/v1/snapshot/save", app.saveSnapshot)
	mux.HandleFunc("/api/v1/snapshot/load", app.loadSnapshot)
	mux.HandleFunc("/api/v1/opening/history", app.openingHistory)
	mux.HandleFunc("/api/v1/opening/stats", app.openingStats)
	mux.HandleFunc("/api/v1/gates/audit", app.auditGate)
	mux.HandleFunc("/api/v1/gates/batch", app.batchGates)
	mux.HandleFunc("/api/v1/gates/faultcount", app.faultCount)
	mux.HandleFunc("/api/v1/gates/summary", app.gateSummary)
	mux.HandleFunc("/api/v1/gates/preflight", app.preflightGate)
	mux.HandleFunc("/api/v1/flood/plan", app.floodPlan)
	mux.HandleFunc("/api/v1/flood/capacity", app.floodCapacity)
	mux.HandleFunc("/api/v1/events/bykind", app.eventsByKind)
	mux.HandleFunc("/api/v1/alarms/summary", app.alarmSummary)
	mux.Handle("/", http.FileServer(http.Dir("web")))
	return &http.Server{Addr: app.Config.Addr, Handler: mux}
}

func serve(app *App) error {
	return newServer(app).ListenAndServe()
}
