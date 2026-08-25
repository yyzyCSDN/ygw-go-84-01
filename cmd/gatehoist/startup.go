package main

import (
	"os"

	"gatehoist/internal/alarm"
	"gatehoist/internal/flood"
	"gatehoist/internal/gate"
	"gatehoist/internal/hoist"
	"gatehoist/internal/lock"
	"gatehoist/internal/opening"
	"gatehoist/internal/record"
	"gatehoist/internal/snapshot"
)

type App struct {
	Config   Config
	Opening  *opening.Service
	Recorder *record.Recorder
	Alarm    *alarm.Service
	Hoist    *hoist.Service
	Gate     *gate.Service
	Lock     *lock.Service
	Flood    *flood.Service
	Snapshot *snapshot.Store
}

func buildApp(cfg Config) (*App, error) {
	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		return nil, err
	}
	openingSvc := opening.NewService()
	recorder := record.NewRecorder(cfg.DataDir)
	alarmSvc := alarm.NewService(recorder)
	hoistSvc := hoist.NewService(openingSvc, alarmSvc)
	gateSvc := gate.NewService(hoistSvc, alarmSvc, recorder)
	for _, id := range []string{"gate1", "gate2", "gate3"} {
		gateSvc.Register(id)
	}
	lockSvc := lock.NewService()
	floodSvc := flood.NewService(gateSvc, lockSvc, recorder)
	snapStore := snapshot.NewStore(cfg.DataDir)
	return &App{
		Config:   cfg,
		Opening:  openingSvc,
		Recorder: recorder,
		Alarm:    alarmSvc,
		Hoist:    hoistSvc,
		Gate:     gateSvc,
		Lock:     lockSvc,
		Flood:    floodSvc,
		Snapshot: snapStore,
	}, nil
}

func Run() error {
	cfg := parseConfig()
	app, err := buildApp(cfg)
	if err != nil {
		return err
	}
	if snap, loadErr := app.Snapshot.Load(); loadErr == nil {
		app.Gate.Recover(snap)
	}
	return serve(app)
}
